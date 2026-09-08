<script setup>
import { computed } from 'vue'

const props = defineProps({
  items: { type: Array, default: () => [] },
  headline: { type: String, default: '' },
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
  <div v-if="headline || items.length || showVenn || breakdown.length" class="sum-wrap">
    <p v-if="headline" class="headline">{{ headline }}</p>
    <div v-if="showVenn" class="venn">
      <div class="blob a" :style="{ background: venn.aColor || '#3b82f6' }" :title="venn.aTitle || venn.aLabel">
        <strong>{{ venn.aOnly }}</strong>
        <span>{{ venn.aLabel }} 独有</span>
      </div>
      <div class="blob mid">
        <strong>{{ venn.both }}</strong>
        <span>共同</span>
      </div>
      <div class="blob b" :style="{ background: venn.bColor || '#f59e0b' }" :title="venn.bTitle || venn.bLabel">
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
.sum-wrap { border-bottom: 1px solid var(--border); }
.headline {
  margin: 0;
  padding: 12px 16px 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--text);
  font-weight: 600;
}
.venn {
  display: flex;
  align-items: stretch;
  gap: 8px;
  padding: 12px 16px 0;
}
.blob {
  flex: 1;
  min-width: 0;
  border-radius: 12px;
  padding: 12px 10px;
  color: #fff;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.blob strong { font-size: 20px; }
.blob span { font-size: 11px; opacity: 0.92; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.blob.mid { background: #64748b; }
.sum-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(148px, 1fr));
  gap: 8px;
  padding: 8px 16px 12px;
}
.sum-card {
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-2);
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
.break-wrap { padding: 0 16px 12px; }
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
  padding: 8px 12px;
  border: 1px solid var(--border);
  border-left: 3px solid var(--chip-color);
  border-radius: 8px;
  background: var(--surface-2);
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
