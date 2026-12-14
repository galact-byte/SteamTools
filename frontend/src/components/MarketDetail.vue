<script setup>
import { onMounted, ref } from 'vue'

const emit = defineEmits(['close'])
const dialog = ref(null)
onMounted(() => dialog.value.showModal())
</script>

<template>
  <dialog ref="dialog" aria-label="报价详情" @close="emit('close')" @click.self="dialog.close()">
    <div class="detail-body">
      <button type="button" class="btn close-detail" autofocus @click="dialog.close()">关闭</button>
      <slot />
    </div>
  </dialog>
</template>

<style scoped>
dialog {
  width: min(560px, 90vw);
  max-height: 80vh;
  margin: auto;
  padding: 0;
  background: var(--paper);
  color: var(--ink);
  border: 1px solid var(--line);
  overflow-wrap: anywhere;
}
dialog::backdrop { background: color-mix(in srgb, var(--ink) 35%, transparent); }
.detail-body { padding: 20px; }
.close-detail { float: right; margin-left: 12px; }
.detail-body :deep(h3) { margin: 0 0 8px; min-height: var(--control-h); }
.detail-body :deep(table) { width: 100%; margin-block: 12px; border-collapse: collapse; font-size: 13px; }
.detail-body :deep(:is(th, td)) { padding: 8px 4px; text-align: left; border-bottom: 1px solid var(--line); }
</style>
