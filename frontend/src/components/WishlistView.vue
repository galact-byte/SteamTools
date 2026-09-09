<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import {
  ExportWishlistFromResultJSON,
  ExportWishlistFromResultCSV,
} from '../../wailsjs/go/main/App'
import { isPrivateError } from '../utils/errorMapper.js'
import { logExport } from '../utils/errorLog.js'
import {
  readFetchPricesPref,
  writeFetchPricesPref,
  mergePriceFields,
  gamesForPriceExport,
  displayAppName,
  realAppName,
} from '../utils/storePrices.js'
import {
  wishlistStoreJob,
  failedWishlistStoreIds,
  peekWishlistCache,
  runWishlistStoreEnrich,
  ensureWishlistEnrichHooks,
} from '../utils/wishlistEnrich.js'
import { storeCC } from '../utils/regions.js'
import SteamIdTagList from './SteamIdTagList.vue'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import PriceText from './PriceText.vue'
import ProgressBar from './ProgressBar.vue'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  accounts: { type: Array, default: () => [] },
  accountId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
})

const emit = defineEmits(['toast'])
const exportOpen = ref(false)
const fetchPrices = ref(readFetchPricesPref('wishlist'))
const search = ref('')
const sortKey = ref('')
const sortDir = ref('desc')
const visibleLimit = ref(200)
const PAGE_SIZE = 200

const exportFields = [
  { key: 'name', label: '游戏名', accessor: r => realAppName(r.name) },
  { key: 'appId', label: 'AppID' },
  { key: 'priority', label: '优先级' },
  { key: 'dateAdded', label: '添加日期', accessor: r => formatDate(r.dateAdded) },
  { key: 'price', label: '价格', accessor: r => r.priceFailed ? '' : (r.price || '') },
]

const accountCC = computed(() => storeCC(props.region || 'CN'))
const rawItems = computed(() => props.result?.items || [])
const items = computed(() => {
  void wishlistStoreJob.map
  void wishlistStoreJob.busy
  void wishlistStoreJob.cc
  const sameCC = wishlistStoreJob.cc === accountCC.value
  return rawItems.value.map(it => {
    const overlay = sameCC ? wishlistStoreJob.map[it.appId] : null
    if (overlay) return mergePriceFields(it, overlay)
    if (fetchPrices.value && wishlistStoreJob.busy && sameCC) {
      return { ...it, price: '', priceCents: 0, currency: '', priceFailed: false, isFree: it.isFree }
    }
    return it
  })
})
const filteredItems = computed(() => {
  const q = search.value.trim().toLowerCase()
  let list = items.value
  if (q) {
    list = list.filter(it => {
      const name = String(displayAppName(it) || it.name || '').toLowerCase()
      return name.includes(q) || String(it.appId).includes(q)
    })
  }
  const key = sortKey.value
  if (!key) return list
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...list].sort((a, b) => {
    const va = sortValue(a, key)
    const vb = sortValue(b, key)
    if (va == null && vb == null) return 0
    if (va == null) return 1
    if (vb == null) return -1
    if (typeof va === 'number' && typeof vb === 'number') return (va - vb) * dir
    return String(va).localeCompare(String(vb), 'zh-CN') * dir
  })
})
const visibleItems = computed(() => filteredItems.value.slice(0, visibleLimit.value))
const hasMore = computed(() => filteredItems.value.length > visibleLimit.value)
const exportRows = computed(() => gamesForPriceExport(filteredItems.value, fetchPrices.value))
const currentAccount = computed(() => props.accounts.find(a => a.isActive) || props.accounts[0] || null)
const currentTokens = computed(() => {
  const a = currentAccount.value
  if (!a?.steamId) return []
  return [{ steamId: a.steamId, valid: true, error: '', label: a.label || a.steamId }]
})

function formatDate(ts) {
  if (!ts) return '—'
  const d = new Date(ts * 1000)
  return d.toLocaleDateString('zh-CN')
}

function sortValue(it, key) {
  if (key === 'discountPercent') return Number(it.discountPercent) || 0
  if (key === 'dateAdded') return Number(it.dateAdded) || 0
  if (key === 'priority') return Number(it.priority) || 0
  if (key === 'name') return displayAppName(it) || it.name || ''
  return it[key]
}

function toggleSort(key) {
  if (sortKey.value === key) sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  else {
    sortKey.value = key
    sortDir.value = ['discountPercent', 'dateAdded', 'priority'].includes(key) ? 'desc' : 'asc'
  }
}

