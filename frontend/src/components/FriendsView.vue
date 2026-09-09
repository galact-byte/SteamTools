<script setup>
import { computed, ref, watch } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { isPrivateError } from '../utils/errorMapper.js'
import { openSteamProfile } from '../utils/compareFormat.js'
import EmptyState from './EmptyState.vue'
import ExportPicker from './ExportPicker.vue'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})
const emit = defineEmits(['toast'])
const exportOpen = ref(false)
const search = ref('')
const PAGE_SIZE = 200
const visibleLimit = ref(PAGE_SIZE)
const exportFields = [
  { key: 'personaName', label: '昵称' },
  { key: 'steamId', label: 'SteamID64' },
]
const isPrivate = computed(() =>
  isPrivateError(props.error) || isPrivateError(props.result?.warning)
)
const friends = computed(() => props.result?.friends || [])
const noFriends = computed(() => !friends.value.length)
const filteredFriends = computed(() => {
  const q = search.value.trim().toLowerCase()
  return friends.value.filter(r =>
    !q ||
    String(r.personaName || '').toLowerCase().includes(q) ||
    String(r.steamId || '').includes(q)
  )
})
const visibleFriends = computed(() => filteredFriends.value.slice(0, visibleLimit.value))
const hasMore = computed(() => filteredFriends.value.length > visibleLimit.value)

function loadMore() {
  visibleLimit.value += PAGE_SIZE
}
const { sentinel } = useInfiniteScroll(loadMore, { hasMore })

watch(search, () => {
  visibleLimit.value = PAGE_SIZE
})
watch(() => props.result, () => {
  visibleLimit.value = PAGE_SIZE
})
</script>

<template>
  <div class="panel">
    <div v-if="loading && !result" class="loading-wrap">
      <div v-for="i in 6" :key="i" class="skeleton-row skeleton" />
    </div>
    <EmptyState v-else-if="error && !result" title="查询失败" :description="error" :private="isPrivateError(error)" />
    <EmptyState v-else-if="!result" title="尚未查询" description="点击「查询」获取好友列表" />
    <EmptyState
      v-else-if="isPrivate && noFriends"
      title="账号资料私有，无法获取数据"
      description="好友列表未公开（HTTP 401）。请在 Steam 隐私设置中将好友列表设为公开。"
      private
    />
    <template v-else>
      <div v-if="result.warning && !isPrivate" class="info-banner">{{ result.warning }}</div>
      <div class="panel-head">
        <span>共 {{ result.count ?? 0 }} 位好友</span>
        <div class="head-actions">
          <input
            v-if="!noFriends"
            v-model="search"
            type="search"
            class="search"
            placeholder="搜索昵称 / SteamID"
          />
          <button type="button" class="btn" :disabled="noFriends" @click="exportOpen = true">导出 Excel</button>
        </div>
      </div>
      <EmptyState v-if="noFriends" title="无好友数据" description="该账号可能没有好友，或列表未公开" />
      <div v-else-if="!filteredFriends.length" class="empty-state"><p>无匹配好友</p></div>
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th style="width:48px"></th>
              <th style="width:180px">SteamID64</th>
              <th>昵称</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="f in visibleFriends" :key="f.steamId">
              <td>
                <img v-if="f.avatarFull" class="avatar" :src="f.avatarFull" alt="" loading="lazy" />
              </td>
              <td><code>{{ f.steamId }}</code></td>
              <td>
                <a href="#" class="gname" @click.prevent="openSteamProfile(f.steamId)">{{ f.personaName || f.steamId }}</a>
              </td>
            </tr>
          </tbody>
        </table>
        <div v-if="hasMore" ref="sentinel" class="load-more">还有 {{ filteredFriends.length - visibleLimit }} 人</div>
      </div>
    </template>
    <ExportPicker
      :open="exportOpen"
      file-name="friends"
      :fields="exportFields"
      :rows="friends"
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

.panel-head {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 13px;
  font-weight: 600;
  color: var(--muted);
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.head-actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.search { width: 180px; padding: 6px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 12px; font-weight: 400; }
.btn { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); font-size: 12px; font-weight: 400; }
.btn:disabled { opacity: 0.5; }
.empty-state { padding: 40px 20px; text-align: center; color: var(--muted); }
.load-more { display: flex; justify-content: center; padding: 12px 16px 16px; font-size: 12px; color: var(--muted); }

.table-wrap { flex: 1; min-height: 0; min-width: 0; overflow: auto; }
.avatar { width: 32px; height: 32px; border-radius: 50%; }
.gname { color: var(--accent); text-decoration: none; cursor: pointer; }
.gname:hover { text-decoration: underline; }
.loading-wrap { padding: 16px; display: flex; flex-direction: column; gap: 10px; }
.skeleton-row { height: 40px; }
code { font-family: var(--mono); font-size: 12px; }
.info-banner { margin: 12px 16px 0; font-size: 12px; }
.data-table tbody tr:nth-child(even) { background: var(--surface-2); }
</style>
