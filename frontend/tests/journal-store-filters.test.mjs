import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { transformSync } from 'esbuild'
import { compileScript, parse } from 'vue/compiler-sfc'
import * as Vue from 'vue'
import * as regions from '../src/utils/regions.js'

function load(code, deps) {
  const mod = {}
  new Function('module', 'require', transformSync(code, { format: 'cjs' }).code)(mod, id => deps[id] || {})
  return mod.exports
}
const read = path => readFileSync(new URL(`../src/${path}`, import.meta.url), 'utf8')
const filter = load(read('utils/storeBrowseFilter.js'), { './regions.js': regions })
const { descriptor } = parse(read('components/StoreBrowseView.vue'))
const { content } = compileScript(descriptor, { id: 'browse' })
function setup() {
  const queries = [], notices = []
  const view = load(content, {
    vue: { ...Vue, onMounted() {}, onUnmounted() {} },
    '../composables/useAppConfirm.js': { useAppConfirm: () => () => {} },
    '../utils/storeBrowseFilter.js': filter,
    '../composables/useFx.js': { fxEnabled: Vue.ref(false), fxUnify: Vue.ref(false) },
    '../../wailsjs/go/main/App': { SearchStoreBrowse(q) { queries.push(q); return { items: [] } } },
  }).default
  const page = Vue.proxyRefs(view.setup({ mode: 'store', region: 'CN' }, { expose() {}, emit: (_, msg) => notices.push(msg) }))
  return { page, queries, notices }
}

test('商店筛选独占右页，编辑与返回不发请求、不改已应用的商品类型', () => {
  const { page, queries } = setup()
  page.openFilters()
  page.draft.types.game = false
  page.draft.types.dlc = true
  page.toggleQuick({ id: 19, name: '动作' })
  page.closeFilters()
  page.openFilters()
  assert.equal(page.draft.types.game, true)
  assert.equal(page.draft.types.dlc, false)
  assert.equal(page.draft.tags, '')
  assert.equal(queries.length, 0)
  assert.doesNotMatch(descriptor.template.content, /<details class="filters"|type="checkbox"/)
})

test('无类型或未知标签保留草稿，合法条件一次提交，重置后取消不影响列表', () => {
  const { page, queries, notices } = setup()
  page.catalog = [{ id: 19, name: '动作', nameEn: 'Action' }]
  page.openFilters()
  page.draft.types.game = false
  page.applyFilters()
  page.draft.types.dlc = true
  page.draft.tags = '不存在'
  page.applyFilters()
  assert.equal(queries.length, 0)
  assert.equal(notices.length, 2)
  Object.assign(page.draft, { price: 75, onlyDiscount: true, hideFree: true, chineseOnly: true, tags: '动作，Action' })
  page.applyFilters()
  assert.equal(page.draft, null)
  assert.equal(queries.length, 1)
  const { category1, tagIds, maxPrice, specials, hideFree, chineseOnly } = queries[0]
  assert.deepEqual([category1, tagIds, maxPrice, specials, hideFree, chineseOnly], ['21', '19', '75', true, true, true])
  page.openFilters()
  page.resetFilters()
  assert.equal(page.draft.types.game, true)
  assert.equal(page.draft.tags, '')
  page.closeFilters()
  page.openFilters()
  assert.equal(page.draft.price, 75)
  assert.equal(page.draft.types.dlc, true)
  assert.equal(queries.length, 1)
})
