import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse, compileScript } from 'vue/compiler-sfc'

function view(name) {
  const filename = `${name}.vue`
  const source = readFileSync(new URL(`../src/components/${filename}`, import.meta.url), 'utf8')
  const { descriptor, errors } = parse(source, { filename })
  assert.deepEqual(errors, [])
  compileScript(descriptor, { id: name, inlineTemplate: true })
  return { html: descriptor.template.content, script: descriptor.scriptSetup.content }
}

test('账号编辑、本机导入与备份恢复共用右页，保留本机读取说明与覆盖确认', () => {
  const { html, script } = view('AccountsView')
  assert.ok(!/Teleport|modal-backdrop/.test(html))
  assert.match(html, /v-show="!editorOpen"/)
  const editor = html.slice(html.indexOf('class="leaf account-editor"'))
  for (const action of ['submit', 'confirmImportLocal', 'confirmExport', 'doImport(true)', 'doImport(false)']) {
    assert.ok(editor.includes(action), action)
  }
  assert.match(editor, /只读取本机 Steam/)
  assert.match(script, /if \(!merge\)[\s\S]*await confirm\([\s\S]*if \(!ok\)[\s\S]*ImportAccountsBackupFile/)
})

test('账号内页 Esc 优先退出表单并清理输入，返回原入口', () => {
  const { script } = view('AccountsView')
  assert.match(script, /watch\(escapeTick,[\s\S]*if \(editorOpen.value\) return closeEditor\(\)/)
  assert.match(script, /function closeEditor\(\)[\s\S]*resetBackupSecrets\(\)/)
  assert.match(script, /editorTrigger\?\.focus\(/)
})

test('壁纸市场在外观右页非模态切换，可退出并恢复焦点', () => {
  const { html, script } = view('AppearanceView')
  assert.ok(!/Teleport|modal-backdrop|aria-modal="true"|trapMarketFocus/.test(html))
  assert.match(html, /<SettingsLeaves[\s\S]*v-show="!marketOpen"[\s\S]*v-if="marketOpen"[\s\S]*market-grid[\s\S]*<\/SettingsLeaves>/)
  assert.match(script, /watch\(escapeTick,/)
  assert.match(script, /function closeMarket\(\)[\s\S]*requestSeq\+\+[\s\S]*nextTick[\s\S]*marketTrigger.value\?\.focus/)
})
