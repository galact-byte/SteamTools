<script setup>
import { ref, computed, watch } from 'vue'
import { useEscapeTick } from '../composables/useAppConfirm.js'
import { accountSelectMeta } from '../utils/accountCaption.js'
import { regionShort } from '../utils/regions.js'
import { colorOf } from '../utils/compareColors.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  modelValue: { type: Array, default: () => [] },
  open: { type: Boolean, default: false },
  minSelect: { type: Number, default: 2 },
  title: { type: String, default: '选择账号' },
  showChips: { type: Boolean, default: true },
  variant: { type: String, default: 'modal' },
})

const emit = defineEmits(['update:modelValue', 'update:open', 'confirm', 'change'])

const selected = ref([...props.modelValue])
const failedAvatars = ref(new Set())
const escapeTick = useEscapeTick()

watch(() => props.open, (v) => {
  if (v) selected.value = [...props.modelValue]
})

watch(() => props.modelValue, (v) => {
  if (props.variant === 'grid' || !props.open) selected.value = [...v]
})

watch(escapeTick, () => {
  if (props.open) close()
})

const canConfirm = computed(() => selected.value.length >= props.minSelect)
const isGrid = computed(() => props.variant === 'grid')

function avatarOk(url) {
  return !!url && !failedAvatars.value.has(url)
}

function onAvatarError(url) {
  if (!url) return
  const next = new Set(failedAvatars.value)
  next.add(url)
  failedAvatars.value = next
}

function emitSel(list) {
  emit('update:modelValue', [...list])
  emit('change', [...list])
}

function toggle(id) {
  const next = [...selected.value]
  const idx = next.indexOf(id)
  if (idx >= 0) next.splice(idx, 1)
  else next.push(id)
  selected.value = next
  if (isGrid.value) emitSel(next)
}

function selectAll() {
  selected.value = props.accounts.map(a => a.id)
  if (isGrid.value) emitSel(selected.value)
}

function clearAll() {
  selected.value = []
  if (isGrid.value) emitSel([])
}

function confirm() {
  if (!canConfirm.value) return
  emitSel(selected.value)
  emit('confirm', selected.value.map(id => props.accounts.find(a => a.id === id)).filter(Boolean))
  emit('update:open', false)
}

function close() {
  emit('update:open', false)
}

function metaOf(acc) {
  return accountSelectMeta(acc, props.accounts)
}

function labelOf(id) {
  const a = props.accounts.find(x => x.id === id)
  return a ? (a.label || a.steamId) : id
}
</script>

<template>
  <div v-if="isGrid" class="grid-wrap">
    <div class="grid-bar">
      <span class="sel-count">已选 {{ selected.length }} 个 · 至少 {{ minSelect }} 个</span>
      <button type="button" class="link" :disabled="!accounts.length" @click="selectAll">全选</button>
      <button type="button" class="link" :disabled="!selected.length" @click="clearAll">清空</button>
    </div>
    <div v-if="!accounts.length" class="grid-empty">还没有已保存账号，可先去账号管理添加，或手动输入 SteamID。</div>
    <ul v-else class="acc-grid">
      <li
        v-for="a in accounts"
        :key="a.id"
        class="acc-card"
        :class="{ on: selected.includes(a.id) }"
        :style="{ '--acc-color': colorOf(a.steamId) }"
        @click="toggle(a.id)"
      >
        <input type="checkbox" :checked="selected.includes(a.id)" @click.stop @change="toggle(a.id)" />
        <img
          v-if="avatarOk(metaOf(a).avatar)"
          class="avatar"
          :src="metaOf(a).avatar"
          alt=""
          @error="onAvatarError(metaOf(a).avatar)"
        />
        <span v-else class="avatar ph">{{ metaOf(a).initial }}</span>
        <div class="acc-txt">
          <strong>{{ a.label || a.steamId }}</strong>
          <span class="sub">{{ regionShort(a.region) }} · {{ a.steamId }}</span>
        </div>
      </li>
    </ul>
  </div>

  <Teleport v-else to="body">
    <div v-if="open" class="modal-backdrop" @click.self="close">
      <div class="modal">
        <header class="modal-head">
          <h3>{{ title }}</h3>
          <button type="button" class="close-btn" @click="close">×</button>
        </header>
        <p class="modal-sub">至少选择 {{ minSelect }} 个账号用于比对</p>
        <div class="modal-actions-top">
          <button type="button" class="link" @click="selectAll">全选</button>
          <button type="button" class="link" @click="clearAll">清空</button>
          <span class="sel-count">已选 {{ selected.length }} 个</span>
        </div>
        <ul class="acc-pick-list">
          <li
            v-for="a in accounts"
            :key="a.id"
            class="acc-pick-item"
            :class="{ picked: selected.includes(a.id) }"
            @click="toggle(a.id)"
          >
            <input type="checkbox" :checked="selected.includes(a.id)" @click.stop @change="toggle(a.id)" />
            <div class="acc-pick-main">
              <span class="acc-pick-label">{{ a.label || a.steamId }}</span>
              <code>{{ a.steamId }}</code>
            </div>
          </li>
        </ul>
        <footer class="modal-foot">
          <button type="button" class="btn" @click="close">取消</button>
          <button type="button" class="btn primary" :disabled="!canConfirm" @click="confirm">
            确认选择 ({{ selected.length }})
          </button>
        </footer>
      </div>
    </div>
  </Teleport>

  <div v-if="!isGrid && showChips && modelValue.length && !open" class="chips">
    <span v-for="id in modelValue" :key="id" class="chip">{{ labelOf(id) }}</span>
  </div>
