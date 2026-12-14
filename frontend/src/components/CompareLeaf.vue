<script setup>
import { computed, ref, watch } from 'vue'
import { formatAccountCaption, shortAccountLabel } from '../utils/accountCaption.js'
import { formatOwnedPlaytime, hasGameOf, ownerCountOf } from '../utils/compareFormat.js'

const props = defineProps({
  kind: { type: String, required: true },
  result: { type: Object, required: true },
  accounts: { type: Array, default: () => [] },
})
const ids = computed(() => props.result.validIds || [])
const scope = ref('all')
const limit = ref(50)
const rows = computed(() => {
  if (props.kind === 'playtime') return props.result.topGames || []
  const all = props.result.union || []
  if (scope.value === 'all') return all
  return all.filter(row => scope.value === 'same' ? ownerCountOf(row) >= 2 : ownerCountOf(row) === 1)
})
watch(scope, () => { limit.value = 50 })
function value(row, id) {
  if (props.kind === 'playtime') return formatOwnedPlaytime(row, id)
  return hasGameOf(row, id) ? '✓' : '—'
}
</script>

<template>
  <p v-if="result.skipped">{{ result.skipReason }}</p>
  <p v-else-if="ids.length < 2">有效账号不足，请检查各账号的查询结果。</p>
  <section v-else-if="kind === 'achievement'">
    <h3>{{ result.gameName || result.appId }}</h3>
    <div v-for="a in (result.accounts || []).filter(a => a.status === 'ok')" :key="a.steamId" class="line">
      <strong :title="formatAccountCaption(a.steamId, accounts, a.label)">{{ shortAccountLabel(a.steamId, accounts, a.label) }}</strong>
      <span>{{ a.unlockedCount }} / {{ a.totalCount }}</span>
    </div>
    <h3>共同解锁 · {{ result.commonUnlocked?.length || 0 }}</h3>
    <div v-for="a in result.commonUnlocked" :key="a.apiName" class="line">{{ a.displayName || a.apiName }}</div>
  </section>
  <section v-else>
    <div v-if="kind === 'playtime'" class="line">合计时长排行 · 前 {{ rows.length }} 款</div>
    <label v-else class="line">范围
      <select v-model="scope">
        <option value="all">全部</option>
        <option value="same">共有{{ ids.length > 2 ? '（至少两个账号）' : '' }}</option>
        <option value="only">独有</option>
      </select>
    </label>
    <div class="matrix">
      <table :style="{ minWidth: `${9 + ids.length * 5}em` }">
        <thead><tr><th scope="col">{{ rows.length }} 项</th>
          <th v-for="id in ids" :key="id" scope="col" :title="formatAccountCaption(id, accounts)">{{ shortAccountLabel(id, accounts) }}</th>
        </tr></thead>
        <tbody><tr v-for="row in rows.slice(0, limit)" :key="row.appId || row.steamId">
          <th scope="row">{{ row.personaName || row.name || row.steamId || row.appId }}</th>
          <td v-for="id in ids" :key="id">{{ value(row, id) }}</td>
        </tr></tbody>
      </table>
    </div>
    <p v-if="!rows.length">当前范围没有项目。</p>
    <button v-if="limit < rows.length" type="button" class="btn sm" @click="limit += 50">再显示 {{ Math.min(50, rows.length - limit) }} 项</button>
  </section>
</template>

<style scoped>
.line { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.line span { flex-shrink: 0; }
select { min-width: 45%; max-width: 78%; }
.matrix { overflow-x: auto; }
table { table-layout: fixed; width: 100%; border-collapse: collapse; font-size: var(--fine); }
.line, th, td { padding: .8em .2em; border-bottom: 1px solid var(--line); }
th, td { text-align: center; overflow-wrap: anywhere; }
th:first-child { width: 45%; text-align: left; }
tbody th { font-weight: normal; }
thead, td { color: var(--pine); }
button { margin: 8px 0; }
</style>
