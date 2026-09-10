import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
const source = readFileSync(new URL('../src/components/AppearanceView.vue', import.meta.url), 'utf8')
test('市场由背景区入口打开，并自动搜索首页', () => {
 assert.match(source, /@click="openMarket"/)
 assert.match(source, /async function openMarket\([\s\S]*?searchMarket\(1\)/)
 assert.match(source, /role="dialog"/)
 assert.match(source, /v-if="marketOpen"/)
})
test('市场保护过期请求并显示缩略图失败重试', () => {
 assert.match(source, /seq !== requestSeq/)
 assert.match(source, /图片加载失败/)
 assert.match(source, /retryThumbnail/)
 assert.doesNotMatch(source, /currentTarget.src = item.imageURL/)
})
