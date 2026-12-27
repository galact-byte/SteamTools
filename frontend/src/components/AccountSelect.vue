<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useEscapeTick } from '../composables/useAppConfirm.js'
import { accountSelectMeta } from '../utils/accountCaption.js'
import Icon from './Icon.vue'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  placeholder: { type: String, default: '请先添加账号' },
})

const emit = defineEmits(['update:modelValue', 'change'])

const open = ref(false)
const root = ref(null)
const trigger = ref(null)
const panelStyle = ref({})
const escapeTick = useEscapeTick()

const selected = computed(() =>
  props.accounts.find(a => a.id === props.modelValue) || props.accounts[0] || null
)

const optionRows = computed(() =>
  props.accounts.map(a => ({ account: a, meta: accountSelectMeta(a, props.accounts) }))
)

const selectedMeta = computed(() => selected.value ? accountSelectMeta(selected.value, props.accounts) : null)
const panelId = 'account-select-panel'
const failedAvatars = ref(new Set())

function avatarOk(url) {
  return !!url && !failedAvatars.value.has(url)
}

function onAvatarError(url) {
  if (!url) return
  const next = new Set(failedAvatars.value)
  next.add(url)
  failedAvatars.value = next
}

watch(escapeTick, () => { open.value = false })

watch(open, (v) => {
  if (v) nextTick(placePanel)
})

function placePanel() {
  const el = trigger.value
  if (!el) return
  const r = el.getBoundingClientRect()
  const width = Math.max(r.width + 10, 320)
  const maxW = Math.min(560, window.innerWidth - 24)
  const left = Math.min(r.left, Math.max(12, window.innerWidth - Math.min(width, maxW) - 12))
  panelStyle.value = {
    top: `${r.bottom + 4}px`,
    left: `${left}px`,
    minWidth: `${r.width + 10}px`,
    width: `${Math.min(width, maxW)}px`,
  }
}

function toggle() {
  if (props.disabled || !props.accounts.length) return
  open.value = !open.value
}

function pick(account) {
  if (!account) return
  emit('update:modelValue', account.id)
  emit('change', account.id)
  open.value = false
}

function onDocDown(e) {
  if (!open.value) return
  const t = e.target
  if (root.value?.contains(t)) return
  const panel = document.getElementById('account-select-panel')
  if (panel?.contains(t)) return
  open.value = false
}

function onWin() {
  if (open.value) placePanel()
}

onMounted(() => {
  document.addEventListener('mousedown', onDocDown)
  window.addEventListener('resize', onWin)
  window.addEventListener('scroll', onWin, true)
})
onUnmounted(() => {
  document.removeEventListener('mousedown', onDocDown)
  window.removeEventListener('resize', onWin)
  window.removeEventListener('scroll', onWin, true)
})
</script>

<template>
  <div ref="root" class="account-select" :class="{ open, disabled }">
    <button
      ref="trigger"
      id="account-select"
      type="button"
      class="as-trigger"
      :disabled="disabled || !accounts.length"
      :title="selectedMeta?.tooltip || placeholder"
      :aria-expanded="open"
      @click="toggle"
    >
      <template v-if="selected">
        <img
          v-if="avatarOk(selectedMeta.avatar)"
          class="as-avatar"
          :src="selectedMeta.avatar"
          alt=""
          @error="onAvatarError(selectedMeta.avatar)"
        />
        <span v-else class="as-avatar ph">{{ selectedMeta.initial }}</span>
        <span class="as-text">
          <span class="as-title">{{ selectedMeta.title }}</span>
          <span v-if="selectedMeta.sub" class="as-sub">{{ selectedMeta.sub }}</span>
        </span>
      </template>
      <span v-else class="as-placeholder">{{ placeholder }}</span>
      <span class="as-caret">▾</span>
    </button>

    <Teleport to="body">
      <ul
        v-if="open"
        :id="panelId"
        class="as-panel"
        :style="panelStyle"
        role="listbox"
      >
        <li
          v-for="row in optionRows"
          :key="row.account.id"
          class="as-option"
          :class="{ selected: row.account.id === selected?.id }"
          role="option"
          :aria-selected="row.account.id === selected?.id"
          :title="row.meta.tooltip"
          @click="pick(row.account)"
        >
          <img
            v-if="avatarOk(row.meta.avatar)"
            class="as-avatar"
            :src="row.meta.avatar"
            alt=""
            @error="onAvatarError(row.meta.avatar)"
          />
          <span v-else class="as-avatar ph">{{ row.meta.initial }}</span>
          <span class="as-text">
            <span class="as-title">{{ row.meta.title }}</span>
            <span v-if="row.meta.sub" class="as-sub">{{ row.meta.sub }}</span>
          </span>
          <span v-if="row.account.id === selected?.id" class="as-check"><Icon name="check" :size="16" :stroke="2.25" /></span>
        </li>
      </ul>
    </Teleport>
  </div>
</template>

<style scoped>
.account-select {
  position: relative;
  min-width: 280px;
  width: 100%;
  max-width: 560px;
  flex: 1;
}

.as-trigger {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-height: 48px;
  padding: 6px 10px 6px 8px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  color: var(--text);
  text-align: left;
}

.as-trigger:hover:not(:disabled) {
  border-color: var(--border-strong);
  background: var(--row-hover);
}

.as-trigger:focus {
  outline: none;
  border-color: var(--accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 20%, transparent);
}

.as-trigger:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.account-select.open .as-trigger {
  border-color: var(--accent);
}

.as-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  object-fit: cover;
  background: var(--surface-2);
  flex-shrink: 0;
}

.as-avatar.ph {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 700;
  color: var(--accent);
  background: var(--accent-soft);
}

.as-text {
  min-width: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.as-title,
.as-sub,
.as-placeholder {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.as-title {
  font-size: 14.5px;
  font-weight: 600;
  line-height: 1.35;
}

.as-sub,
.as-placeholder {
  font-size: 13px;
  color: var(--muted);
  line-height: 1.35;
}

.as-caret {
  flex-shrink: 0;
  color: var(--muted);
  font-size: 13px;
  margin-left: 4px;
}

.as-panel {
  position: fixed;
  z-index: 80;
  list-style: none;
  margin: 0;
  padding: 6px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
  box-shadow: var(--shadow);
  max-height: min(360px, 50vh);
  overflow-y: auto;
}

.as-option {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 52px;
  padding: 8px 10px;
  border-radius: 8px;
  cursor: pointer;
}

.as-option:hover {
  background: var(--row-hover);
}

.as-option.selected {
  background: var(--accent-soft);
}

.as-check {
  flex-shrink: 0;
  display: inline-flex;
  color: var(--accent);
}
</style>
