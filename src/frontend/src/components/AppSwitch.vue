<script setup lang="ts">
const props = defineProps<{ modelValue: boolean; label?: string }>()
const emit = defineEmits<{ 'update:modelValue': [boolean] }>()
</script>

<template>
  <label class="switch-row">
    <button
      type="button"
      role="switch"
      :aria-checked="modelValue"
      :aria-label="label || '开关'"
      class="switch-track"
      :class="{ on: modelValue }"
      @click="emit('update:modelValue', !modelValue)"
    >
      <span class="switch-thumb" />
    </button>
    <span v-if="label" class="switch-label" @click="emit('update:modelValue', !modelValue)">{{ label }}</span>
  </label>
</template>

<style scoped>
.switch-row {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  user-select: none;
}
.switch-track {
  position: relative;
  width: 36px;
  height: 20px;
  padding: 0;
  border: none;
  border-radius: 999px;
  background: #cbd5e1;
  transition: background 0.18s;
  flex-shrink: 0;
}
.switch-track.on {
  background: #10b981;
}
.switch-thumb {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: #ffffff;
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.25);
  transition: transform 0.18s;
}
.switch-track.on .switch-thumb {
  transform: translateX(16px);
}
.switch-label {
  font-size: 13px;
  color: var(--text-secondary);
}
</style>