</template>

<style scoped>
.grid-wrap { display: flex; flex-direction: column; gap: 10px; }
.grid-bar { display: flex; align-items: center; gap: 12px; font-size: 12px; }
.grid-empty { font-size: 13px; color: var(--muted); padding: 12px 0; }
.acc-grid {
  list-style: none;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 8px;
}
.acc-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-left: 3px solid var(--acc-color, var(--accent));
  border-radius: 10px;
  background: var(--surface);
  cursor: pointer;
  min-width: 0;
}
.acc-card:hover { background: var(--row-hover); }
.acc-card.on { border-color: var(--accent); background: var(--accent-soft); }
.avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  object-fit: cover;
  flex-shrink: 0;
  background: var(--surface-2);
}
.avatar.ph {
  display: grid;
  place-items: center;
  font-size: 13px;
  font-weight: 700;
  color: var(--accent);
}
.acc-txt { min-width: 0; display: flex; flex-direction: column; gap: 2px; }
.acc-txt strong { font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.acc-txt .sub { font-size: 11px; color: var(--muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.sel-count { color: var(--muted); margin-right: auto; }

.modal-backdrop {
  position: fixed; inset: 0; background: rgba(0, 0, 0, 0.45);
  display: grid; place-items: center; z-index: 100;
}
.modal {
  width: min(480px, 92vw); max-height: 80vh; background: var(--surface);
  border-radius: 12px; box-shadow: var(--shadow); display: flex; flex-direction: column; overflow: hidden;
}
.modal-head { display: flex; justify-content: space-between; align-items: center; padding: 16px 18px 8px; }
.modal-head h3 { font-size: 16px; }
.close-btn { font-size: 22px; line-height: 1; opacity: 0.6; }
.modal-sub { padding: 0 18px 10px; font-size: 12px; color: var(--muted); }
.modal-actions-top { display: flex; gap: 12px; align-items: center; padding: 0 18px 10px; font-size: 12px; }
.acc-pick-list { list-style: none; overflow-y: auto; padding: 0 12px; flex: 1; min-height: 0; }
.acc-pick-item {
  display: flex; gap: 10px; align-items: flex-start; padding: 10px 12px;
  border-radius: 8px; cursor: pointer; border: 1px solid transparent;
}
.acc-pick-item:hover { background: var(--surface-2); }
.acc-pick-item.picked { background: var(--accent-soft); border-color: #b8dcf5; }
.acc-pick-label { font-weight: 600; font-size: 13px; display: block; }
.acc-pick-main code { font-size: 11px; color: var(--muted); font-family: var(--mono); }
.modal-foot { display: flex; justify-content: flex-end; gap: 8px; padding: 14px 18px; border-top: 1px solid var(--border); }
.btn { padding: 8px 16px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 13px; }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn:disabled { opacity: 0.5; cursor: not-allowed; }
.link { color: var(--accent); font-size: 12px; background: none; border: none; padding: 0; }
.link:disabled { opacity: 0.45; }
.chips { display: flex; flex-wrap: wrap; gap: 6px; }
.chip { font-size: 11px; padding: 3px 8px; border-radius: 999px; background: var(--accent-soft); color: var(--accent); }
</style>
