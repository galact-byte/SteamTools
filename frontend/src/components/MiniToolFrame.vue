<script setup>
import { miniToolOf } from '../utils/minitools.js'

defineProps({
  tool: { type: String, default: '' },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  showRefresh: { type: Boolean, default: true },
  showBack: { type: Boolean, default: true },
})
const emit = defineEmits(['back', 'refresh', 'reset'])
</script>

<template>
  <div class="tool-sheet" :aria-busy="loading">
    <p v-if="error" class="sheet-error" role="alert">{{ error }}</p>
    <slot />
    <div v-if="tool" role="group" class="sheet-actions" :aria-label="miniToolOf(tool).desc">
      <button v-if="showBack" type="button" class="btn" @click="emit('back')">返回</button>
      <button v-if="showRefresh" type="button" class="btn" :disabled="loading" @click="emit('refresh')">刷新</button>
      <button type="button" class="btn" :disabled="loading" @click="emit('reset')">重置</button>
    </div>
  </div>
</template>

<style scoped>
.tool-sheet {
  --text: var(--ink);
  --surface: var(--paper);
  --surface-2: color-mix(in srgb, var(--ink) 8%, var(--paper));
  --border: var(--line);
  --border-strong: var(--pine);
  --accent: var(--black);
  --accent-hover: color-mix(in srgb, var(--black) 85%, var(--pine));
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 8px;
  color: var(--ink);
  font-size: 14px;
  line-height: 1.5;
  overflow-wrap: anywhere;
  font-variant-numeric: tabular-nums;
}
.sheet-actions, .tool-sheet :deep(.tool-actions) {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.sheet-actions { border-top: 1px solid var(--line); padding-top: 8px; }
.sheet-error, .tool-sheet :deep(.tool-error) { color: var(--danger); margin: 0; }
.tool-sheet :deep(.tool-note) { font-size: 12px; color: color-mix(in srgb, var(--ink) 80%, var(--paper)); margin: 0; }
.tool-sheet :deep(.tool-field), .tool-sheet :deep(.tool-value) {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
  align-items: center;
  gap: 8px;
  min-height: 44px;
  padding-block: 4px;
  border-bottom: 1px solid var(--line);
}
.tool-sheet :deep(.tool-value) { grid-template-columns: 1fr minmax(0, auto); }
.tool-sheet :deep(.tool-value > :last-child) { text-align: right; justify-self: end; }
.tool-sheet :deep(.tool-field :is(select, input:not([type=checkbox]))) {
  width: 100%;
  min-width: 0;
  height: 44px;
  background: color-mix(in srgb, var(--paper) 90%, transparent);
  border: 1px solid var(--line);
  color: var(--ink);
  padding-inline: 8px;
  font: inherit;
}
.tool-sheet :deep(.tool-field input::placeholder) { color: var(--quiet); }
.tool-sheet :deep(.tool-field input.invalid) { border-color: var(--danger); }
.tool-sheet :deep(.tool-item) {
  display: block;
  width: 100%;
  padding: 8px 0;
  border: 0;
  border-bottom: 1px solid var(--line);
  background: transparent;
  color: inherit;
  text-align: left;
  white-space: normal;
  overflow-wrap: anywhere;
  font: inherit;
  cursor: pointer;
}
.tool-sheet :deep(.tool-item:hover) { background: color-mix(in srgb, var(--pine) 8%, transparent); }
.tool-sheet :deep(.tool-item:focus-visible) { outline: 2px solid var(--pine); outline-offset: -2px; }
.tool-sheet :deep(.tool-link) { color: var(--page-accent); font-weight: 600; }
</style>
