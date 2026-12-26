import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createI18n } from 'vue-i18n'
import { pluginMessages } from '../src/locales/plugins.ts'

const { t } = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'zh',
  missingWarn: false,
  fallbackWarn: false,
  messages: pluginMessages({
    '../plugins/news/lang/en.json': {
      'item.title': 'News',
      greeting: ':name :Name :NAME :unknown @example.org | {v} <id>',
      items: { '=0': 'Empty', one: 'One item', other: ':count items' },
      drafts: { one: '', other: ':count in draft' }
    },
    '../plugins/docs/lang/en.json': { 'item.title': 'Docs', missing: '' },
    '../plugins/docs/lang/zh-CN.json': { missing: '文档' }
  })
}).global

test('plugin keys are scoped by directory and empty translations fall back to Chinese', () => {
  assert.equal(t('news.item.title'), 'News')
  assert.equal(t('docs.item.title'), 'Docs')
  assert.equal(t('docs.missing'), '文档')
})

test('Laravel replacements respect case and do not reinterpret text or values as Vue templates', () => {
  assert.equal(
    t('news.greeting', { name: 'ada:v', v: 'nested' }),
    'ada:v Ada:v ADA:V :unknown @example.org | {v} <id>'
  )
})

test('plugin plurals prefer exact matches and support numeric and named counts', () => {
  assert.equal(t('news.items', 0), 'Empty')
  assert.equal(t('news.items', 1), 'One item')
  assert.equal(t('news.items', { count: 2 }), '2 items')
  assert.equal(t('news.drafts', 1), '1 in draft')
})
