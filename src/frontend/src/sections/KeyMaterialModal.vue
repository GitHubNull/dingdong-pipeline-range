<script setup lang="ts">
import BaseModal from '../components/BaseModal.vue'
import CopyButton from '../components/CopyButton.vue'
import AppIcon from '../components/AppIcon.vue'
import SegmentedControl from '../components/SegmentedControl.vue'
import { downloadJSON } from '../clipboard'
import { ref } from 'vue'

const props = defineProps<{ keys: Record<string, any>; initialTab?: string }>()
const emit = defineEmits<{ close: [] }>()
const tab = ref(props.initialTab || 'symmetric')

const tabs = [
  { value: 'symmetric', label: '对称与国密' },
  { value: 'rsa', label: 'RSA-2048' },
  { value: 'sm2', label: 'SM2' },
  { value: 'seeds', label: '种子与盐' },
]

function entries(obj: Record<string, unknown> | undefined) {
  return Object.entries(obj || {})
}

function fmt(v: unknown): string {
  return typeof v === 'string' ? v : JSON.stringify(v, null, 2)
}
</script>

<template>
  <BaseModal title="公开测试密钥材料" subtitle="测试专用、公开、非机密 · 随版本固定，重启不变 · 禁止用于真实业务" @close="emit('close')">
    <template #header-actions>
      <button class="btn btn-sm" @click="downloadJSON('dingdong-pipeline-range-keys.json', keys)">
        <AppIcon name="download" :size="13" />
        下载 JSON
      </button>
    </template>
    <div class="keys-toolbar">
      <SegmentedControl v-model="tab" :options="tabs" aria-label="密钥分类" />
      <p class="keys-notice">{{ keys.notice }}</p>
    </div>

    <div v-if="tab === 'symmetric'" class="key-groups">
      <section v-for="(group, alg) in keys.symmetric" :key="alg" class="key-group">
        <h3 class="group-title mono">{{ alg }}</h3>
        <div v-for="[k, v] in entries(group as Record<string, unknown>)" :key="k" class="key-row">
          <span class="key-name mono">{{ k }}</span>
          <code class="key-val break-all">{{ fmt(v) }}</code>
          <CopyButton :text="fmt(v)" compact />
        </div>
      </section>
    </div>

    <div v-else-if="tab === 'rsa'" class="key-groups">
      <section class="key-group">
        <div v-for="[k, v] in entries(keys.asym?.rsa)" :key="k" class="key-row">
          <span class="key-name mono">{{ k }}</span>
          <code class="key-val break-all">{{ fmt(v) }}</code>
          <CopyButton :text="fmt(v)" compact />
        </div>
      </section>
    </div>

    <div v-else-if="tab === 'sm2'" class="key-groups">
      <section class="key-group">
        <div v-for="[k, v] in entries(keys.asym?.sm2)" :key="k" class="key-row">
          <span class="key-name mono">{{ k }}</span>
          <code class="key-val break-all">{{ fmt(v) }}</code>
          <CopyButton :text="fmt(v)" compact />
        </div>
      </section>
    </div>

    <div v-else class="key-groups">
      <section class="key-group">
        <div v-for="[k, v] in entries(keys.seeds)" :key="k" class="key-row">
          <span class="key-name mono">{{ k }}</span>
          <code class="key-val break-all">{{ fmt(v) }}</code>
          <CopyButton :text="fmt(v)" compact />
        </div>
      </section>
    </div>
  </BaseModal>
</template>

<style scoped>
.keys-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}
.keys-notice {
  margin: 0;
  font-size: 12px;
  color: var(--warning);
}
.key-groups {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.key-group {
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  overflow: hidden;
}
.group-title {
  margin: 0;
  padding: 7px 12px;
  font-size: 12px;
  background: var(--bg-subtle);
  border-bottom: 1px solid var(--border);
  color: var(--text-secondary);
}
.key-row {
  display: grid;
  grid-template-columns: 170px minmax(0, 1fr) 28px;
  align-items: start;
  gap: 10px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
}
.key-row:last-child {
  border-bottom: none;
}
.key-name {
  font-size: 12px;
  color: var(--text-secondary);
  padding-top: 3px;
  word-break: break-all;
}
.key-val {
  font-size: 12px;
  color: var(--text-primary);
  background: var(--bg-subtle);
  padding: 3px 7px;
  border-radius: 4px;
  max-height: 120px;
  overflow-y: auto;
}
</style>
