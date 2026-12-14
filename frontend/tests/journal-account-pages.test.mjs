import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { runInNewContext } from 'node:vm'
import { validateSteamId64 } from '../src/utils/steamIdList.js'

const view = name => readFileSync(new URL(`../src/components/${name}.vue`, import.meta.url), 'utf8')
const accounts = view('AccountsView')

// 运行实际提交路径，以绑定替身记录最终传参，不接触本机账号。
async function add(steamId, globalKey = false) {
  const calls = []
  const noop = () => {}
  const context = {
    form: { value: { label: '', steamId, webKey: '', region: 'CN' } },
    globalKeyHas: { value: globalKey }, isEditing: { value: false },
    fieldErrors: {}, loading: {}, accountModalOpen: {}, validateSteamId64,
    AddAccount: (...args) => calls.push(args), normalizeRegion: v => v,
    emit: noop, resetForm: noop, logApp: noop, reload: noop, loadGlobalKey: noop,
  }
  await runInNewContext(accounts.match(/async function submit\(\) \{[\s\S]*?\n\}/)[0] + '\nsubmit()', context)
  return { calls, errors: context.fieldErrors.value }
}

test('手动添加 SteamID64 不要求账号或全局 Key', async () => {
  const { calls, errors } = await add(' 76561198000000001 ')
  assert.deepEqual(calls, [['', '76561198000000001', '', 'CN']])
  assert.equal(errors.webKey, '')
})
test('自定义名仍需 Key，空输入不能提交', async () => {
  const missing = await add('nickname')
  assert.equal(missing.calls.length, 0)
  assert.match(missing.errors.webKey, /Key/)
  assert.equal((await add('nickname', true)).calls.length, 1)
  assert.ok((await add(' ')).errors.steamId)
})
test('账号双页保留批量操作，外观和设置共用目录', () => {
  assert.ok(accounts.includes('切换账号') && accounts.includes('账号管理'))
  for (const action of ['toggleSelectAll', 'goCompare', 'exportBackup', 'importBackup', 'setActive']) {
    assert.ok(accounts.slice(accounts.indexOf('<template>')).includes(action))
  }
  const appearance = view('AppearanceView')
  assert.ok(appearance.includes('theme-toggle'))
  for (const source of [accounts, appearance]) {
    assert.ok(source.includes('<SettingsLeaves') && source.includes('section-change'))
  }
})
