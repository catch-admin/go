/**
 * API 接口类型定义模块
 *
 * 提供所有后端接口的类型定义
 *
 * ## 主要功能
 *
 * - 通用类型（分页参数、响应结构等）
 * - 认证类型（登录、用户信息等）
 * - 全局命名空间声明
 *
 * ## 使用场景
 *
 * - API 请求参数类型约束
 * - API 响应数据类型定义
 * - 接口文档类型同步
 *
 * ## 注意事项
 *
 * - 在 .vue 文件使用需要在 eslint.config.mjs 中配置 globals: { Api: 'readonly' }
 * - 使用全局命名空间，无需导入即可使用
 *
 * ## 使用方式
 *
 * ```typescript
 * const captcha: Api.Auth.LoginCaptcha = await fetchLoginCaptcha()
 * const response: Api.Auth.UserInfo = await fetchUserInfo()
 * ```
 *
 * @module types/api/api
 */

declare namespace Api {
  /** 通用类型 */
  namespace Common {
    /** 分页参数 */
    interface PaginationParams {
      /** 当前页码 */
      current: number
      /** 每页条数 */
      size: number
      /** 总条数 */
      total: number
    }

    /** 通用搜索参数 */
    type CommonSearchParams = Pick<PaginationParams, 'current' | 'size'>

    /** 分页响应基础结构 */
    type Page<T> = PaginationParams & { data: T[] }
    type PaginatedResponse<T> = PaginationParams & import('@/types').BaseResponse<T[]>
  }

  /** 认证类型 */
  namespace Auth {
    type CaptchaType = 'digits' | 'letters' | 'mixed'
    type LoginCaptcha = import('./auth').LoginCaptcha
    type Branding = LoginCaptcha['branding']
    type UserInfo = import('./auth').UserInfo
    interface PasswordPolicy {
      min_length: number
      require_digit: boolean
      require_lowercase: boolean
      require_uppercase: boolean
      require_symbol: boolean
    }
  }
}
