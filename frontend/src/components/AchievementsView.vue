<script setup>
import { ref, computed, watch } from 'vue'
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import AppIdInput from './AppIdInput.vue'
import AppIdLink from './AppIdLink.vue'
import ExportPicker from './ExportPicker.vue'
import { ownedGamesOf } from '../utils/profileBoard.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  initialAppId: { type: String, default: '' },
  steamId: { type: String, default: '' },
  ownedResult: { type: Object, default: null },
})

const emit = defineEmits(['query-app', 'toast'])
const tab = ref('all')
const search = ref('')
const exportOpen = ref(false)
const libQ = ref('')
const pickedId = ref('')
const fillId = ref('')
const exportFields = [
  { key: 'displayName', label: '成就名称', accessor: r => r.displayName || r.apiName },
  { key: 'description', label: '描述' },
  { key: 'achieved', label: '状态', accessor: r => r.achieved ? '已解锁' : '未解锁' },
  { key: 'unlockTime', label: '解锁时间' },
]

const games = computed(() => {
  const list = [...(ownedGamesOf(props.steamId, props.ownedResult) || [])]
  return list.sort((a, b) => {
    const pt = (Number(b.playtimeForever) || 0) - (Number(a.playtimeForever) || 0)
    if (pt) return pt
    return String(a.name || '').localeCompare(String(b.name || ''), 'zh-CN')
  })
})

const filteredGames = computed(() => {
  const q = libQ.value.trim().toLowerCase()
  let list = games.value
  if (q) {
    list = list.filter(g => {
      const name = String(g.name || '').toLowerCase()
      return name.includes(q) || String(g.appId).includes(q)
    })
  }
  return list.slice(0, 400)
})

watch(() => props.steamId, () => {
  pickedId.value = ''
  libQ.value = ''
})

const list = computed(() => props.result?.achievements || [])
const total = computed(() => props.result?.totalCount || list.value.length)
const unlocked = computed(() => props.result?.unlockedCount || 0)
const rate = computed(() => {
  if (!total.value) return '0%'
  return `${Math.round((unlocked.value / total.value) * 100)}%`
})
const latestUnlock = computed(() => {
  let latest = ''
  for (const a of list.value) {
    if (a.achieved && a.unlockTime && a.unlockTime > latest) latest = a.unlockTime
  }
  return latest || '—'
})

const shown = computed(() => {
  const q = search.value.trim().toLowerCase()
  return list.value.filter(a => {
    if (tab.value === 'locked' && a.achieved) return false
    if (tab.value === 'unlocked' && !a.achieved) return false
    if (!q) return true
    const name = String(a.displayName || a.apiName || '').toLowerCase()
    const desc = String(a.description || '').toLowerCase()
    return name.includes(q) || desc.includes(q)
  })
})

function onSubmit(ids) {
  const id = ids[0]
  const hit = games.value.find(g => Number(g.appId) === Number(id))
  pickedId.value = hit ? String(hit.appId) : ''
  emit('query-app', id)
}

function onPickGame() {
  if (!pickedId.value) return
  fillId.value = pickedId.value
  emit('query-app', Number(pickedId.value))
}

async function copySummary() {
  const name = props.result?.gameName || `AppID ${props.result?.appId}`
  const text = `${name}\n总成就 ${total.value} · 已解锁 ${unlocked.value} · 解锁率 ${rate.value} · 最近解锁 ${latestUnlock.value}`
  try {
    await ClipboardSetText(text)
    emit('toast', '已复制成就概要')
  } catch {
    emit('toast', '复制失败')
  }
}
</script>

