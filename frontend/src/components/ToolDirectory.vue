<script setup>
import { onMounted, ref } from 'vue'
import Icon from './Icon.vue'
import { toolDescriptions } from '../utils/toolReader.js'
import '../toolReader.css'

defineProps({ items: Array, selected: String })
const emit = defineEmits(['choose', 'credit'])
const directory = ref(null)
const scroll = defineModel('scroll', { type: Number, default: 0 })
onMounted(() => {
  directory.value.scrollTop = scroll.value
  scroll.value = directory.value.scrollTop
})
</script>

<template>
  <section class="paper chapter insert folio left-page">
    <div class="paperhead"><h1>游戏工具</h1></div>
    <div ref="directory" class="guide" role="group" aria-label="游戏工具" @scroll="scroll = $event.currentTarget.scrollTop">
      <button v-for="item in items" :key="item.id" :data-tool="item.id" :aria-pressed="selected === item.id"
        aria-controls="tool-reader" @click="emit('choose', item.id)">
        <Icon :name="item.icon" />
        <span><strong>{{ item.label }}</strong><small v-if="toolDescriptions[item.id]">{{ toolDescriptions[item.id] }}</small></span>
        <Icon name="arrow-right" />
      </button>
    </div>
    <footer>
      <button class="credit" @click="emit('credit')">Galact</button>
      <button v-if="items.length > 6" @click="directory.scrollTop = scroll ? 0 : directory.scrollHeight">{{ scroll ? '常用工具 ↑' : '实验功能 ↓' }}</button>
      <small v-else>选择工具，右页查看</small>
    </footer>
  </section>
</template>
