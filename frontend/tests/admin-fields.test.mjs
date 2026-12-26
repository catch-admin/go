import assert from 'node:assert/strict'
import { test } from 'node:test'
import { accountFields, accountInput } from '../../plugins/admin/web/pages/admin/account.ts'
import {
  loginPolicy,
  newPasswordField,
  passwordPolicy
} from '../../plugins/admin/web/components/formFields.ts'
import { textField } from '../src/utils/form/fields.ts'
import { branchIds, excludeSubtree, filterTree } from '../src/utils/tree.ts'
import { formatDateTime } from '../src/utils/date.ts'

test('late department options preserve the original department while editing', () => {
  const original = { username: 'sample', department_id: 3 }
  const fields = accountFields(original)
  assert.equal(fields.username, 'sample')
  assert.equal(fields.department_id, 3)
  const pending = accountInput(fields, original)
  assert.equal('department_id' in pending, false)
  assert.equal('role_ids' in pending, false)
  assert.equal('position_ids' in pending, false)
  assert.equal(pending.password, undefined)
  const departments = [{ id: 3 }]
  assert.equal('department_id' in accountInput(fields, original, departments), false)
  fields.department_id = 4
  assert.equal(accountInput(fields, original, departments).department_id, 4)
  fields.department_id = undefined
  assert.equal(accountInput(fields, original, departments).department_id, 0)
})

test('position order is irrelevant, changing or clearing positions is explicit', () => {
  const original = { username: 'sample', position_ids: [2, 5] }
  const fields = accountFields(original)
  fields.position_ids = [5, 2]
  assert.equal('position_ids' in accountInput(fields, original), false)
  fields.position_ids = [2, 6]
  assert.deepEqual(accountInput(fields, original).position_ids, [2, 6])
  fields.position_ids = []
  assert.deepEqual(accountInput(fields, original).position_ids, [])
})

test('a new account can explicitly clear grants and select a department', () => {
  const fields = accountFields(null)
  fields.department_id = 2
  fields.position_ids = []
  const input = accountInput(fields, null, [{ id: 2 }], [])
  assert.equal(input.status, 1)
  assert.equal(input.department_id, 2)
  assert.deepEqual(input.position_ids, [])
  assert.deepEqual(input.role_ids, [])
})

const leaf = { id: 3, children: [] }
const branch = { id: 2, children: [leaf] }
const tree = [{ id: 1, children: [branch, { id: 4, children: [] }] }]

test('parent selection excludes the edited branch without mutating other options', () => {
  assert.deepEqual(excludeSubtree(tree, 2), [{ id: 1, children: [{ id: 4, children: [] }] }])
  assert.deepEqual(excludeSubtree(tree), tree)
  assert.deepEqual(branchIds(tree), [1, 2])
})

test('menu filters hide unmatched children while role filters retain matching subtrees', () => {
  const match = (node) => node.id === 2
  const menus = filterTree(tree, match)
  assert.deepEqual(menus, [{ id: 1, children: [{ id: 2, children: [] }] }])
  assert.deepEqual(filterTree(tree, match, { keepDescendants: true }), [
    { id: 1, children: [branch] }
  ])
  assert.deepEqual(branchIds(tree), [1, 2])
  assert.deepEqual(
    filterTree(tree, () => false),
    []
  )
})

test('date formatting keeps the browser timezone and context-specific empty states', () => {
  const value = '2026-03-01T12:34:56Z'
  assert.equal(formatDateTime(value), new Date(value).toLocaleString('zh-CN', { hour12: false }))
  assert.equal(formatDateTime(null, '尚未登录'), '尚未登录')
  assert.equal(formatDateTime('invalid'), '—')
})

test('login methods only require a usable contact on enabled accounts', () => {
  const fields = { mobile: '', status: 1 }
  assert.equal(loginPolicy(undefined, fields).hint, '')
  assert.equal(
    loginPolicy(['username', 'email', 'mobile'], fields).hint,
    '可使用用户名、邮箱或手机号登录。'
  )
  const email = loginPolicy(['email'], fields)
  assert.equal(email.rules.email[0].required, true)
  assert.equal(email.hint, '可使用邮箱登录。')
  assert.equal(loginPolicy(['mobile'], fields).rules.mobile[0].required, true)
  assert.ok(!loginPolicy(['username', 'email'], fields).rules.email[0].required)
  assert.ok(!loginPolicy(['email'], { ...fields, status: 2 }).rules.email[0].required)

  const both = loginPolicy(['mobile', 'email'], fields)
  const check = both.rules.email.find((r) => r.validator).validator
  check({}, '', (err) => assert.match(err.message, /邮箱或手机号/))
  check({}, 'demo@example.test', assert.ifError)
  fields.mobile = '13800000000'
  check({}, '', assert.ifError)
})

test('configured password requirements affect hints and validation', () => {
  const policy = passwordPolicy({ min_length: 9, require_uppercase: true, require_symbol: true })
  assert.match(policy.hint, /9 个字符.*大写字母、特殊字符/)
  policy.rule.validator({}, 'Testtestt', (err) => assert.match(err.message, /特殊字符/))
  policy.rule.validator({}, 'Testtest!', assert.ifError)
})

test('contact fields keep trimming and input options without affecting other fields', () => {
  const phone = textField('mobile', '手机号', '请输入手机号', 11, {
    type: 'tel',
    autocomplete: 'tel',
    clearable: true
  })
  assert.deepEqual(phone.props, {
    type: 'tel',
    autocomplete: 'tel',
    clearable: true,
    placeholder: '请输入手机号',
    maxlength: 11,
    modelModifiers: { trim: true }
  })
  assert.equal(textField('email', '邮箱', '可选', 255).props.type, undefined)
})

test('password fields keep whitespace and distinct autofill names', () => {
  for (const key of ['password', 'password_confirmation']) {
    const { props } = newPasswordField(key, '新密码', '请输入新密码')
    assert.equal(props.name, key)
    assert.equal(props.type, 'password')
    assert.equal(props.autocomplete, 'new-password')
    assert.equal(props.modelModifiers, undefined)
  }
})

test('Admin menus and form policies use English without changing their stored values', async (t) => {
  const { default: i18n, formatMenuTitle } = await import('../src/locales/index.ts')
  const locale = i18n.global.locale
  t.after(() => {
    locale.value = 'zh'
  })
  locale.value = 'en'
  assert.equal(formatMenuTitle('权限管理'), 'Access control')
  assert.equal(formatMenuTitle('admin.navigation.positions'), 'Positions')
  assert.equal(formatMenuTitle('自定义岗位'), '自定义岗位')
  const methods = ['username', 'email']
  assert.equal(loginPolicy(methods, { mobile: '' }).hint, 'Sign in with Username or Email.')
  assert.deepEqual(methods, ['username', 'email'])
  const policy = passwordPolicy({ min_length: 9, require_uppercase: true })
  policy.rule.validator({}, 'Short', (err) =>
    assert.equal(err.message, 'Use at least 9 characters')
  )
  locale.value = 'zh'
  assert.equal(formatMenuTitle('admin.navigation.positions'), '岗位管理')
})
