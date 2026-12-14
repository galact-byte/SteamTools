<script setup>
import { nextTick, ref, watch } from 'vue'
import Icon from './Icon.vue'
import AccountBar from './AccountBar.vue'

const props = defineProps({
  page: String, title: String, icon: String, player: Boolean, entries: Array,
  accounts: Array, activeId: String,
})
const emit = defineEmits(['change', 'navigate', 'toast'])
const directory = ref(null)
watch(() => props.page, async () => {
  await nextTick()
  directory.value?.querySelector('[aria-current]')?.scrollIntoView({ block: 'nearest' })
}, { immediate: true })
</script>

<template>
  <div v-if="entries" class="leaf-pair">
    <section class="leaf">
      <header class="leaf-head"><h1>{{ player ? '玩家资料' : '游戏工具' }}</h1><span>{{ String(entries.length).padStart(2, '0') }} 项</span></header>
      <div ref="directory" class="leaf-body">
        <AccountBar v-if="player" :accounts="accounts" :active-id="activeId" @change="emit('change', $event)"
          @manage="emit('navigate', 'accounts')" @toast="emit('toast', $event)" />
        <nav class="leaf-lines" :aria-label="player ? '资料目录' : '游戏工具'">
          <button v-for="(item, i) in entries" :key="item.id" type="button" :class="{ marked: item.id === page }"
            :aria-current="page === item.id ? 'page' : null" @click="emit('navigate', item.id)">
            <i v-if="player">{{ String(i + 1).padStart(2, '0') }}</i><Icon v-else :name="item.icon" />
            <strong>{{ item.label }}</strong><Icon name="arrow-right" />
          </button>
        </nav>
      </div>
      <footer v-if="player" class="leaf-foot"><button class="btn ghost" @click="emit('navigate', 'accounts')">管理账号 〉</button></footer>
    </section>
    <section class="leaf">
      <header class="leaf-head"><h2>{{ title }}</h2><slot name="query" /><Icon v-if="icon" :name="icon" :size="22" /></header>
      <div :key="page" class="leaf-body"><slot /></div>
    </section>
  </div>
  <slot v-else />
</template>

<style scoped>
.leaf-lines button { display: flex; align-items: center; gap: 12px; }
.leaf-lines strong { flex: 1; text-align: left; }
.leaf-lines i { color: var(--page-accent); font: bold italic var(--letters) var(--num); }
</style>