function sortMark(key) {
  if (sortKey.value !== key) return ''
  return sortDir.value === 'asc' ? ' ↑' : ' ↓'
}

function loadMore() {
  visibleLimit.value += PAGE_SIZE
}
const { sentinel } = useInfiniteScroll(loadMore, { hasMore })

watch([search, sortKey, sortDir], () => {
  visibleLimit.value = PAGE_SIZE
})

watch(() => props.result, () => {
  search.value = ''
  sortKey.value = ''
  sortDir.value = 'desc'
  visibleLimit.value = PAGE_SIZE
})

async function startEnrich(opts = {}) {
  if (!fetchPrices.value) return
  const all = rawItems.value.map(it => it.appId)
  if (!all.length) return
  const cc = accountCC.value
  await peekWishlistCache(all, cc)
  const ids = opts.failedOnly ? failedWishlistStoreIds(all) : all.filter(id => {
    const it = wishlistStoreJob.cc === cc ? wishlistStoreJob.map[id] : null
    return !it || it.priceFailed || it.pending || it.unsupported
  })
  if (!ids.length) return
  await runWishlistStoreEnrich(ids, cc)
}

watch(fetchPrices, (on) => {
  writeFetchPricesPref(on, 'wishlist')
  if (on) startEnrich()
})

watch(() => [props.result, props.accountId, accountCC.value], () => {
  if (props.result?.items?.length && fetchPrices.value) startEnrich({ silent: true })
}, { immediate: true })

onMounted(() => {
  ensureWishlistEnrichHooks()
})

function exportPayload() {
  return {
    ...props.result,
    items: exportRows.value,
    count: exportRows.value.length,
  }
}

