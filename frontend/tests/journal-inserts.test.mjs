import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from 'vue/compiler-sfc'

function component(name) {
  const source = readFileSync(new URL(`../src/components/${name}.vue`, import.meta.url), 'utf8')
  const { descriptor, errors } = parse(source)
  assert.deepEqual(errors, [])
  return descriptor
}

test('导出夹页保留字段、汇总与两种保存路径，空数据不可提交', () => {
  const { template, scriptSetup } = component('ExportPicker')
  assert.ok(template.content.includes('<JournalInsert v-if="open"'))
  assert.ok(template.content.includes('v-model="selected"'))
  assert.ok(template.content.includes('class="export-preview"'))
  assert.ok(template.content.includes('cellOf(row, field)'))
  assert.ok(template.content.includes('rows.slice(0, 10)'))
  assert.ok(template.content.includes('!rows.length'))
  for (const kind of ['csv', 'xlsx']) assert.ok(template.content.includes(`doExport('${kind}')`))
  for (const key of ['summaryItems', 'field.accessor', 'ExportTableXLSX(payload())', 'ExportTableCSV(payload())']) assert.ok(scriptSetup.content.includes(key))
})

test('历史夹页在二次导出时仍保留快照与差异', () => {
  const { content } = component('OwnedGamesView').template
  assert.ok(content.includes('<JournalInsert v-if="histOpen"'))
  for (const key of ['snapA', 'snapB', 'histDiff.added', 'histDiff.removed', 'histExportOpen = true', ':rows="histRows"', '@close="histExportOpen = false"']) assert.ok(content.includes(key))
  assert.ok(!content.includes('modal-backdrop'))
})

test('导出和历史对比占满书页，只有确认保留短便签', () => {
  for (const name of ['ExportPicker', 'OwnedGamesView']) {
    assert.match(component(name).template.content, /<JournalInsert [^>]*\bfull-page\b/)
  }
  assert.doesNotMatch(component('ConfirmDialog').template.content, /full-page/)
  assert.match(component('JournalInsert').template.content, /'leaf-wide': fullPage/)
})

test('确认夹页默认聚焦取消，关闭不触发确认', () => {
  const { content } = component('ConfirmDialog').template
  assert.ok(content.includes('<JournalInsert v-if="open"'))
  assert.match(content, /@close="emit\('cancel'\)"/)
  assert.match(content, /<button[^>]*autofocus[^>]*@click="emit\('cancel'\)"/)
  assert.ok(content.includes(`@click="emit('confirm')"`))
  assert.ok(content.includes(`danger ? 'danger' : 'primary'`))
})

test('原生夹页继承手账主题，随书本缩放，卸载时关闭并归还焦点', () => {
  const { template, scriptSetup } = component('JournalInsert')
  assert.ok(template.content.includes('to=".journal"'))
  assert.match(template.content, /<dialog[^>]*:aria-label=/)
  assert.ok(template.content.includes('@cancel.prevent'))
  for (const key of ['showModal()', 'onBeforeUnmount', '.close()', 'ResizeObserver', '.book', 'disconnect()']) assert.ok(scriptSetup.content.includes(key), key)
})
