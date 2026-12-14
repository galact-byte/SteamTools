import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { SETTINGS_TABS } from '../src/utils/journal.js'
const read = name => readFileSync(new URL('../src/' + name, import.meta.url), 'utf8')
test('仅外观独立且无需账号', () => {
  const app = read('App.vue')
  assert.match(app, /import AppearanceView/)
  assert.match(app, /noAccountPages = \[[^\]]*'appearance'/)
  const accounts = read('components/AccountsView.vue')
  assert.doesNotMatch(accounts, /settingsTab === 'appearance'/)
  assert.deepEqual(SETTINGS_TABS.map(tab => tab.id), ['webkey', 'monitor', 'proxy', 'steampy', 'fx', 'cache'])
  for (const view of [accounts, read('components/AppearanceView.vue')]) {
    assert.match(view, /:tabs="SETTINGS_TABS"/)
  }
})
