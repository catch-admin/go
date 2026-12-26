import assert from 'node:assert/strict'
import { beforeEach, mock, test } from 'node:test'

const confirm = mock.fn(async () => 'confirm')
const success = mock.fn()
mock.module('element-plus', {
  namedExports: { ElMessageBox: { confirm }, ElMessage: { success } }
})
const { HttpError } = await import('../src/utils/http/error.ts')
const { useRowAction } = await import('../src/hooks/core/useRowAction.ts')

beforeEach(() => {
  confirm.mock.resetCalls()
  success.mock.resetCalls()
})

test('one action owns the row lock through confirmation, request and refresh', async () => {
  const action = useRowAction()
  const decision = Promise.withResolvers()
  const response = Promise.withResolvers()
  const refresh = Promise.withResolvers()
  confirm.mock.mockImplementationOnce(() => decision.promise)
  const request = mock.fn(() => response.promise)
  const onSuccess = mock.fn(() => refresh.promise)
  const options = {
    name: 'delete',
    confirm: { message: '确认删除？', title: '删除角色', action: '删除' },
    request,
    success: '角色已删除',
    onSuccess
  }
  const first = action.run(0, options)
  assert.equal(action.isPending(0), true)
  assert.equal(action.isPending(0, 'delete'), true)
  assert.equal(action.isPending(0, 'toggle'), false)
  assert.equal(action.isPending(1), false)
  await action.run(1, options)
  assert.equal(confirm.mock.callCount(), 1)
  assert.deepEqual(confirm.mock.calls[0].arguments, [
    '确认删除？',
    '删除角色',
    { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' }
  ])
  assert.equal(request.mock.callCount(), 0)
  decision.resolve('confirm')
  await new Promise((resolve) => setImmediate(resolve))
  await action.run(0, options)
  assert.equal(request.mock.callCount(), 1)
  assert.deepEqual(request.mock.calls[0].arguments, [0])
  assert.equal(success.mock.callCount(), 0)
  response.resolve({ id: 0 })
  await new Promise((resolve) => setImmediate(resolve))
  await action.run(1, options)
  assert.equal(confirm.mock.callCount(), 1)
  assert.equal(success.mock.calls[0].arguments[0], '角色已删除')
  assert.deepEqual(onSuccess.mock.calls[0].arguments, [{ id: 0 }])
  assert.equal(action.pending.value, true)
  refresh.resolve()
  await first
  assert.equal(action.pending.value, false)
  assert.equal(action.pendingId.value, null)
})

test('cancel and close skip mutations, success and error callbacks, and release the lock', async () => {
  const { run, pending } = useRowAction()
  const callback = mock.fn()
  for (const reason of ['cancel', 'close']) {
    confirm.mock.mockImplementationOnce(() => Promise.reject(reason))
    await run('monitor', {
      confirm: '确认操作？',
      request: callback,
      onSuccess: callback,
      onError: callback
    })
    assert.equal(pending.value, false)
  }
  assert.equal(callback.mock.callCount(), 0)
  assert.equal(success.mock.callCount(), 0)
})

test('a failed plugin toggle refreshes the list, then allows a retry without confirmation', async () => {
  const { run, isPending } = useRowAction()
  const error = new HttpError('conflict', 409)
  const request = mock.fn(async () => {})
  request.mock.mockImplementationOnce(() => Promise.reject(error))
  const onError = mock.fn()
  const options = { request, success: '已启用', onError }
  const first = run('monitor', options)
  assert.equal(isPending('monitor'), true)
  await first
  assert.equal(onError.mock.calls[0].arguments[0], error)
  assert.equal(success.mock.callCount(), 0)
  await run('monitor', options)
  assert.equal(request.mock.callCount(), 2)
  assert.equal(success.mock.callCount(), 1)
  assert.equal(confirm.mock.callCount(), 0)
})

test('unexpected errors propagate and release the lock', async () => {
  const { run, pending } = useRowAction()
  const fail = async () => {
    throw new Error('unexpected')
  }
  await assert.rejects(run(1, { request: fail }), /unexpected/)
  assert.equal(pending.value, false)
  await assert.rejects(run(1, { request: async () => {}, onSuccess: fail }), /unexpected/)
  assert.equal(pending.value, false)
})
