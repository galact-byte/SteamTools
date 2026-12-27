<script setup>
import { computed, ref, watch } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { isPrivateError } from '../utils/errorMapper.js'
import { openSteamProfile } from '../utils/compareFormat.js'
import EmptyState from './EmptyState.vue'
import ExportPicker from './ExportPicker.vue'
import Icon from './Icon.vue'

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
const isPrivate = computed(() => isPrivateError(props.error) || isPrivateError(props.result?.warning))
const friends = computed(() => props.result?.friends || [])
const noFriends = computed(() => !friends.value.length)
const filteredFriends = computed(() => {
  const q = search.value.trim().toLowerCase()
  return friends.value.filter(r => !q || String(r.personaName || '').toLowerCase().includes(q) || String(r.steamId || '').includes(q))
})
const visibleFriends = computed(() => filteredFriends.value.slice(0, visibleLimit.value))
const hasMore = computed(() => filteredFriends.value.length > visibleLimit.value)
const { sentinel } = useInfiniteScroll(() => { visibleLimit.value += PAGE_SIZE }, { hasMore })
watch([search, () => props.result], () => { visibleLimit.value = PAGE_SIZE })
</script>

<template>
  <div class="contacts">
    <template v-if="loading && !result">
      <div v-for="i in 6" :key="i" class="skeleton" />
    </template>
    <EmptyState v-else-if="error && !result" title="查询失败" :description="error" :private="isPrivateError(error)" />
    <EmptyState v-else-if="!result" title="尚未查询" description="点击「查询」获取好友列表" />
    <EmptyState v-else-if="isPrivate && noFriends" title="账号资料私有，无法获取数据"
      description="好友列表未公开（HTTP 401）。请在 Steam 隐私设置中将好友列表设为公开。" private />
    <template v-else>
      <div v-if="result.warning && !isPrivate" class="info-banner">{{ result.warning }}</div>
      <EmptyState v-if="noFriends" title="无好友数据" description="该账号可能没有好友，或列表未公开" />
      <template v-else>
        <div class="actions">
          <span>{{ result.count ?? friends.length }} 位好友</span>
          <input v-model="search" type="search" class="sm" aria-label="搜索好友昵称或 SteamID" placeholder="昵称 / SteamID" />
          <button type="button" class="btn sm" @click="exportOpen = true">导出 Excel</button>
        </div>
        <p v-if="!filteredFriends.length" role="status">无匹配好友</p>
        <ul v-else>
          <li v-for="f in visibleFriends" :key="f.steamId">
            <span class="portrait">
              <img v-if="f.avatarFull" :key="f.avatarFull" :src="f.avatarFull" alt="" loading="lazy" @error="$event.target.hidden = true" />
              <Icon name="user" :size="20" />
            </span>
            <a href="#" @click.prevent="openSteamProfile(f.steamId)">{{ f.personaName || f.steamId }}</a>
            <code v-if="f.personaName">{{ f.steamId }}</code>
          </li>
        </ul>
        <div v-if="hasMore" ref="sentinel">还有 {{ filteredFriends.length - visibleLimit }} 人</div>
      </template>
    </template>
    <ExportPicker :open="exportOpen" file-name="friends" :fields="exportFields" :rows="friends"
      @close="exportOpen = false" @toast="emit('toast', $event)" />
  </div>
</template>

<style scoped>
.contacts { color:var(--ink); font-size:clamp(15px, calc(var(--unit) * 1.42), 19px); }
.skeleton { height:36px; margin-bottom:8px; }
.actions { display:flex; align-items:center; flex-wrap:wrap; gap:8px; font-size:clamp(13.5px, calc(var(--unit) * 1.26), 16px); }
.actions input { flex:1 1 104px; min-width:0; }
ul { margin:6px 0; padding:0; list-style:none; }
li { display:flex; gap:9px; align-items:center; border-bottom:1px solid var(--line); padding:10px 0; }
.portrait { display:grid; place-items:center; color:var(--pine); width:24px; flex:none; }
img { width:24px; height:24px; border-radius:50%; }
img:not([hidden]) + * { display:none; }
a { color:var(--ink); overflow-wrap:anywhere; text-decoration:none; }
a:hover { text-decoration:underline; }
code { margin-left:auto; font:clamp(13px, calc(var(--unit) * 1.2), 15px) var(--mono); color:var(--pine); }
</style>
