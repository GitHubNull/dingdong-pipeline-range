<script setup lang="ts">
import { ref } from 'vue'
import AppIcon from './AppIcon.vue'
import { copyText } from '../clipboard'

const props = withDefaults(defineProps<{ text: string; label?: string; compact?: boolean }>(), {
  label: '复制',
  compact: false,
})
const done = ref(false)

async function onCopy() {
  await copyText(props.text)
  done.value = true
  window.setTimeout(() => (done.value = false), 1600)
}
</script>

<template>
  <button
    type="button"
    class="btn btn-sm copy-btn"
    :class="{ 'copy-compact': compact }"
    :aria-label="label"
    @click.stop="onCopy"
  >
    <AppIcon :name="done ? 'check' : 'copy'" :size="13" />
    <span v-if="!compact">{{ done ? '已复制' : label }}</span>
  </button>
</template>

<style scoped>
.copy-btn {
  color: var(--text-secondary);
  flex-shrink: 0;
}
.copy-compact {
  width: 26px;
  padding: 0;
}
</style>
