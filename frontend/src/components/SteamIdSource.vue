<script setup>
import { watch } from 'vue'
import AccountSelect from './AccountSelect.vue'
import { validateSteamId64 } from '../utils/steamIdList.js'

const props = defineProps({
  accounts: { type: Array, default: () => [] },
  activeId: { type: String, default: '' },
  source: { type: String, default: 'account' },
  accountId: { type: String, default: '' },
  manualId: { type: String, default: '' },
})

const emit = defineEmits(['update:source', 'update:accountId', 'update:manualId'])

watch(() => props.accounts, (list) => {
  if (props.accountId && list.some(a => a.id === props.accountId)) return
  const id = props.activeId && list.some(a => a.id === props.activeId) ? props.activeId : (list[0]?.id || '')
  if (id) emit('update:accountId', id)
}, { immediate: true })

function steamId() {
  if (props.source === 'account') {
    return props.accounts.find(a => a.id === props.accountId)?.steamId || ''
  }
  return String(props.manualId || '').trim()
}

function validate() {
  if (props.source === 'account') {
    if (!steamId()) return '请选择已保存的账号'
    return ''
  }
  return validateSteamId64(steamId()).error || ''
}

defineExpose({ steamId, validate })
</script>

<template>
  <div class="sid-src">
    <div class="source">
      <label class="radio">
        <input :checked="source === 'account'" type="radio" @change="emit('update:source', 'account')" />
        选择已绑定账号
      </label>
      <label class="radio">
        <input :checked="source === 'manual'" type="radio" @change="emit('update:source', 'manual')" />
        手动输入 SteamID64
      </label>
    </div>
    <label>
      已保存账号
      <AccountSelect
        :model-value="accountId"
        :accounts="accounts"
        :disabled="source !== 'account'"
        placeholder="请先添加账号"
        @update:model-value="emit('update:accountId', $event)"
      />
    </label>
    <label>
      SteamID64
      <input
        :value="manualId"
        type="text"
        inputmode="numeric"
        maxlength="17"
        placeholder="17 位数字"
        :disabled="source !== 'manual'"
        @input="emit('update:manualId', $event.target.value)"
      />
    </label>
  </div>
</template>
