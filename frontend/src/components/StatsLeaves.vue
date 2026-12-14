<script>
// 两个业务视图由父级互斥挂载；只在本次会话中按账号记住统计目录。
const sections = new Map()
const entries = [
  ['value', '游戏库估值'], ['tags', '类型与标签'], ['activity', '活跃与沉睡'],
  ['reviews', '评测分布'], ['achievements', '游戏成就'], ['overview', '游戏库概览'],
  ['hours', '游玩时长'], ['single', '单游戏统计'],
]
</script>

<script setup>
import { computed, ref, watch } from 'vue'
import Icon from './Icon.vue'

const props = defineProps({ steamId: String, count: Number, achievements: Boolean })
const emit = defineEmits(['navigate'])
const selected = ref('value')
watch(() => props.steamId, id => { selected.value = sections.get(id) || 'value' }, { immediate: true })
const section = computed(() => props.achievements ? 'achievements' : selected.value)
const heading = computed(() => entries.find(([id]) => id === section.value)[1])

function choose(id) {
  if (id === section.value) return
  if (id === 'achievements') return emit('navigate', 'achievements')
  sections.set(props.steamId, id)
  if (props.achievements) emit('navigate', 'gamestats')
  else selected.value = id
}
</script>

<template>
  <div class="leaf-pair">
    <section class="leaf">
      <header class="leaf-head"><h1>统计索引</h1><span>{{ count }} 款</span></header>
      <nav class="leaf-body leaf-lines" aria-label="统计索引">
        <button v-for="([id, label], i) in entries" :key="id" type="button"
          :class="{ marked: id === section }" :aria-current="id === section ? 'page' : undefined" @click="choose(id)">
          <i aria-hidden="true">{{ String(i + 1).padStart(2, '0') }}</i>
          <strong>{{ label }}</strong><span aria-hidden="true">〉</span>
        </button>
      </nav>
      <footer class="leaf-foot"><slot name="actions" /></footer>
    </section>
    <section class="leaf">
      <header class="leaf-head"><h2>{{ heading }}</h2><Icon name="bar-chart" :size="24" /></header>
      <div :key="`${steamId}:${section}`" class="leaf-body"><slot :section="section" /></div>
      <footer class="leaf-foot"><slot name="footer" /></footer>
    </section>
  </div>
</template>

<style scoped>
.leaf-lines { display: block; }
.leaf-lines button { display: flex; width: 100%; align-items: center; gap: 12px; min-height: 44px; color: var(--ink); }
.leaf-lines strong { flex: 1; text-align: left; }
.leaf-lines i { color: var(--page-accent); font-weight: bold; }
.leaf-foot { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
</style>
