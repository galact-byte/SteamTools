<script setup>
import { computed } from 'vue'
import { miniToolOf } from '../utils/minitools.js'
import Icon from './Icon.vue'

const props = defineProps({
  tool: { type: String, default: 'minitools' },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  showRefresh: { type: Boolean, default: true },
  showBack: { type: Boolean, default: true },
})

const emit = defineEmits(['back', 'refresh', 'reset'])
const meta = computed(() => miniToolOf(props.tool))
</script>

<template>
  <div class="minitool">
    <div class="minitool-bar">
      <div class="titles">
        <strong><Icon v-if="meta.icon" :name="meta.icon" :size="16" class="tool-ico" /><span>{{ meta.label }}</span></strong>
        <span>{{ meta.desc }}</span>
      </div>
      <div class="acts">
        <button v-if="showBack" type="button" class="btn" @click="emit('back')">返回</button>
        <button v-if="showRefresh" type="button" class="btn" :disabled="loading" @click="emit('refresh')">刷新</button>
        <button type="button" class="btn" :disabled="loading" @click="emit('reset')">重置</button>
      </div>
    </div>
    <p v-if="error" class="error">{{ error }}</p>
    <slot />
  </div>
</template>

<style scoped>
.titles strong { display: inline-flex; align-items: center; gap: 6px; }
.tool-ico { color: var(--accent); }
</style>

<style>
.minitool {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 16px 20px 20px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.minitool-bar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 12px;
  align-items: flex-start;
}
.minitool-bar .titles { display: flex; flex-direction: column; gap: 4px; min-width: 0; }
.minitool-bar .titles strong { font-size: 15px; }
.minitool-bar .titles span { font-size: 12px; color: var(--muted); }
.minitool-bar .acts { display: flex; flex-wrap: wrap; gap: 8px; }
.minitool .form {
  display: flex;
  flex-direction: column;
  gap: 14px;
  max-width: 560px;
}
.minitool .sid-src,
.minitool .form > label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
}
.minitool .source { display: flex; flex-wrap: wrap; gap: 16px; margin-bottom: 4px; }
.minitool .radio {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
}
.minitool input[type='text'],
.minitool input[type='number'] {
  padding: 9px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 13px;
  font-family: var(--mono);
}
.minitool select {
  padding: 9px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  font-size: 13px;
  background: var(--surface);
  color: var(--text);
}
.minitool input:disabled,
.minitool select:disabled { opacity: 0.55; background: var(--surface-2); cursor: not-allowed; }
.minitool input.invalid { border-color: var(--danger); }
.minitool .field-error { font-size: 11px; color: var(--danger); font-weight: 400; }
.minitool .error { color: var(--danger); font-size: 13px; }
.minitool .hint { font-size: 12px; color: var(--muted); line-height: 1.5; }
.minitool .live { font-size: 12px; color: var(--accent); font-weight: 600; }
.minitool .btn {
  padding: 8px 16px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
}
.minitool .btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
  align-self: flex-start;
}
.minitool .btn:disabled { opacity: 0.6; cursor: not-allowed; }
.minitool .out {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 12px;
}
.minitool .tile {
  padding: 16px 18px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-2);
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.minitool .tile.accent {
  border-color: #b8dcf5;
  background: var(--accent-soft);
}
.minitool .lbl { font-size: 12px; color: var(--muted); font-weight: 600; }
.minitool .num {
  font-size: 26px;
  font-weight: 800;
  letter-spacing: -0.03em;
  color: var(--text);
  line-height: 1.1;
}
.minitool .mono { font-family: var(--mono); font-size: 13px; word-break: break-all; }
.minitool .sub { font-size: 12px; color: var(--muted); }
.minitool .sub em {
  font-style: normal;
  font-weight: 800;
  font-size: 18px;
  color: var(--text);
  margin-left: 4px;
}
.minitool .list {
  border: 1px solid var(--border);
  border-radius: 10px;
  overflow: auto;
}
.minitool table { width: 100%; border-collapse: collapse; font-size: 13px; }
.minitool th, .minitool td { padding: 8px 12px; text-align: left; border-bottom: 1px solid var(--border); }
.minitool th { background: var(--thead-bg); color: var(--muted); font-size: 12px; }
.minitool .rare { color: var(--warn); font-weight: 700; }
@media (max-width: 720px) {
  .minitool { padding: 12px; }
  .minitool .num { font-size: 22px; }
  .minitool-bar { flex-direction: column; }
}
</style>
