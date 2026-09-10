import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
const read = name => readFileSync(new URL('../src/' + name, import.meta.url), 'utf8')
test('仅外观独立且无需账号', () => {
  const app = read('App.vue')
  assert.match(app, /import AppearanceView/)
  assert.match(app, /noAccountPages = \[[^\]]*'appearance'/)
  const accounts = read('components/AccountsView.vue')
  assert.doesNotMatch(accounts, /settingsTab === 'appearance'/)
  for (const id of ['webkey', 'monitor', 'proxy', 'steampy', 'fx', 'cache']) assert.match(accounts, new RegExp("id: '" + id + "'"))
})
