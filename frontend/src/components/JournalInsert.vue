<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'

defineProps({ title: { type: String, required: true }, fullPage: Boolean })
const emit = defineEmits(['close'])
const dialog = ref(null)
let observer

// 原生模态层相对视口定位，夹页只遮住当前书本，不遮住书签和桌面。
function align() {
  const book = dialog.value.closest('.journal').querySelector('.book')
  const { left, top, width, height } = book.getBoundingClientRect()
  Object.assign(dialog.value.style, {
    left: `${left}px`, top: `${top}px`, width: `${width}px`, height: `${height}px`,
  })
}

onMounted(() => {
  align()
  observer = new ResizeObserver(align)
  observer.observe(dialog.value.closest('.journal').querySelector('.book'))
  window.addEventListener('resize', align)
  dialog.value.showModal()
})
onBeforeUnmount(() => {
  observer?.disconnect()
  window.removeEventListener('resize', align)
  dialog.value.close()
})
</script>

<template>
  <Teleport to=".journal">
    <dialog ref="dialog" class="journal-insert" :class="{ spread: fullPage }" :aria-label="title" aria-modal="true"
      @cancel.prevent="emit('close')" @click.self="emit('close')">
      <section class="insert-sheet" :class="{ 'leaf-wide': fullPage }">
        <header :class="{ 'leaf-head': fullPage }">
          <h2>{{ title }}</h2>
          <button v-if="!fullPage" type="button" aria-label="关闭" @click="emit('close')">×</button>
        </header>
        <div class="insert-body"><slot /></div>
        <footer><slot name="actions" /></footer>
      </section>
    </dialog>
  </Teleport>
</template>

<style scoped>
.journal-insert {
  --surface: var(--paper);
  --surface-2: var(--linen);
  --text: var(--ink);
  --border: var(--rule);
  --border-strong: var(--pine);
  --accent: var(--ink);
  --on-accent: var(--paper);
  --accent-hover: var(--quiet);
  --danger: var(--pigment-12);
  position: fixed;
  inset: auto;
  margin: 0;
  padding: 12px;
  border: 0;
  border-radius: 10px;
  max-width: none;
  max-height: none;
  background: var(--shadow);
  color: var(--ink);
  font: 14px/1.6 var(--cjk);
}
.journal-insert[open] { display: grid; place-items: center; grid-template-rows: minmax(0, 1fr); }
.journal-insert::backdrop { background: transparent; }
.insert-sheet {
  width: min(var(--insert-width, 580px), 100%);
  max-height: 100%;
  min-width: 0;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr) auto;
  padding: 8px 24px 12px;
  background-color: var(--paper);
  border-top: 4px solid var(--pine);
  border-radius: 4px 4px 10px 4px;
  box-shadow: 0 3px var(--linen), 0 5px 8px var(--shadow);
  overflow-wrap: anywhere;
}
.journal-insert.spread { padding: 0; background: var(--paper); font-size: var(--fine); }
.spread .insert-sheet {
  width: 100%; height: 100%; padding: calc(2 * var(--unit)) calc(3.5 * var(--unit));
  border: none; box-shadow: none; background-color: var(--paper);
}
.spread .insert-sheet h2 { font-size: clamp(22px, calc(2.6 * var(--unit)), 36px); }
.insert-sheet header, .insert-sheet footer { display: flex; align-items: center; gap: 8px; }
.insert-sheet header { justify-content: space-between; border-bottom: 2px solid var(--ink); }
.insert-sheet h2 { font: bold 23px/1.3 var(--title); }
.insert-sheet header button { font-size: 22px; }
.insert-body { overflow: auto; overscroll-behavior: contain; padding: 12px 0; }
.insert-sheet footer { justify-content: flex-end; border-top: 1px dashed var(--quiet); padding-top: 12px; }
</style>
