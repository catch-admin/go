import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { shallowRef } from 'vue'

mock.module('../src/locales/index.ts', { namedExports: { $t: (key) => key } })
const { HttpError } = await import('../src/utils/http/error.ts')
const { useFormSubmit } = await import('../src/hooks/core/useFormSubmit.ts')

test('only a mounted form that passes validation can save', async () => {
  const form = shallowRef(null)
  const save = mock.fn()
  const { submit, saving } = useFormSubmit(form, save)

  await submit()
  form.value = { validate: () => Promise.reject({ name: ['请输入名称'] }) }
  await submit()
  form.value = { validate: async () => false }
  await submit()
  assert.equal(save.mock.callCount(), 0)
  assert.equal(saving.value, false)
})

test('duplicate submits are ignored during validation and during the request', async () => {
  const validation = Promise.withResolvers()
  const request = Promise.withResolvers()
  const validate = mock.fn(() => validation.promise)
  const save = mock.fn(() => request.promise)
  const { submit, saving } = useFormSubmit(shallowRef({ validate }), save)

  const first = submit()
  await submit()
  assert.equal(saving.value, true)
  assert.equal(validate.mock.callCount(), 1)
  validation.resolve(true)
  await new Promise((resolve) => setImmediate(resolve))
  await submit()
  assert.equal(saving.value, true)
  assert.equal(save.mock.callCount(), 1)
  request.resolve()
  await first
  assert.equal(saving.value, false)
})

test('an HTTP error leaves the form ready for a corrected submission', async () => {
  const save = mock.fn(async () => {})
  save.mock.mockImplementationOnce(async () => {
    throw new HttpError('名称重复', 422)
  })
  const { submit, saving } = useFormSubmit(shallowRef({ validate: async () => true }), save)
  await submit()
  assert.equal(saving.value, false)
  await submit()
  assert.equal(save.mock.callCount(), 2)
  assert.equal(saving.value, false)
})

test('unexpected save errors remain observable and release the submit lock', async () => {
  const { submit, saving } = useFormSubmit(shallowRef({ validate: async () => true }), async () => {
    throw new Error('invalid payload')
  })
  await assert.rejects(submit(), /invalid payload/)
  assert.equal(saving.value, false)
})

test('assignment submissions distinguish unchanged, cleared and selected grants', async () => {
  const saved = []
  const { submit } = useFormSubmit(shallowRef({ validate: async () => true }), async (ids) => {
    saved.push(ids)
  })
  await submit()
  await submit([])
  await submit([4, 7])
  assert.deepEqual(saved, [undefined, [], [4, 7]])
})
