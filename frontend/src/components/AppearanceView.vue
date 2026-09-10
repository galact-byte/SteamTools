<script setup>
import { ref } from 'vue'
import Icon from './Icon.vue'
import { wallpaper, pickWallpaperImage, clearWallpaper, setMask, setBlur, setPanel, setFillMode, setEnabled } from '../composables/useWallpaper.js'

defineProps({ theme: { type: String, default: 'light' } })
const emit = defineEmits(['toast', 'theme-change'])
const error = ref('')
const busy = ref(false)
const query = ref('')
const category = ref('all')
const results = ref([])
const marketBusy = ref(false)
const marketError = ref('')
const marketPage = ref(1)
const marketLastPage = ref(1)
async function searchMarket(page = 1) {
  marketBusy.value = true; marketError.value = ''
  try {
    const api = window.go?.main?.App
    if (!api?.SearchWallhaven) throw new Error('桌面接口尚未就绪')
    const r = await api.SearchWallhaven({ query: query.value.trim(), category: category.value, page })
    results.value = r.items || []; marketPage.value = r.page || page; marketLastPage.value = r.lastPage || page
  } catch (e) { marketError.value = e?.message || String(e) } finally { marketBusy.value = false }
}
async function applyOnline(item) {
  if (busy.value) return
  busy.value = true; marketError.value = ''
  try {
    const api = window.go?.main?.App
    const saved = await api.ApplyWallhavenWallpaper(item.imageURL)
    Object.assign(wallpaper, saved); emit('toast', '壁纸已应用')
  } catch (e) { marketError.value = e?.message || String(e) } finally { busy.value = false }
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
  <div class="appearance-view">
    <section class="panel appearance-section">
      <h2>主题外观</h2>
      <p class="hint">选择浅色或深色，背景遮罩与面板颜色会跟随主题。</p>
      <label class="appearance-field">主题模式
        <select :value="theme" @change="emit('theme-change', $event.target.value)">
          <option value="light">浅色</option><option value="dark">深色</option>
        </select>
      </label>
    </section>
    <section class="panel appearance-section">
      <h2>工作区背景</h2>
      <p class="hint">在整个工作区背后显示图片，侧栏与内容面板透出背景。支持 PNG、JPEG、静态 WebP，最大 16 MB。</p>
      <div class="appearance-actions">
        <button type="button" class="btn" :disabled="busy" @click="changeImage()"><Icon name="image" :size="16" />{{ wallpaper.file ? '更换图片' : '选择图片' }}</button>
        <button type="button" class="btn" :disabled="busy || !wallpaper.file" @click="changeImage(true)">移除图片</button>
      </div>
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
          <span class="hint">控制侧栏与内容面板，越低透出的背景越多。</span>
        </label>
        <label class="appearance-slider">图片模糊 {{ wallpaper.blur }}px
          <input type="range" min="0" max="20" step="1" :value="wallpaper.blur" :disabled="!wallpaper.enabled" @input="setBlur($event.target.value)" />
        </label>
      </template>
    </section>
    <section class="panel appearance-section">
      <h2>Wallhaven 壁纸市场</h2>
      <p class="hint">仅显示 SFW 壁纸。图片下载后由本机后端校验并保存。</p>
      <div class="market-toolbar"><input v-model="query" placeholder="搜索壁纸关键词" @keyup.enter="searchMarket(1)" /><select v-model="category" @change="searchMarket(1)"><option value="all">全部</option><option value="general">风景</option><option value="anime">动漫</option><option value="people">人物</option></select><button class="btn" :disabled="marketBusy" @click="searchMarket(1)">搜索</button></div>
      <p v-if="marketError" role="alert" class="appearance-error">{{ marketError }}</p><p v-if="marketBusy" class="hint">正在加载壁纸…</p><p v-else-if="!results.length" class="hint">提交关键词或点击搜索浏览热门壁纸。</p>
      <div class="market-grid"><article v-for="item in results" :key="item.id" class="market-item"><img :src="`/__wallhaven/thumbnail/${encodeURIComponent(item.id)}?url=${encodeURIComponent(item.thumbURL)}`" :alt="`Wallhaven ${item.id}`" loading="lazy" /><button class="btn sm" :disabled="busy" @click="applyOnline(item)">应用</button><a :href="item.url" target="_blank" rel="noreferrer">Wallhaven · {{ item.width }}×{{ item.height }}</a></article></div>
      <div v-if="results.length" class="market-pages"><button class="btn sm" :disabled="marketPage <= 1 || marketBusy" @click="searchMarket(marketPage - 1)">上一页</button><span>第 {{ marketPage }} / {{ marketLastPage }} 页</span><button class="btn sm" :disabled="marketPage >= marketLastPage || marketBusy" @click="searchMarket(marketPage + 1)">下一页</button></div>
    </section>
  </div>
</template>

<style scoped>
.appearance-view { display: grid; gap: 16px; max-width: 1040px; margin-inline: auto; }
.appearance-section { padding: 24px; display: grid; gap: 16px; min-width: 0; }
h2 { margin: 0; font-size: 16px; }
.hint { margin: 0; color: var(--muted); font-size: 13px; line-height: 1.6; }
.appearance-field, .appearance-slider { display: grid; gap: 8px; font-size: 13px; }
.appearance-field select { width: min(100%, 280px); }
.appearance-actions, .appearance-check { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.appearance-slider input { width: 100%; }
.appearance-error { color: var(--danger); }
.market-toolbar, .market-pages { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.market-toolbar input { flex: 1 1 220px; }
.market-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(180px, 1fr)); gap: 12px; }
.market-item { display: grid; gap: 6px; min-width: 0; }
.market-item img { width: 100%; aspect-ratio: 16/10; object-fit: cover; border-radius: 8px; background: var(--surface-2); }
.market-item a { color: var(--muted); font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
@media (max-width: 800px) { .appearance-section { padding: 16px; } }
</style>
