import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse } from 'vue/compiler-sfc'

const source = readFileSync(new URL('../src/components/OwnedGamesView.vue', import.meta.url), 'utf8')
const { descriptor, errors } = parse(source)
const template = descriptor.template.content

test('批量清单独立书页只有一个搜索入口，筛选与虚拟表并列', () => {
  assert.deepEqual(errors, [])
  assert.equal(template.match(/type="search"/g)?.length, 1)
  assert.ok(/class="leaf-wide[^"]*"[\s\S]*class="leaf-head"[\s\S]*<h1>批量清单<\/h1>[\s\S]*v-model="search"/.test(template))
  const body = template.slice(template.indexOf('class="leaf-body'), template.indexOf('class="leaf-foot'))
  assert.ok(/<aside[\s\S]*v-model="libTab"[\s\S]*v-model="genreFilter"[\s\S]*<\/aside>[\s\S]*ref="tableWrapRef"[\s\S]*in windowGames/.test(body))
})

test('固定页脚可切换批量动作与真实导出，保留历史和 Excel 字段选择', () => {
  const foot = template.slice(template.indexOf('class="leaf-foot'), template.indexOf('</footer>'))
  for (const action of ['startGenres', 'startCompare', 'startCdkMatch', 'exportJSON', 'exportCSV', 'exportOpen = true']) {
    assert.ok(foot.includes(action), action)
  }
  assert.equal(template.match(/<ExportPicker/g)?.length, 2)
  assert.ok(template.includes('histOpen = true'))
})
