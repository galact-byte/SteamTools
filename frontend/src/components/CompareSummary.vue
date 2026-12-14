<script setup>
import { computed } from 'vue'

const props = defineProps({
  items: { type: Array, default: () => [] },
  venn: { type: Object, default: null },
  breakdown: { type: Array, default: () => [] },
  breakdownTitle: { type: String, default: '' },
})

const showVenn = computed(() => {
  const v = props.venn
  return v && v.aLabel && v.bLabel
})

function valueLines(it) {
  if (Array.isArray(it?.lines) && it.lines.length) return it.lines.map(String)
  const v = it?.value == null || it.value === '' ? '—' : String(it.value)
  if (v.includes(' · ')) return v.split(' · ').map(s => s.trim()).filter(Boolean)
  return [v]
}

function cardTitle(it) {
  return valueLines(it).join('\n')
}
</script>

<template>
  <div v-if="items.length || showVenn || breakdown.length" class="sum-wrap">
    <div v-if="showVenn" class="venn">
      <div class="blob a" :style="{ '--group-color': venn.aColor || 'var(--pine)' }" :title="venn.aTitle || venn.aLabel">
        <strong>{{ venn.aOnly }}</strong>
        <span>{{ venn.aLabel }} 独有</span>
      </div>
      <div class="blob mid">
        <strong>{{ venn.both }}</strong>
        <span>共同</span>
      </div>
      <div class="blob b" :style="{ '--group-color': venn.bColor || 'var(--page-accent)' }" :title="venn.bTitle || venn.bLabel">
        <strong>{{ venn.bOnly }}</strong>
        <span>{{ venn.bLabel }} 独有</span>
      </div>
    </div>
    <div v-if="items.length" class="sum-grid">
      <div v-for="it in items" :key="it.label" class="sum-card" :title="cardTitle(it)">
        <div class="num" :class="{ multi: valueLines(it).length > 1 }">
          <span v-for="(line, i) in valueLines(it)" :key="i">{{ line }}</span>
        </div>
        <div class="lab">{{ it.label }}</div>
      </div>
    </div>
    <div v-if="breakdown.length" class="break-wrap">
      <div v-if="breakdownTitle" class="break-title">{{ breakdownTitle }}</div>
      <div class="break-chips">
        <div
          v-for="b in breakdown"
          :key="b.sid || b.label"
          class="break-chip"
          :title="b.title || b.label"
          :style="{ '--chip-color': b.color || 'var(--accent)' }"
        >
          <span class="break-name">{{ b.label }}</span>
          <strong>{{ b.value }}</strong>
          <span v-if="b.sub" class="break-sub">{{ b.sub }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.sum-wrap { border-bottom: 1px solid var(--line); padding: 8px 0; }
.venn {
  display: flex;
  align-items: stretch;
  gap: 8px;
  padding: 4px 0 8px;
}
.blob {
  flex: 1;
  min-width: 0;
  border-top: 3px solid var(--group-color, var(--ink));
  padding: 4px;
  color: var(--ink);
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.blob strong { font-size: 20px; }
.blob span { font-size: var(--fs-sm); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.sum-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(116px, 1fr));
  gap: 8px;
  padding: 8px 0;
}
.sum-card {
  padding: 4px 8px;
  border-left: 1px solid var(--line);
  min-width: 0;
}
.num {
  font-size: 20px;
  font-weight: 700;
  color: var(--text);
  line-height: 1.25;
  word-break: break-word;
}
.num.multi {
  font-size: 14px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.lab { font-size: 12px; color: var(--muted); margin-top: 4px; }
.break-wrap { padding: 4px 0; }
.break-title {
  font-size: 12px;
  color: var(--muted);
  margin-bottom: 6px;
}
.break-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.break-chip {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
  max-width: 100%;
  padding: 4px 8px;
  border-left: 3px solid var(--chip-color);
}
.break-name {
  font-size: 12px;
  color: var(--muted);
  max-width: 8em;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.break-chip strong {
  font-size: 16px;
  font-weight: 700;
  color: var(--text);
  word-break: break-word;
}
.break-sub { font-size: 12px; color: var(--muted); }
</style>
