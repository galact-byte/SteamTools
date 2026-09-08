<script setup>
import { computed } from 'vue'

const props = defineProps({
  items: { type: Array, default: () => [] },
  headline: { type: String, default: '' },
  venn: { type: Object, default: null },
})

const showVenn = computed(() => {
  const v = props.venn
  return v && v.aLabel && v.bLabel
})
</script>

<template>
  <div v-if="headline || items.length || showVenn" class="sum-wrap">
    <p v-if="headline" class="headline">{{ headline }}</p>
    <div v-if="showVenn" class="venn">
      <div class="blob a" :style="{ background: venn.aColor || '#3b82f6' }">
        <strong>{{ venn.aOnly }}</strong>
        <span>{{ venn.aLabel }} 独有</span>
      </div>
      <div class="blob mid">
        <strong>{{ venn.both }}</strong>
        <span>共同</span>
      </div>
      <div class="blob b" :style="{ background: venn.bColor || '#f59e0b' }">
        <strong>{{ venn.bOnly }}</strong>
        <span>{{ venn.bLabel }} 独有</span>
      </div>
    </div>
    <div v-if="items.length" class="sum-grid">
      <div v-for="it in items" :key="it.label" class="sum-card">
        <div class="num">{{ it.value }}</div>
        <div class="lab">{{ it.label }}</div>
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
  padding: 12px 16px;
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
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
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
.num { font-size: 18px; font-weight: 700; color: var(--text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.lab { font-size: 12px; color: var(--muted); margin-top: 4px; }
</style>
