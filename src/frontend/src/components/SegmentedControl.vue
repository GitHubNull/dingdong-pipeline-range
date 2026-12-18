<script setup lang="ts">
defineProps<{ modelValue: string; options: { value: string; label: string }[]; ariaLabel?: string }>()
const emit = defineEmits<{ 'update:modelValue': [string] }>()
</script>

<template>
  <div class="segmented" role="radiogroup" :aria-label="ariaLabel || '选项'">
    <button
      v-for="opt in options"
      :key="opt.value"
      type="button"
      role="radio"
      :aria-checked="modelValue === opt.value"
      class="segment"
      :class="{ active: modelValue === opt.value }"
      @click="emit('update:modelValue', opt.value)"
    >
      {{ opt.label }}
    </button>
  </div>
</template>

<style scoped>
.segmented {
  display: inline-flex;
  padding: 2px;
  background: var(--bg-inset);
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  gap: 2px;
}
.segment {
  height: 24px;
  padding: 0 10px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-secondary);
  font-size: 12px;
  font-weight: 600;
  transition: background 0.15s, color 0.15s;
}
.segment:hover:not(.active) {
  color: var(--text-primary);
}
.segment.active,
.segment.active:hover {
  background: #10b981;
  color: #ffffff;
}
</style>
