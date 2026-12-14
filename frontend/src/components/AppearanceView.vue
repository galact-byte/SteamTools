<script setup>
import { ref, nextTick, onBeforeUnmount } from 'vue'
import Icon from './Icon.vue'
import SettingsLeaves from './SettingsLeaves.vue'
import { SETTINGS_TABS } from '../utils/journal.js'
import { wallpaper, applyOnlineWallpaper, pickWallpaperImage, clearWallpaper, setMask, setBlur, setPanel, setFillMode, setEnabled } from '../composables/useWallpaper.js'

defineProps({
  theme: { type: String, default: 'light' },
  accountLabel: { type: String, default: '' },
})
const emit = defineEmits(['toast', 'theme-change', 'section-change'])
const error = ref('')
const busy = ref(false)
const applyingId = ref('')
const query = ref('')
const category = ref('all')
const results = ref([])
const marketBusy = ref(false)
const marketError = ref('')
const marketPage = ref(1)
const marketLastPage = ref(1)
const marketOpen = ref(false)
const marketDialog = ref(null)
const marketTrigger = ref(null)
const failedThumbnails = ref({})
const thumbnailAttempts = ref({})
let requestSeq = 0
async function openMarket() {
  marketOpen.value = true
  await nextTick()
  marketDialog.value?.querySelector('input')?.focus()
  await searchMarket(1)
}
function closeMarket() {
  if (busy.value) return
  marketOpen.value = false
  requestSeq++
  marketBusy.value = false
  marketTrigger.value?.focus()
}
function trapMarketFocus(event) {
  if (event.key !== 'Tab') return
  const controls = [...marketDialog.value.querySelectorAll('button:not(:disabled), input, select, a[href]')]
  const first = controls[0], last = controls.at(-1)
  if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last?.focus() }
  else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first?.focus() }
}
function retryThumbnail(id) {
  thumbnailAttempts.value[id] = (thumbnailAttempts.value[id] || 0) + 1
  delete failedThumbnails.value[id]
}
onBeforeUnmount(() => { requestSeq++ })
async function searchMarket(page = 1) {
  const seq = ++requestSeq
  marketBusy.value = true; marketError.value = ''
  try {
    const api = window.go?.main?.App
    if (!api?.SearchWallhaven) throw new Error('桌面接口尚未就绪')
    const r = await api.SearchWallhaven({ query: query.value.trim(), category: category.value, page })
    if (seq !== requestSeq) return
    failedThumbnails.value = {}
    results.value = r.items || []; marketPage.value = r.page || page; marketLastPage.value = r.lastPage || page
  } catch (e) {
    if (seq !== requestSeq) return
    marketError.value = `${e?.message || String(e)}${results.value.length ? '；仍显示上次成功加载的结果。' : ''}`
  } finally { if (seq === requestSeq) marketBusy.value = false }
}
async function applyOnline(item) {
  if (busy.value) return
  busy.value = true; applyingId.value = item.id; marketError.value = ''
  try {
    const result = await applyOnlineWallpaper(item.imageURL)
    if (!result.ok) throw new Error(result.message)
    emit('toast', '壁纸已应用')
  } catch (e) { marketError.value = e?.message || String(e) }
  finally { busy.value = false; applyingId.value = '' }
}
async function changeImage(remove = false) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    const result = await (remove ? clearWallpaper() : pickWallpaperImage())
    if (!result.ok) error.value = result.message
  } finally { busy.value = false }
}
</script>

