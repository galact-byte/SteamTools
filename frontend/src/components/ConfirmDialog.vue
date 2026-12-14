<script setup>
import JournalInsert from './JournalInsert.vue'

defineProps({
  open: { type: Boolean, default: false },
  title: { type: String, default: '请确认' },
  message: { type: String, default: '' },
  danger: { type: Boolean, default: false },
})
const emit = defineEmits(['confirm', 'cancel'])
</script>

<template>
  <JournalInsert v-if="open" :title="title" @close="emit('cancel')">
    <p class="confirm-message">{{ message }}</p>
    <template #actions>
      <button type="button" class="btn" autofocus @click="emit('cancel')">取消</button>
      <button type="button" class="btn" :class="danger ? 'danger' : 'primary'" @click="emit('confirm')">确认</button>
    </template>
  </JournalInsert>
</template>

<style scoped>
.confirm-message { white-space: pre-wrap; padding-block: 8px; }
</style>
