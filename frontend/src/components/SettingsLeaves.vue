<script setup>
import { computed } from 'vue'
import Icon from './Icon.vue'

const props = defineProps({
  section: { type: String, required: true },
  tabs: { type: Array, required: true },
  accountLabel: { type: String, default: '' },
})
const emit = defineEmits(['section-change'])
const entries = computed(() => [{ id: 'appearance', label: '外观' }, ...props.tabs])
const links = [{ id: 'about', label: '关于 SteamTools' }, { id: 'logs', label: '运行日志' }]
const heading = computed(() => [...entries.value, ...links].find(t => t.id === props.section)?.label)
</script>

<template>
  <div class="leaf-pair">
    <section class="leaf">
      <header class="leaf-head"><h1>设置</h1><Icon name="settings" :size="24" /></header>
      <nav class="leaf-body leaf-lines" aria-label="设置目录">
        <button v-for="(entry, i) in entries" :key="entry.id" type="button"
          :class="{ marked: entry.id === section }" :aria-current="entry.id === section ? 'page' : undefined"
          @click="emit('section-change', entry.id)">
          <i aria-hidden="true">{{ String(i + 1).padStart(2, '0') }}</i>
          <strong>{{ entry.label }}</strong><span aria-hidden="true">〉</span>
        </button>
      </nav>
      <footer class="leaf-foot">
        <button v-for="link in links" :key="link.id" type="button" class="btn ghost"
          :aria-current="section === link.id ? 'page' : undefined" @click="emit('section-change', link.id)">{{ link.label }} 〉</button>
      </footer>
    </section>
    <section class="leaf">
      <header class="leaf-head"><h2>{{ heading }}</h2><span v-if="accountLabel" class="account-label" :title="accountLabel">{{ accountLabel }}</span></header>
      <div :key="section" class="leaf-body"><slot /></div>
      <footer v-if="$slots.footer" class="leaf-foot"><slot name="footer" /></footer>
    </section>
  </div>
</template>

<style scoped>
.leaf-lines button { display: flex; align-items: center; gap: 12px; }
.leaf-foot { justify-content: space-between; }
.leaf-foot button { min-height: 44px; }
.leaf-lines strong { flex: 1; text-align: left; }
.leaf-lines i { color: var(--page-accent); font-weight: bold; }
.account-label { max-width: 48%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