<template>
  <ToolShell
    :loading="loading"
    :error="error"
    :has-result="!!result"
    empty-icon="🏆"
    empty-title="从游戏库选择或输入 AppID"
    empty-description="优先使用当前账号已缓存的拥有游戏。没有缓存时可手动输入 AppID；游戏未开放成就 API 时会失败。"
    hint="优先读取本账号「拥有游戏」本地缓存。合并 Schema 与玩家解锁状态；游戏不开放成就 API 会返回失败。"
  >
    <template #toolbar>
      <div class="lib-pick">
        <label>
          当前账号游戏库
          <input v-if="games.length > 80" v-model="libQ" type="search" placeholder="筛选游戏名 / 游戏编号" />
          <select v-model="pickedId" :disabled="!games.length || loading" @change="onPickGame">
            <option value="">{{ games.length ? `已缓存 ${games.length} 款，按时长排序` : '暂无本账号游戏库缓存' }}</option>
            <option v-for="g in filteredGames" :key="g.appId" :value="String(g.appId)">{{ g.name || ('AppID ' + g.appId) }} ({{ g.appId }})</option>
          </select>
        </label>
        <p v-if="!games.length" class="lib-hint">请先在「拥有游戏」查询以缓存游戏库，或在下方手动输入 AppID。</p>
        <p v-else-if="libQ && !filteredGames.length" class="lib-hint">没有匹配的缓存游戏。</p>
      </div>
      <AppIdInput
        :loading="loading"
        badge=""
        :initial-text="initialAppId"
        :external-text="fillId"
        button-text="查询成就"
        placeholder="也可手动输入 AppID，例如 730"
        @submit="onSubmit"
        @toast="(msg, ms) => emit('toast', msg, ms)"
      />
    </template>

    <template v-if="result">
      <div v-if="result.warning" class="info-banner inner">{{ result.warning }}</div>
      <div class="stats">
        <div class="stat">
          <div class="num"><AppIdLink v-if="result.appId" :id="result.appId" /></div>
          <div class="lab">{{ result.gameName || '游戏' }}</div>
        </div>
        <div class="stat">
          <div class="num">{{ total }}</div>
          <div class="lab">总成就</div>
        </div>
        <div class="stat">
          <div class="num ok">{{ unlocked }}</div>
          <div class="lab">已解锁</div>
        </div>
        <div class="stat">
          <div class="num">{{ rate }}</div>
          <div class="lab">解锁率</div>
        </div>
        <div class="stat">
          <div class="num time">{{ latestUnlock }}</div>
          <div class="lab">最近解锁</div>
        </div>
        <button type="button" class="btn sm" @click="copySummary">复制概要</button>
        <button type="button" class="btn sm" @click="exportOpen = true">导出 Excel</button>
      </div>
      <div class="tools">
        <div class="tabs">
          <button type="button" :class="{ active: tab === 'all' }" @click="tab = 'all'">全部成就</button>
          <button type="button" :class="{ active: tab === 'unlocked' }" @click="tab = 'unlocked'">已解锁</button>
          <button type="button" :class="{ active: tab === 'locked' }" @click="tab = 'locked'">未解锁成就</button>
        </div>
        <input v-model="search" type="search" class="search-input" placeholder="按名称 / 描述搜索" />
      </div>
      <div v-if="!shown.length" class="empty-inline">没有匹配的成就</div>
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th style="width:44px"></th>
              <th>成就名称</th>
              <th>描述</th>
              <th style="width:88px">状态</th>
              <th style="width:150px">解锁时间</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in shown" :key="a.apiName" :class="{ locked: !a.achieved }">
              <td>
                <img
                  v-if="a.icon || a.iconGray"
                  class="ach-icon"
                  :src="a.achieved ? a.icon : (a.iconGray || a.icon)"
                  alt=""
                  loading="lazy"
                />
              </td>
              <td>
                <strong>{{ a.displayName || a.apiName }}</strong>
                <div v-if="a.hidden && !a.achieved" class="hidden-tag">隐藏</div>
              </td>
              <td class="desc">{{ a.description || '-' }}</td>
              <td>
                <span class="st" :class="a.achieved ? 'ok' : 'off'">{{ a.achieved ? '已解锁' : '未解锁' }}</span>
              </td>
              <td>{{ a.unlockTime || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
    <ExportPicker
      :open="exportOpen"
      file-name="achievements"
      :fields="exportFields"
      :rows="shown"
      @close="exportOpen = false"
      @toast="emit('toast', $event)"
    />
  </ToolShell>
</template>

<style scoped>
.lib-pick {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-bottom: 10px;
}
.lib-pick label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}
.lib-pick select,
.lib-pick input[type='search'] {
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 13px;
  background: var(--surface);
  color: var(--text);
}
.lib-pick select:disabled { opacity: 0.55; background: var(--surface-2); }
.lib-hint { margin: 0; font-size: 12px; color: var(--muted); }
.inner { margin: 12px 16px 0; }
.stats {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 16px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--border);
}
.stat .num { font-size: 20px; font-weight: 700; }
.stat .num.ok { color: var(--success); }
.stat .num.time { font-size: 14px; font-family: var(--mono); }
.stat .lab { font-size: 12px; color: var(--muted); margin-top: 2px; }
.btn.sm {
  margin-left: auto;
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid var(--border);
  font-size: 12px;
}
.tools {
  display: flex;
  gap: 12px;
  align-items: center;
  padding: 10px 16px;
  border-bottom: 1px solid var(--border);
  flex-wrap: wrap;
}
.tabs { display: flex; gap: 6px; }
.tabs button {
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid var(--border);
  font-size: 12px;
}
.tabs button.active {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
}
.tools input {
  margin-left: auto;
  min-width: 180px;
  padding: 7px 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 13px;
}
.table-wrap { flex: 1; min-height: 0; min-width: 0; overflow: auto; }
tr.locked { opacity: 0.55; }
.ach-icon { width: 32px; height: 32px; border-radius: 4px; }
.desc { font-size: 12px; color: var(--muted); max-width: 280px; }
.hidden-tag { font-size: 10px; color: var(--warn); margin-top: 2px; }
.st { font-size: 12px; font-weight: 600; }
.st.ok { color: var(--success); }
.st.off { color: var(--muted); }
.empty-inline { padding: 32px; text-align: center; color: var(--muted); font-size: 13px; }
</style>
