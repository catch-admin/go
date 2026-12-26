import assert from 'node:assert/strict'
import { test } from 'node:test'
import { effectScope, nextTick, reactive, shallowRef } from 'vue'
import { useTreeExpansion } from '../src/hooks/core/useTreeExpansion.ts'

const child = { id: 2, children: [{ id: 3, children: [] }] }
const parent = { id: 1, children: [child] }

function mount(t, rows, options = {}) {
  const scope = effectScope()
  t.after(() => scope.stop())
  return scope.run(() => useTreeExpansion(rows, options))
}

test('individual expansion and the toolbar stay in sync and ignore detail rows', (t) => {
  const tree = mount(t, [parent])
  assert.equal(tree.hasBranches.value, true)
  assert.deepEqual(tree.expandedKeys.value, [])
  tree.onExpandChange(parent, true)
  tree.onExpandChange(child, [parent])
  assert.deepEqual(tree.expandedKeys.value, ['1'])
  assert.equal(tree.allExpanded.value, false)
  tree.toggleAll()
  assert.deepEqual(tree.expandedKeys.value, ['1', '2'])
  assert.equal(tree.allExpanded.value, true)
  tree.onExpandChange(child, false)
  assert.equal(tree.allExpanded.value, false)
  tree.toggleAll()
  tree.toggleAll()
  assert.deepEqual(tree.expandedKeys.value, [])
})

test('clearing a remote filter restores hidden branches after the full list arrives', async (t) => {
  const rows = shallowRef([parent])
  const options = reactive({ filtering: false, loading: false })
  const tree = mount(t, rows, options)
  tree.onExpandChange(child, true)
  options.filtering = true
  rows.value = [{ id: 1, children: [{ id: 2, children: [] }] }]
  await nextTick()
  assert.deepEqual(tree.expandedKeys.value, ['1'])
  tree.toggleAll()
  assert.deepEqual(tree.expandedKeys.value, [])
  options.filtering = false
  options.loading = true
  await nextTick()
  rows.value = [parent]
  options.loading = false
  await nextTick()
  assert.deepEqual(tree.expandedKeys.value, ['2'])
})

test('async trees apply defaults to new branches and forget removed keys', async (t) => {
  const rows = shallowRef([])
  const tree = mount(t, () => rows.value, { defaultExpanded: true })
  assert.equal(tree.hasBranches.value, false)
  assert.equal(tree.allExpanded.value, false)
  rows.value = [parent]
  await nextTick()
  assert.deepEqual(tree.expandedKeys.value, ['1', '2'])
  tree.onExpandChange(child, false)
  rows.value = structuredClone([parent])
  await nextTick()
  assert.deepEqual(tree.expandedKeys.value, ['1'])
  rows.value = []
  await nextTick()
  rows.value = [parent]
  await nextTick()
  assert.deepEqual(tree.expandedKeys.value, ['1', '2'])
})

test('custom row keys and child fields match the keys used by the table', (t) => {
  const root = { meta: { code: 'a' }, items: [{ meta: { code: 'b' } }] }
  for (const rowKey of ['meta.code', (row) => row.meta.code]) {
    const tree = mount(t, [root], { rowKey, children: 'items' })
    tree.onExpandChange(root, true)
    assert.deepEqual(tree.expandedKeys.value, ['a'])
    assert.equal(tree.allExpanded.value, true)
  }
})
