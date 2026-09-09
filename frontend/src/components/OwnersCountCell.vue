<script setup>
import { computed, ref } from 'vue'
import { ownerCountOf, ownerSteamIdsOf } from '../utils/compareFormat.js'
import { shortAccountLabel } from '../utils/accountCaption.js'
import { colorOf } from '../utils/compareColors.js'

const props = defineProps({
  row: { type: Object, default: () => ({}) },
  accounts: { type: Array, default: () => [] },
  total: { type: Number, default: 0 },
})

const open = ref(false)
const left = ref(0)
const top = ref(0)
const flip = ref(false)

const owners = computed(() => ownerSteamIdsOf(props.row).map(id => ({
  id,
  label: shortAccountLabel(id, props.accounts),
  color: colorOf(id),
})))

function place(el) {
  const r = el.getBoundingClientRect()
  left.value = Math.min(Math.max(r.left + r.width / 2, 132), window.innerWidth - 132)
  top.value = r.top
  flip.value = r.top < 88
}

function show(e) {
  place(e.currentTarget)
  open.value = true
}

function hide() {
  open.value = false
}
</script>

<template>
  <td class="owners-cell" @mouseenter="show" @mouseleave="hide">
    <span class="owners-num">{{ ownerCountOf(row) }}/{{ total }}</span>
    <Teleport to="body">
      <div
        v-if="open"
        class="owners-tip"
        :class="{ flip }"
        :style="{ left: left + 'px', top: top + 'px' }"
        role="tooltip"
      >
        <p class="owners-tip-h">这些账号有</p>
        <ul v-if="owners.length" class="owners-tip-list">
          <li v-for="o in owners" :key="o.id">
            <i class="dot" :style="{ background: o.color }" />
            <span>{{ o.label }}</span>
          </li>
        </ul>
        <p v-else class="owners-tip-empty">没有账号</p>
      </div>
    </Teleport>
  </td>
</template>

<style scoped>
.owners-cell { white-space: nowrap; }
.owners-num {
  display: inline-block;
  border-bottom: 1px dotted var(--muted);
  cursor: help;
}
</style>

<style>
.owners-tip {
  position: fixed;
  z-index: 4000;
  transform: translate(-50%, calc(-100% - 10px));
  min-width: 140px;
  max-width: 240px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  box-shadow: var(--shadow);
  pointer-events: none;
  font-size: 12px;
  line-height: 1.4;
}
.owners-tip.flip { transform: translate(-50%, 10px); }
.owners-tip-h {
  margin: 0 0 6px;
  font-size: 11px;
  color: var(--muted);
}
.owners-tip-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.owners-tip-list li {
  display: flex;
  align-items: center;
  gap: 6px;
}
.owners-tip .dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex: 0 0 auto;
}
.owners-tip-empty { margin: 0; color: var(--muted); }
</style>
