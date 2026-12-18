<script setup lang="ts">
import { onMounted, ref } from 'vue'
import BaseModal from '../components/BaseModal.vue'
import CopyButton from '../components/CopyButton.vue'
import SegmentedControl from '../components/SegmentedControl.vue'
import AppIcon from '../components/AppIcon.vue'
import { api } from '../api'
import { downloadJSON } from '../clipboard'
import type { LabRecordDetail } from '../types'

const props = defineProps<{ id: string }>()
const emit = defineEmits<{ close: [] }>()

const detail = ref<LabRecordDetail | null>(null)
const error = ref('')
const reqMode = ref('utf8')
const respMode = ref('utf8')
const modes = [
  { value: 'utf8', label: 'UTF-8' },
  { value: 'hex', label: 'HEX' },
]

onMounted(async () => {
  try {
    detail.value = await api.record(props.id)
  } catch (e: any) {
    error.value = e.message || '加载记录详情失败'
  }
})

function headerEntries(h?: Record<string, string>) {
  return Object.entries(h || {}).sort(([a], [b]) => a.localeCompare(b))
}

function bodyOf(mode: string, utf8?: string, hex?: string): string {
  if (mode === 'hex') return hex || '(空)'
  return utf8 || '(空或非 UTF-8 文本，可切换 HEX 查看)'
}
</script>

<template>
  <BaseModal
    :title="`记录详情 · ${id}`"
    :subtitle="detail ? `${detail.method} ${detail.path}${detail.query ? '?' + detail.query : ''}` : '加载中…'"
    width="960px"
    @close="emit('close')"
  >
    <template #header-actions>
      <button v-if="detail" class="btn btn-sm" @click="downloadJSON(`${id}.json`, detail)">
        <AppIcon name="download" :size="13" />
        导出 JSON
      </button>
    </template>

    <p v-if="error" class="error-text">{{ error }}</p>
    <div v-else-if="!detail" class="loading-text">正在读取记录…</div>
    <div v-else class="detail-wrap">
      <div class="verdict" :class="detail.validation.ok ? 'verdict-ok' : 'verdict-fail'">
        <div class="verdict-line">
          <AppIcon :name="detail.validation.ok ? 'checkCircle' : 'alert'" :size="16" />
          <strong>{{ detail.validation.ok ? '校验通过' : `校验失败 [${detail.validation.code || detail.status}]` }}</strong>
          <span class="badge">HTTP {{ detail.status }}</span>
          <span class="badge mono">{{ detail.scenario.toUpperCase() }}</span>
          <span v-if="detail.validation.algorithm" class="badge mono">{{ detail.validation.algorithm }}</span>
          <span class="verdict-time mono">{{ new Date(detail.timestamp).toLocaleString() }}</span>
        </div>
        <p v-if="detail.validation.reason" class="verdict-reason">{{ detail.validation.reason }}</p>
      </div>

      <div v-if="detail.validation.decrypted_text" class="decrypted-box">
        <div class="decrypted-head">
          <span>服务端解出明文 / 目标明文</span>
          <CopyButton :text="detail.validation.decrypted_text" label="复制明文" />
        </div>
        <pre class="code-block">{{ detail.validation.decrypted_text }}</pre>
      </div>

      <div class="dual-pane">
        <section class="pane">
          <h3 class="pane-title"><AppIcon name="send" :size="14" /> 靶场收到的原始请求</h3>
          <div class="digest-line">
            <span class="text-muted">{{ detail.body_bytes }} B · SHA-256</span>
            <code class="break-all">{{ detail.body_sha256 }}</code>
            <CopyButton :text="detail.body_sha256" compact />
          </div>
          <div class="sub-head">
            <span>请求头（{{ headerEntries(detail.request_headers).length }}）</span>
          </div>
          <div class="header-table">
            <div v-for="[k, v] in headerEntries(detail.request_headers)" :key="k" class="header-row">
              <span class="h-key mono">{{ k }}</span>
              <code class="h-val break-all">{{ v }}</code>
            </div>
          </div>
          <div class="body-head">
            <span>请求体预览（截断上限 64 KiB）</span>
            <SegmentedControl v-model="reqMode" :options="modes" aria-label="请求体预览格式" />
          </div>
          <pre class="code-block body-preview">{{ bodyOf(reqMode, detail.request_body_utf8, detail.body_preview_hex) }}</pre>
        </section>

        <section class="pane">
          <h3 class="pane-title"><AppIcon name="inbox" :size="14" /> 靶场返回的响应</h3>
          <div class="digest-line">
            <span class="text-muted">{{ detail.response_bytes }} B · SHA-256</span>
            <code class="break-all">{{ detail.response_body_sha256 }}</code>
            <CopyButton :text="detail.response_body_sha256" compact />
          </div>
          <div class="sub-head">
            <span>响应头（{{ headerEntries(detail.response_headers).length }}）</span>
          </div>
          <div class="header-table">
            <div v-for="[k, v] in headerEntries(detail.response_headers)" :key="k" class="header-row">
              <span class="h-key mono">{{ k }}</span>
              <code class="h-val break-all">{{ v }}</code>
            </div>
          </div>
          <div class="body-head">
            <span>响应体预览</span>
            <SegmentedControl v-model="respMode" :options="modes" aria-label="响应体预览格式" />
          </div>
          <pre class="code-block body-preview">{{ bodyOf(respMode, detail.response_body_utf8, detail.response_preview_hex) }}</pre>
        </section>
      </div>
    </div>
  </BaseModal>
</template>

<style scoped>
.detail-wrap {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.verdict {
  padding: 10px 12px;
  border-radius: var(--radius-md);
  border: 1px solid;
}
.verdict-ok {
  background: var(--accent-wire-bg);
  border-color: var(--accent-wire-border);
  color: #065f46;
}
.verdict-fail {
  background: var(--danger-bg);
  border-color: var(--danger-border);
  color: #991b1b;
}
.verdict-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.verdict-time {
  margin-left: auto;
  font-size: 11px;
  opacity: 0.85;
}
.verdict-reason {
  margin: 6px 0 0;
  font-size: 12px;
}
.decrypted-box {
  border: 1px solid var(--accent-display-border);
  background: var(--accent-display-bg);
  border-radius: var(--radius-md);
  padding: 10px 12px;
}
.decrypted-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  font-weight: 600;
  color: #3730a3;
  margin-bottom: 6px;
}
.decrypted-box .code-block {
  background: #ffffff;
  max-height: 140px;
  overflow-y: auto;
}
.dual-pane {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}
.pane {
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  padding: 12px;
  background: var(--bg-subtle);
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.pane-title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  font-size: 13px;
  font-weight: 700;
}
.digest-line {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) 26px;
  align-items: center;
  gap: 6px;
  font-size: 11px;
}
.sub-head,
.body-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
}
.header-table {
  max-height: 150px;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: #ffffff;
}
.header-row {
  display: grid;
  grid-template-columns: 130px minmax(0, 1fr);
  gap: 8px;
  padding: 4px 8px;
  border-bottom: 1px solid var(--border);
  font-size: 11px;
}
.header-row:last-child {
  border-bottom: none;
}
.h-key {
  color: var(--text-muted);
  word-break: break-all;
}
.h-val {
  color: var(--text-primary);
}
.body-preview {
  min-height: 90px;
  max-height: 180px;
  overflow-y: auto;
  background: #ffffff;
}
.error-text {
  color: var(--danger);
}
.loading-text {
  color: var(--text-muted);
  text-align: center;
  padding: 40px;
}
@media (max-width: 760px) {
  .dual-pane {
    grid-template-columns: 1fr;
  }
}
</style>
