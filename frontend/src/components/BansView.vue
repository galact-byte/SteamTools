<script setup>
import { computed } from 'vue'
import EmptyState from './EmptyState.vue'
import AppIdLink from './AppIdLink.vue'
import Icon from './Icon.vue'
import { realAppName, unnamedAppLabel } from '../utils/storePrices.js'

const props = defineProps({
  result: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  steamName: { type: String, default: '' },
})
const BAN_FAIL_HINT = 'VAC信息查询失败，请检查网络或稍后重试'
const ban = computed(() => props.result?.ban)
const personaName = computed(() => ban.value?.personaName || props.steamName || '未知昵称')
const gameBans = computed(() => ban.value?.gameBans || [])
const hasVac = computed(() => !!ban.value?.vacBanned || ban.value?.numberOfVacBans > 0)
const hasGameBan = computed(() => ban.value?.numberOfGameBans > 0 || gameBans.value.length > 0)
const hasCommunity = computed(() => !!ban.value?.communityBanned)
const hasRisk = computed(() => hasVac.value || hasGameBan.value || hasCommunity.value)
const errorText = computed(() => {
  if (/HTTP\s*[1-5]\d{2}|请求失败|网络|timeout|VAC信息查询失败/i.test(props.error)) return BAN_FAIL_HINT
  return props.error
})
const daysText = computed(() => {
  if (!hasRisk.value) return '无记录'
  const n = ban.value?.daysSinceLastBan
  return n == null || n < 0 ? '—' : `${n} 天前`
})
</script>

<template>
  <div class="ban-record">
    <div v-if="loading && !result" class="skeleton" />
    <EmptyState v-else-if="errorText && !result" title="查询失败" :description="errorText" />
    <EmptyState v-else-if="!ban?.steamId && !result?.warning" title="尚未查询" description="选择账号后点击「查询」检查 VAC / 游戏封禁记录" />
    <template v-else>
      <div v-if="result.warning" class="info-banner">{{ result.warning }}</div>
      <template v-if="ban?.steamId">
        <strong class="stamp" :class="{ alert: hasVac }">
          <Icon name="shield" :size="32" />
          {{ hasVac ? '有 VAC 封禁' : '无 VAC 封禁' }}
          <span v-if="ban.numberOfVacBans">{{ ban.numberOfVacBans }} 次</span>
        </strong>
        <dl>
          <div><dt>社区封禁</dt><dd :class="{ alert: hasCommunity }">{{ hasCommunity ? '有' : '无' }}</dd></div>
          <div><dt>游戏封禁</dt><dd :class="{ alert: hasGameBan }">{{ ban.numberOfGameBans || gameBans.length }} 次</dd></div>
          <div><dt>经济封禁</dt><dd>{{ ban.economyBan || '无' }}</dd></div>
          <div><dt>最近封禁</dt><dd>{{ daysText }}</dd></div>
        </dl>
        <div class="identity"><span>{{ personaName }}</span><code>SteamID64 {{ ban.steamId }}</code></div>
        <section v-if="gameBans.length">
          <h3>受封禁的游戏</h3>
          <ul>
            <li v-for="g in gameBans" :key="g.appId">
              <AppIdLink plain :id="g.appId">{{ realAppName(g.name) || unnamedAppLabel(g.appId) }}</AppIdLink>
              <span>{{ [g.banType, g.banStart].filter(Boolean).join(' · ') }}</span>
            </li>
          </ul>
        </section>
      </template>
    </template>
  </div>
</template>

<style scoped>
.ban-record { color:var(--ink); overflow-wrap:anywhere; font-size:clamp(15px, calc(var(--unit) * 1.42), 19px); }
.skeleton { height:160px; }
.stamp { display:flex; gap:14px; align-items:center; padding:18px; border-radius:6px; color:var(--pine); background:color-mix(in srgb,var(--pine) 14%,transparent); font:700 clamp(19px, calc(var(--unit) * 1.85), 24px) var(--title); }
.stamp span { font-size:clamp(15px, calc(var(--unit) * 1.38), 18px); margin-left:auto; }
.alert { color:var(--danger); }
.stamp.alert { background:color-mix(in srgb,var(--danger) 12%,transparent); }
dl,ul { margin:6px 0; padding:0; }
dl div,li,.identity { display:flex; gap:8px; justify-content:space-between; align-items:baseline; padding:12px 0; border-bottom:1px solid var(--line); }
dt { flex:none; }
dd { margin:0; text-align:right; font-weight:700; }
.identity,li { flex-wrap:wrap; }
.identity { color:var(--pine); font-size:clamp(13.5px, calc(var(--unit) * 1.24), 16px); border:0; }
</style>
