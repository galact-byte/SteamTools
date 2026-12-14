import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import { buildSync } from 'esbuild'
import { compileScript, parse } from 'vue/compiler-sfc'
import { h, ref } from 'vue'
import { renderToString } from 'vue/server-renderer'

const ids = '76561198000000001\n76561198000000002'
const jobs = { compareState: {}, hydrateCompareKind() {}, comparePayloadOf: kind => ({ steamIds: ids, includeZero: kind === 'library' }) }
const require = createRequire(import.meta.url)
const components = {}
function load(name) {
  const file = fileURLToPath(new URL(`../src/components/${name}.vue`, import.meta.url))
  const { descriptor } = parse(readFileSync(file, 'utf8'))
  const { content } = compileScript(descriptor, { id: name, inlineTemplate: true })
  const result = buildSync({
    stdin: { contents: content, resolveDir: dirname(file) }, platform: 'node', bundle: true, write: false,
    external: ['vue', '*.vue', '*/compareJobs.js', '*/enrichTasks.js', '*/useBatchProgress.js', '*/useAppConfirm.js'],
  })
  const mod = {}
  new Function('module', 'require', result.outputFiles[0].text)(mod, id => {
    if (id.endsWith('.vue')) return components[id] || (() => null)
    if (id.endsWith('/compareJobs.js')) return jobs
    if (id.endsWith('/enrichTasks.js')) return { ensureTaskSystem() {} }
    if (id.endsWith('/useBatchProgress.js')) return { useBatchProgress: () => ref(null) }
    if (id.endsWith('/useAppConfirm.js')) return { useQueryHotkey: () => ref(0) }
    return require(id)
  })
  components[`./${name}.vue`] = mod.exports.default
  return mod.exports.default
}
load('CompareShell')
load('CompareSummary')
components['./DataTable.vue'] = {
  props: ['columns', 'rows', 'exportName'],
  setup: props => () => h('table', `${props.exportName}:${props.columns.map(c => c.key).join(',')}:${props.rows.length}`),
}
load('CompareInspectResult')
components['./LibraryCompareView.vue'] = () => h('table', '实际库结果')
const hub = load('CompareHub')
const inspect = load('AccountInspectView')

test('比对和独立检查入口均提供双页、六项目录和正确的默认选项', async () => {
  for (const [view, title] of [[hub, '游戏库'], [inspect, '账号检查']]) {
    const html = await renderToString(h(view, { prefillIds: ids }))
    assert.ok(html.includes('leaf-pair'))
    assert.equal(html.match(/aria-pressed=/g)?.length, 6)
    assert.match(html, new RegExp(`aria-pressed="true"[^>]*>[^]*?${title}`))
    assert.ok(html.includes(`<h2>${title}</h2>`))
  }
})

test('缓存只展示给相同的账号组，其他预填账号不能展开旧表', async () => {
  jobs.compareState.library = { result: {} }
  const render = prefillIds => renderToString(h(hub, { prefillIds }))
  const same = await render(ids.split('\n').reverse().join('\n'))
  assert.ok(same.includes('跨页查看'))
  assert.ok(same.includes('实际库结果'))
  const changed = await render(ids.replace('002', '003'))
  assert.ok(!changed.includes('跨页查看'))
  assert.ok(!changed.includes('实际库结果'))
})

test('账号检查保留九列、导出标识与封禁摘要', async () => {
  jobs.compareState.inspect = { result: { rows: ids.split('\n').map(steamId => ({ steamId, status: 'ok', vacBanned: true })) } }
  const html = await renderToString(h(inspect, { prefillIds: ids }))
  assert.ok(html.includes('account_inspect:account,steamId,label,personaName,playerLevel,gameCount,ban,timeCreated,message:2'))
  assert.ok(html.includes('有封禁'))
  assert.ok(html.includes('刷新比对'))
})

test('账号下限、成就游戏编号和正在查询的禁用状态', async () => {
  const render = (initialKind, prefillIds) => renderToString(h(hub, { initialKind, prefillIds }))
  const disabled = html => /class="btn primary" disabled/.test(html)
  const single = ids.split('\n')[0]
  assert.ok(disabled(await render('library', single)))
  assert.ok(!disabled(await render('inspect', single)))
  assert.ok(disabled(await render('achievement', ids)))
  for (const kind of ['wishlist', 'playtime', 'friends']) assert.ok(!disabled(await render(kind, ids)))
  jobs.compareState.friends = { loading: true }
  const loading = await render('friends', ids)
  assert.ok(disabled(loading))
  assert.ok(loading.includes('取消'))
})
