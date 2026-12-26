import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  affectsUserRoles,
  permissionOptions
} from '../../plugins/admin/web/pages/role/permissions.ts'

test('role changes affect the old role code and assigned descendants only', () => {
  const role = { code: 'team', children: [{ code: 'editor', children: [] }] }
  assert.equal(affectsUserRoles(role, ['team']), true)
  assert.equal(affectsUserRoles(role, ['editor']), true)
  assert.equal(affectsUserRoles(role, ['other']), false)
})

const edit = { id: 3, type: 3, title: '编辑', children: [] }
const remove = { id: 4, type: 3, title: '删除', children: [] }
const menu = { id: 2, type: 2, title: '角色管理', children: [edit, remove] }
const folder = { id: 1, type: 1, title: '系统管理', children: [menu] }
const options = { nodes: [folder], ids: [3, 4] }

test('a top-level role sees the whole tree with its own grants', () => {
  assert.deepEqual(permissionOptions(options), options)
})

test('adding actions to a page leaves the new actions unchecked', () => {
  const result = permissionOptions({ nodes: [menu], ids: [menu.id] })
  assert.deepEqual(result, { nodes: [menu], ids: [] })
})

test('a child role only shows parent permissions and checks its own matching grants', () => {
  assert.deepEqual(permissionOptions(options, [3]), {
    nodes: [{ ...folder, children: [{ ...menu, children: [edit] }] }],
    ids: [3]
  })
  assert.deepEqual(permissionOptions(options, []), { nodes: [], ids: [] })
  assert.deepEqual(permissionOptions(options, [3, 4]), options)
})

test('a new child starts with no permissions checked even when its parent has grants', () => {
  assert.deepEqual(permissionOptions({ ...options, ids: [] }, [4]), {
    nodes: [{ ...folder, children: [{ ...menu, children: [remove] }] }],
    ids: []
  })
})

test('actions with the same title keep their own page and original IDs', () => {
  const other = { ...menu, id: 5, title: '菜单管理', children: [{ ...edit, id: 6 }] }
  const result = permissionOptions({ nodes: [menu, other], ids: [3] }, [3, 6])
  assert.deepEqual(result.nodes, [{ ...menu, children: [edit] }, other])
  assert.deepEqual(result.ids, [3])
})

test('empty directories disappear but a page without actions can be granted directly', () => {
  const empty = { ...folder, id: 5, children: [] }
  const page = { ...menu, id: 6, children: [] }
  const tree = { nodes: [empty, folder, page], ids: [5, 1, 2, 6, 3] }
  assert.deepEqual(permissionOptions(tree, [1, 2, 5, 6]), { nodes: [page], ids: [6] })
  assert.deepEqual(permissionOptions(tree), { nodes: [folder, page], ids: [6, 3] })
})