<template>
  <SettingsLeaves section="appearance" :tabs="SETTINGS_TABS" :account-label="accountLabel" @section-change="emit('section-change', $event)">
    <div class="appearance-view">
      <div class="appearance-actions">
        <button type="button" class="btn ghost theme-toggle" @click="emit('theme-change', theme === 'dark' ? 'light' : 'dark')">
          <Icon :name="theme === 'dark' ? 'sun' : 'moon'" :size="18" />{{ theme === 'dark' ? '切换浅色' : '切换深色' }}
        </button>
      </div>
      <h3>工作区背景</h3>
      <div class="appearance-actions">
        <button type="button" class="btn" :disabled="busy" @click="changeImage()"><Icon name="image" :size="16" />{{ wallpaper.file ? '更换图片' : '选择图片' }}</button>
        <button ref="marketTrigger" type="button" class="btn" :disabled="busy" @click="openMarket">壁纸市场</button>
        <button type="button" class="btn" :disabled="busy || !wallpaper.file" @click="changeImage(true)">移除图片</button>
      </div>
      <p class="hint">支持 PNG、JPEG、静态 WebP，最大 16 MB。</p>
      <p v-if="error" role="alert" class="appearance-error">{{ error }}</p>
      <template v-if="wallpaper.file">
        <label class="appearance-check"><input type="checkbox" :checked="wallpaper.enabled" @change="setEnabled($event.target.checked)" />启用背景图片</label>
        <label class="appearance-field">填充方式
          <select :value="wallpaper.fillMode" :disabled="!wallpaper.enabled" @change="setFillMode($event.target.value)">
            <option value="cover">覆盖（裁切边缘）</option><option value="contain">适应（完整显示）</option><option value="center">居中</option><option value="tile">平铺</option>
          </select>
        </label>
        <label class="appearance-slider">遮罩不透明度 {{ Math.round(wallpaper.mask * 100) }}%
          <input type="range" min="0" max="100" step="2" :value="Math.round(wallpaper.mask * 100)" :disabled="!wallpaper.enabled" @input="setMask($event.target.value / 100)" />
          <span class="hint">越高，图片越向主题背景色淡化，文字越清晰。</span>
        </label>
        <label class="appearance-slider">面板不透明度 {{ Math.round(wallpaper.panel * 100) }}%
          <input type="range" min="15" max="100" step="5" :value="Math.round(wallpaper.panel * 100)" :disabled="!wallpaper.enabled" @input="setPanel($event.target.value / 100)" />
          <span class="hint">数值越低，透过书页看到的背景越清晰。</span>
        </label>
        <label class="appearance-slider">图片模糊 {{ wallpaper.blur }}px
          <input type="range" min="0" max="20" step="1" :value="wallpaper.blur" :disabled="!wallpaper.enabled" @input="setBlur($event.target.value)" />
        </label>
      </template>
    </div>
    <Teleport to="body">
    <div v-if="marketOpen" class="modal-backdrop" @click.self="closeMarket" @keydown.esc.stop.prevent="closeMarket" @keydown="trapMarketFocus">
    <section ref="marketDialog" class="modal market-modal appearance-section" role="dialog" aria-modal="true" aria-labelledby="market-title" :aria-busy="marketBusy">
      <header class="market-toolbar"><h2 id="market-title">壁纸市场</h2><button class="btn sm" :disabled="busy" @click="closeMarket">关闭</button></header>
      <p class="hint">仅显示 SFW 壁纸。图片下载后由本机后端校验并保存。</p>
      <div class="market-toolbar"><input v-model="query" aria-label="搜索壁纸关键词" placeholder="搜索壁纸关键词" @keyup.enter="searchMarket(1)" /><select aria-label="壁纸分类" v-model="category" @change="searchMarket(1)"><option value="all">全部</option><option value="general">风景</option><option value="anime">动漫</option><option value="people">人物</option></select><button class="btn" :disabled="marketBusy" @click="searchMarket(1)">搜索</button></div>
      <p v-if="marketError" role="alert" class="appearance-error">{{ marketError }} <button class="btn sm" :disabled="marketBusy" @click="searchMarket(marketPage)">重新加载</button></p><p v-if="marketBusy" class="hint">正在加载壁纸…</p><p v-else-if="!results.length && !marketError" class="hint">没有找到壁纸，请换个关键词或分类。</p>
      <div class="market-grid"><article v-for="item in results" :key="item.id" class="market-item"><div v-if="failedThumbnails[item.id]" class="thumbnail-error"><span>图片加载失败</span><button class="btn sm" @click="retryThumbnail(item.id)">重试</button></div><button v-else type="button" class="market-image" :disabled="busy" :aria-label="`应用壁纸 ${item.id}`" :aria-busy="applyingId === item.id" @click="applyOnline(item)"><img :src="`/__wallhaven/thumbnail/${encodeURIComponent(item.id)}?url=${encodeURIComponent(item.thumbURL)}&retry=${thumbnailAttempts[item.id] || 0}`" :alt="`Wallhaven ${item.id}`" loading="lazy" @error="failedThumbnails[item.id] = true" /><span v-if="applyingId === item.id" class="market-progress" role="status"><span class="market-spinner" />正在应用…</span></button><a :href="item.url" target="_blank" rel="noreferrer">Wallhaven · {{ item.width }}×{{ item.height }}</a></article></div>
      <div v-if="results.length" class="market-pages"><button class="btn sm" :disabled="marketPage <= 1 || marketBusy" @click="searchMarket(marketPage - 1)">上一页</button><span>第 {{ marketPage }} / {{ marketLastPage }} 页</span><button class="btn sm" :disabled="marketPage >= marketLastPage || marketBusy" @click="searchMarket(marketPage + 1)">下一页</button></div>
    </section>
    </div>
    </Teleport>
  </SettingsLeaves>
