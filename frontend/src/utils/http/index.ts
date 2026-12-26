/**
 * HTTP 请求封装模块
 * 基于 Axios 封装的 HTTP 请求工具，提供统一的请求/响应处理
 *
 * ## 主要功能
 *
 * - 请求/响应拦截器（统一响应与错误处理）
 * - 请求失败自动重试（可配置）
 * - 统一的成功/错误消息提示
 * - 支持 GET/POST/PUT/DELETE 等常用方法
 *
 * @module utils/http
 */

import axios, { AxiosRequestConfig, AxiosResponse, InternalAxiosRequestConfig } from 'axios'
import { ApiStatus } from './status'
import { assertPage } from './response'
import { HttpError, handleError, showError, showSuccess } from './error'
import { $t } from '@/locales'
import { BaseResponse } from '@/types'
import { useUserStore } from '@/store/modules/user'

/** 请求配置常量 */
const REQUEST_TIMEOUT = 15000
const MAX_RETRIES = 0
const RETRY_DELAY = 1000

/** 扩展 AxiosRequestConfig */
interface ExtendedAxiosRequestConfig extends AxiosRequestConfig {
  skipAuth?: boolean
  showErrorMessage?: boolean
  showSuccessMessage?: boolean
}

const { VITE_API_URL, VITE_WITH_CREDENTIALS, VITE_ADMIN_ROUTE_PREFIX } = import.meta.env
const prefix = (VITE_ADMIN_ROUTE_PREFIX || '/admin').replace(/^\/+|\/+$/g, '')
const adminPath = prefix ? `/${prefix}/` : '/'

type RequestConfig = ExtendedAxiosRequestConfig & { admin?: boolean; paginated?: boolean }

/** Axios实例 */
const axiosInstance = axios.create({
  timeout: REQUEST_TIMEOUT,
  baseURL: VITE_API_URL,
  withCredentials: VITE_WITH_CREDENTIALS === 'true',
  validateStatus: (status) => status >= 200 && status < 300,
  transformResponse: [
    (data, headers) => {
      const contentType = headers['content-type']
      if (contentType?.includes('application/json')) {
        try {
          return JSON.parse(data)
        } catch {
          return data
        }
      }
      return data
    }
  ]
})

/** 请求拦截器 */
axiosInstance.interceptors.request.use(
  (request: InternalAxiosRequestConfig & RequestConfig) => {
    if (request.admin) {
      request.baseURL = window.location.origin + adminPath
      const url = new URL(
        axiosInstance.getUri({ baseURL: request.baseURL, url: request.url }),
        window.location.origin
      )
      if (url.origin !== window.location.origin || !url.pathname.startsWith(adminPath)) {
        throw new HttpError($t('common.invalidAdminUrl'), ApiStatus.error)
      }
      const user = useUserStore()
      request.headers.set(
        'Accept-Language',
        user.language === 'zh' ? 'zh-CN' : user.language,
        false
      )
      const token = !request.skipAuth && user.accessToken
      if (token) {
        request.headers.setAuthorization(`Bearer ${token}`)
      }
    }

    if (
      request.data !== undefined &&
      !(request.data instanceof FormData) &&
      !request.headers['Content-Type']
    ) {
      request.headers.set('Content-Type', 'application/json')
      request.data = JSON.stringify(request.data)
    }

    return request
  },
  (error) => {
    if (error instanceof HttpError) throw error
    throw createHttpError($t('httpMsg.requestConfigError'), ApiStatus.error)
  },
  { synchronous: true }
)

/** 响应拦截器 */
axiosInstance.interceptors.response.use(
  async (response: AxiosResponse<BaseResponse>) => {
    if (response.config.responseType === 'stream') {
      const type = response.headers['content-type'] || ''
      if (response.status === 200 && type.startsWith('text/event-stream')) return response
      // Fetch 适配器也会把鉴权和校验错误作为流返回。
      const stream = response.data
      let error: BaseResponse | undefined
      if (stream instanceof ReadableStream) {
        if (type.includes('application/json')) {
          error = await new Response(stream).json().catch(() => undefined)
        } else {
          await stream.cancel()
        }
      }
      throw createHttpError(
        error?.msg || $t('httpMsg.requestFailed'),
        response.status >= 400 ? response.status : error?.code || ApiStatus.error
      )
    }
    if (response.config.responseType === 'blob' && response.headers['content-disposition']) {
      return response
    }
    const { code, msg } = response.data
    if (code === ApiStatus.success) return response
    throw createHttpError(msg || $t('httpMsg.requestFailed'), code)
  },
  (error) => {
    return Promise.reject(handleError(error))
  }
)

/** 统一创建HttpError */
function createHttpError(message: string, code: number) {
  return new HttpError(message, code)
}

/** 是否需要重试 */
function shouldRetry(statusCode: number) {
  return [
    ApiStatus.requestTimeout,
    ApiStatus.internalServerError,
    ApiStatus.badGateway,
    ApiStatus.serviceUnavailable,
    ApiStatus.gatewayTimeout
  ].includes(statusCode)
}

/** 请求重试逻辑 */
async function retryRequest<T>(config: RequestConfig, retries: number = MAX_RETRIES): Promise<T> {
  try {
    return await request<T>(config)
  } catch (error) {
    if (retries > 0 && error instanceof HttpError && shouldRetry(error.code)) {
      await delay(RETRY_DELAY)
      return retryRequest<T>(config, retries - 1)
    }
    throw error
  }
}

/** 延迟函数 */
function delay(ms: number) {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

/** 请求函数 */
async function request<T = any>(config: RequestConfig): Promise<T> {
  const user = config.admin && !config.skipAuth ? useUserStore() : undefined
  const token = user?.accessToken

  try {
    const res = await axiosInstance.request<BaseResponse>(config)
    if (config.responseType === 'stream') return res.data as T
    if (config.responseType === 'blob' && res.data instanceof Blob) return res.data as T

    if (config.paginated) assertPage(res.data)

    // 显示成功消息
    if (config.showSuccessMessage && res.data.msg) {
      showSuccess(res.data.msg)
    }

    return (config.paginated ? res.data : res.data.data) as T
  } catch (error) {
    if (!(error instanceof HttpError) || config.signal?.aborted || token !== user?.accessToken)
      throw error
    if (error.code === ApiStatus.unauthorized) {
      if (!token || !user?.isLogin) throw error
      user.logOut()
    }
    showError(error, config.showErrorMessage !== false)
    throw error
  }
}

/** API方法集合 */
function createApi(admin = false) {
  const send = <T>(config: ExtendedAxiosRequestConfig, method = config.method) =>
    retryRequest<T>({ ...config, method, admin })

  return {
    get: <T>(config: ExtendedAxiosRequestConfig) => send<T>(config, 'GET'),
    page: <T>(config: ExtendedAxiosRequestConfig) =>
      retryRequest<Api.Common.PaginatedResponse<T>>({
        ...config,
        method: 'GET',
        admin,
        paginated: true
      }),
    post: <T>(config: ExtendedAxiosRequestConfig) => send<T>(config, 'POST'),
    stream: (config: ExtendedAxiosRequestConfig) =>
      send<ReadableStream<Uint8Array>>(
        {
          timeout: 0,
          ...config,
          adapter: 'fetch',
          responseType: 'stream',
          validateStatus: () => true
        },
        'POST'
      ),
    put: <T>(config: ExtendedAxiosRequestConfig) => send<T>(config, 'PUT'),
    del: <T>(config: ExtendedAxiosRequestConfig) => send<T>(config, 'DELETE'),
    request: send
  }
}

export const adminRequest = createApi(true)
export default createApi()
