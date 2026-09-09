<script setup>
import { MINI_TOOLS } from '../utils/minitools.js'

const emit = defineEmits(['navigate'])
const tools = MINI_TOOLS.filter(t => !t.hub)
</script>

<template>
  <div class="hub">
    <p class="lead">本地小工具合集。需要账号数据的功能会由后端携带 Web API Key 请求 Steam，页面里不会出现密钥。</p>
    <div class="grid">
      <button v-for="t in tools" :key="t.id" type="button" class="card" @click="emit('navigate', t.id)">
        <span class="ico">{{ t.icon }}</span>
        <strong>{{ t.label }}</strong>
        <span>{{ t.desc }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.hub { padding: 8px 4px 16px; }
.lead { font-size: 13px; color: var(--muted); line-height: 1.6; margin-bottom: 16px; max-width: 640px; }
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 12px;
}
.card {
  text-align: left;
  padding: 16px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.card:hover { border-color: var(--accent); background: var(--accent-soft); }
.ico { font-size: 22px; }
.card strong { font-size: 14px; }
.card span:last-child { font-size: 12px; color: var(--muted); line-height: 1.4; }
</style>
