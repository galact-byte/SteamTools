import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { SETTINGS_TABS } from '../src/utils/journal.js'

const read = name => readFileSync(new URL('../src/' + name, import.meta.url), 'utf8')

test('仅外观独立且无需账号', () => {
  const settingsSpace = read('components/DesktopSettingsSpace.vue')
  assert.match(settingsSpace, /import AppearanceView/)
  assert.match(settingsSpace, /<AppearanceView\s+v-if="section === 'appearance'"/)
  const accounts = read('components/AccountsView.vue')
  assert.doesNotMatch(accounts, /settingsTab === 'appearance'/)
  assert.deepEqual(SETTINGS_TABS.map(tab => tab.id), ['webkey', 'monitor', 'proxy', 'steampy', 'fx', 'cache'])
})