async function exportJSON() {
  if (!exportRows.value.length) return
  try {
    const path = await ExportWishlistFromResultJSON(exportPayload())
    if (path) {
      logExport('wishlist', 'JSON', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('wishlist', 'JSON', false, e)
    emit('toast', e?.message || String(e))
  }
}

async function exportCSV() {
  if (!exportRows.value.length) return
  try {
    const path = await ExportWishlistFromResultCSV(exportPayload())
    if (path) {
      logExport('wishlist', 'CSV', true)
      emit('toast', `已保存：${path}`)
    }
  } catch (e) {
    logExport('wishlist', 'CSV', false, e)
    emit('toast', e?.message || String(e))
  }
}
</script>

<template>
  <div class="panel">
    <div class="warn-banner sticky-warn">
      ⚠️ 愿望单接口为 Steam 未公开逆向接口，Steam 版本更新随时可能失效。
    </div>
    <div v-if="currentTokens.length" class="current-acc">
      <span class="current-label">当前查询账号</span>
      <SteamIdTagList :tokens="currentTokens" readonly />
      <p class="hint">愿望单须公开。切换顶栏账号后点击「查询」。商店价格按当前账号区服（{{ accountCC }}）单独请求，缓存 12 小时。</p>
    </div>

    <div v-if="loading && !result" class="loading-wrap">
      <div v-for="i in 6" :key="i" class="skeleton-row skeleton" />
    </div>

    <div v-else-if="error" class="empty-state">
      <strong>{{ isPrivateError(error) ? '账号资料私有，无法获取数据' : '查询失败' }}</strong>
      <p>{{ error }}</p>
    </div>

    <div v-else-if="!result" class="empty-state">
      <strong>尚未查询</strong>
      <p>选择账号后点击「查询」</p>
    </div>

    <template v-else>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <div v-if="fetchPrices && wishlistStoreJob.progress" class="price-progress">
        <ProgressBar
          :current="wishlistStoreJob.progress.current || 0"
          :total="wishlistStoreJob.progress.total || 0"
          :message="wishlistStoreJob.progress.message || '正在补全愿望单价格…'"
        />
      </div>
      <div class="panel-head">
        <span>
          共 {{ result.count }} 款愿望单游戏
          <template v-if="items.length && filteredItems.length !== items.length">，筛选后 {{ filteredItems.length }} 款</template>
        </span>
        <label class="check">
          <input v-model="fetchPrices" type="checkbox" />
          补全商店价格
        </label>
        <div class="export-actions">
          <button class="btn" :disabled="!filteredItems.length" @click="exportJSON">导出 JSON</button>
          <button class="btn" :disabled="!filteredItems.length" @click="exportCSV">导出 CSV</button>
          <button class="btn" :disabled="!filteredItems.length" @click="exportOpen = true">导出 Excel</button>
        </div>
      </div>
      <div v-if="items.length === 0" class="empty-state">
        <strong>无愿望单数据</strong>
        <p>{{ result.warning || '该账号愿望单可能未公开' }}</p>
      </div>
      <template v-else>
        <div class="toolbar">
          <input v-model="search" type="search" class="search-input" placeholder="搜索游戏名 / 游戏编号" />
        </div>
        <div v-if="!filteredItems.length" class="empty-state">
          <strong>无匹配游戏</strong>
          <p>尝试调整搜索条件</p>
        </div>
        <div v-else class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th class="sortable" @click="toggleSort('name')">名称{{ sortMark('name') }}</th>
                <th style="width:80px" class="sortable" @click="toggleSort('priority')">优先级{{ sortMark('priority') }}</th>
                <th style="width:160px">价格</th>
                <th style="width:88px" class="sortable" @click="toggleSort('discountPercent')">折扣{{ sortMark('discountPercent') }}</th>
                <th style="width:120px" class="sortable" @click="toggleSort('dateAdded')">添加日期{{ sortMark('dateAdded') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in visibleItems" :key="item.appId">
                <td class="name-cell" :title="displayAppName(item)">
                  <AppIdLink plain :id="item.appId" @copied="emit('toast', `已复制游戏编号 ${$event}`)">
                    {{ displayAppName(item) }}
                  </AppIdLink>
                </td>
                <td>{{ item.priority }}</td>
                <td>
                  <span v-if="fetchPrices && wishlistStoreJob.busy && wishlistStoreJob.cc === accountCC && !wishlistStoreJob.map[item.appId]" class="muted">补全中</span>
                  <PriceText
                    :price="item.price"
                    :price-cents="item.priceCents"
                    :currency="item.currency"
                    :is-free="item.isFree"
                    :failed="!!item.priceFailed"
                    :unqueried="!fetchPrices"
                  />
                </td>
                <td>{{ item.discountPercent ? `-${item.discountPercent}%` : '—' }}</td>
                <td>{{ formatDate(item.dateAdded) }}</td>
              </tr>
            </tbody>
          </table>
          <div v-if="hasMore" ref="sentinel" class="load-more">还有 {{ filteredItems.length - visibleLimit }} 款</div>
        </div>
      </template>
    </template>
    <ExportPicker
      :open="exportOpen"
      file-name="wishlist"
      :fields="exportFields"
      :rows="exportRows"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </div>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: hidden;
}

.sticky-warn {
  margin: 0;
  border-radius: 0;
  border-left: none;
  border-right: none;
  border-top: none;
}

.current-acc {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding: 10px 16px;
  border-bottom: 1px solid var(--border);
}

.current-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}

.hint {
  width: 100%;
  margin: 0;
  font-size: 12px;
  color: var(--muted);
  line-height: 1.5;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 13px;
  font-weight: 600;
  color: var(--muted);
  flex-wrap: wrap;
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 16px;
  border-bottom: 1px solid var(--border);
}

.search-input {
  min-width: 180px;
  flex: 1;
  max-width: 280px;
  padding: 6px 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 12px;
}

.sortable { cursor: pointer; user-select: none; }
.sortable:hover { color: var(--accent); }

.load-more {
  display: flex;
  justify-content: center;
  padding: 12px 16px 16px;
  font-size: 12px;
  color: var(--muted);
}

.check {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 400;
  cursor: pointer;
}

.export-actions {
  display: flex;
  gap: 8px;
  margin-left: auto;
}

.btn {
  padding: 6px 12px;
  border-radius: 8px;
  background: var(--surface);
  border: 1px solid var(--border);
  font-size: 12px;
  font-weight: 400;
}

.price-progress {
  padding: 10px 16px 0;
  display: flex;
  align-items: center;
  gap: 10px;
}

.price-progress :deep(.progress-wrap) {
  margin-bottom: 8px;
  flex: 1;
}

.warn-banner.enrich-banner {
  margin: 8px 16px 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.warn-banner.enrich-banner.network { background: var(--danger-soft); border-color: var(--danger-border); color: var(--danger); }
.warn-banner.enrich-banner.ratelimit { background: var(--warn-soft); }
.warn-banner.enrich-banner.empty { background: var(--accent-soft); border-color: var(--border); color: var(--accent); }

.table-wrap {
  flex: 1;
  min-height: 0;
  min-width: 0;
  overflow: auto;
}

.name-cell {
  max-width: 360px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.loading-wrap {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.skeleton-row {
  height: 40px;
}

code {
  font-family: var(--mono);
  font-size: 12px;
}
.copy-id { cursor: copy; }
</style>
