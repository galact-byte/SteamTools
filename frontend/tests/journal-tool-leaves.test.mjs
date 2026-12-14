import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { fileURLToPath } from 'node:url'
import { build } from 'esbuild'
import { compileScript, parse } from 'vue/compiler-sfc'
import { h } from 'vue'
import { renderToString } from 'vue/server-renderer'

async function render(name, props = {}, logs = []) {
  const result = await build({
    entryPoints: [fileURLToPath(new URL(`../src/components/${name}View.vue`, import.meta.url))],
    define: { __APP_VERSION__: '"test"', __APP_BUILD_TIME__: '"test"' },
    platform: 'node', bundle: true, write: false, external: ['vue'],
    plugins: [{ name: 'vue', setup(builder) {
      builder.onLoad({ filter: /\.vue$/ }, async ({ path }) => {
        const { descriptor } = parse(await readFile(path, 'utf8'), { filename: path })
        return { contents: compileScript(descriptor, { id: path, inlineTemplate: true }).content }
      })
    } }],
  })
  const mod = {}
  new Function('module', 'require', 'localStorage', result.outputFiles[0].text)(mod, createRequire(import.meta.url), {
    getItem: () => JSON.stringify(logs),
  })
  const html = await renderToString(h(mod.exports.default, props))
  assert.equal(html.includes('<h2'), false)
  return html
}

test('新闻可选文章，正文保留来源、摘要和原文入口，列表仍能导出', async () => {
  const html = await render('News', { result: { items: [
    { title: '活动', summary: '活动说明', author: '编辑部', url: 'https://example.org' }, { title: '更新' },
  ] } })
  assert.match(html, /<select[^]*活动[^]*更新[^]*<\/select>/)
  assert.match(html, /<article[^]*编辑部[^]*活动说明[^]*原文/)
  assert.match(html, /导出 Excel/)
})

test('榜单详情区分零人和无峰值记录，保留榜单选择和导出', async () => {
  const html = await render('PlayersOnline', { result: { boards: [
    { id: 'a', title: '热玩', items: [{ name: '游戏甲', appId: 12, rank: 1, hasCurrent: true, currentPlayers: 0, hasPeak: false }] },
    { id: 'b', title: '畅销', items: [] },
  ] } })
  assert.match(html, /畅销/)
  assert.match(html, /<select[^]*游戏甲[^]*<\/select>/)
  assert.match(html, /<dl[^]*在线[^]*<dd[^>]*>0<\/dd>[^]*峰值[^]*<dd[^>]*>—<\/dd>/)
  assert.match(html, /导出 CSV/)
})

test('捆绑由键盘选择，首屏可读简介并显式请求档位', async () => {
  const html = await render('HumbleBundles', { result: { items: [{ name: '合集', path: '/games/test', blurb: '介绍' }] } })
  assert.match(html, /<select[^]*合集[^]*<\/select>/)
  assert.match(html, /介绍/)
  assert.match(html, /<button[^>]*>[^<]*档位/)
})

test('日志显示时间、级别和动作，筛选状态可读且保留清空、导出', async () => {
  const html = await render('Logs', {}, [{ at: '2026-01-02T03:04:05Z', level: 'warn', page: 'news', action: '刷新', summary: '超时' }])
  assert.match(html, /aria-pressed="true"[^>]*>全部/)
  assert.match(html, /<time[^]*警告[^]*刷新[^]*超时/)
  assert.match(html, /清空/)
  assert.match(html, /导出 txt/)
})
