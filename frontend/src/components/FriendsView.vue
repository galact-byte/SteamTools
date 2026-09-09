<script setup>
import { computed, ref } from 'vue'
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
const exportFields = [
  { key: 'personaName', label: '昵称' },
  { key: 'steamId', label: 'SteamID64' },
]
const isPrivate = computed(() =>
  isPrivateError(props.error) || isPrivateError(props.result?.warning)
)
const noFriends = computed(() => !props.result?.friends?.length)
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
        <button type="button" class="btn" :disabled="noFriends" @click="exportOpen = true">导出 Excel</button>
      </div>
      <EmptyState v-if="noFriends" title="无好友数据" description="该账号可能没有好友，或列表未公开" />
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
            <tr v-for="f in result.friends" :key="f.steamId">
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
      </div>
    </template>
    <ExportPicker
      :open="exportOpen"
      file-name="friends"
      :fields="exportFields"
      :rows="result?.friends || []"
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
}
.btn { padding: 6px 12px; border-radius: 8px; border: 1px solid var(--border); font-size: 12px; font-weight: 400; }
.btn:disabled { opacity: 0.5; }

.table-wrap { flex: 1; min-height: 0; min-width: 0; overflow: auto; }
.avatar { width: 32px; height: 32px; border-radius: 50%; }
.gname { color: var(--accent); text-decoration: none; cursor: pointer; }
.gname:hover { text-decoration: underline; }
.loading-wrap { padding: 16px; display: flex; flex-direction: column; gap: 10px; }
.skeleton-row { height: 40px; }
code { font-family: var(--mono); font-size: 12px; }
.cache-banner, .info-banner { margin: 12px 16px 0; font-size: 12px; }
.cache-banner { color: var(--warn); }
.data-table tbody tr:nth-child(even) { background: var(--surface-2); }
</style>