</template>

<style scoped>
.appearance-view { display: grid; grid-template-columns: minmax(0, 1fr); gap: 12px; padding-block: 8px; }
.appearance-view h3 { font-size: 15px; margin: 0; }
.appearance-actions:first-child { border-bottom: 1px solid var(--line); padding-bottom: 8px; }
.theme-toggle { color: var(--page-accent); padding-inline: 4px; }
.appearance-section { padding: 24px; display: grid; align-content: start; gap: 16px; min-width: 0; }
h2 { margin: 0; font-size: 16px; }
.hint { margin: 0; color: var(--muted); font-size: 13px; line-height: 1.6; }
.appearance-field, .appearance-slider { display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: center; gap: 8px 16px; font-size: 13px; padding-block: 8px; border-bottom: 1px solid var(--line); }
.appearance-slider .hint { grid-column: 1 / -1; }
.appearance-field select { min-width: 0; width: min(100%, 280px); justify-self: end; }
.appearance-actions, .appearance-check { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.appearance-slider input { width: 100%; min-width: 0; accent-color: var(--pine); }
.appearance-error { color: var(--danger); }
.market-toolbar, .market-pages { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.market-toolbar input { flex: 1 1 220px; }
.modal-backdrop { position: fixed; inset: 0; z-index: 2000; display: grid; place-items: center; background: color-mix(in srgb, var(--text) 35%, transparent); padding: 24px; }
.market-modal { width: min(880px, 100%); max-height: calc(100vh - 48px); overflow: auto; box-sizing: border-box; background: var(--surface); color: var(--text); border: 1px solid var(--border); border-radius: 10px; }
.market-modal header { justify-content: space-between; }
.thumbnail-error { aspect-ratio: 16/10; display: grid; place-content: center; gap: 8px; background: var(--surface-2); color: var(--muted); font-size: 12px; }
.market-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(180px, 1fr)); gap: 12px; }
.market-item { display: grid; gap: 6px; min-width: 0; }
.market-image { position: relative; display: block; padding: 0; border: 0; border-radius: 8px; overflow: hidden; cursor: pointer; background: var(--surface-2); }
.market-image img { display: block; }
.market-image:focus-visible { outline: 2px solid var(--text); outline-offset: 2px; }
.market-image:disabled { cursor: wait; }
.market-progress { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; gap: 8px; background: color-mix(in srgb, var(--surface) 85%, transparent); color: var(--text); font-size: 12px; }
.market-spinner { width: 18px; height: 18px; border: 2px solid var(--muted); border-top-color: transparent; border-radius: 50%; animation: market-spin 0.8s linear infinite; }
@keyframes market-spin { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) { .market-spinner { animation: none; } }
.market-item img { width: 100%; aspect-ratio: 16/10; object-fit: cover; border-radius: 8px; background: var(--surface-2); }
.market-item a { color: var(--muted); font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
@media (max-width: 800px) { .appearance-section { padding: 16px; } }
</style>
