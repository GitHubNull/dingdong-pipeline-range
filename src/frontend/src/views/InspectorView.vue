<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import AppSwitch from '../components/AppSwitch.vue'
import BaseModal from '../components/BaseModal.vue'
import EmptyState from '../components/EmptyState.vue'
import { api } from '../api'
import { pushToast } from '../clipboard'
import type { LabMeta, LabRecord } from '../types'
import RecordDetailModal from '../sections/RecordDetailModal.vue'

const props = defineProps<{ meta: LabMeta | null; initialScenario?: string; initialRecordId?: string }>()
const emit = defineEmits<{ clearInitial: [] }>()

const records = ref<LabRecord[]>([])
const loading = ref(false)
const loadError = ref('')
const scenario = ref(props.initialScenario || '')
const statusFilter = ref('')
const search = ref('')
const autoRefresh = ref(true)
const showInfo = ref(false)
const detailId = ref<string | null>(props.initialRecordId || null)
let timer: number | undefined

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    const res = await api.records({ scenario: scenario.value || undefined, limit: 200 })
    records.value = res.records
    loadError.value = ''
  } catch (e: any) {
    loadError.value = e.message || '加载记录失败'
    if (!silent) pushToast(loadError.value, 'error')
  } finally {
    loading.value = false
  }
}

async function resetRecords() {
  try {
    const res = await api.reset()
    records.value = []
    pushToast(`已清空 ${res.cleared} 条记录`, 'success')
  } catch (e: any) {
    pushToast(e.message || '重置失败', 'error')
  }
}

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return records.value.filter((r) => {
    if (statusFilter.value === 'ok' && !r.validation.ok) return false
    if (statusFilter.value === 'fail' && r.validation.ok) return false
    if (!q) return true
    return (
      r.id.toLowerCase().includes(q) ||
      r.path.toLowerCase().includes(q) ||
      r.body_sha256.toLowerCase().includes(q) ||
      (r.validation.decrypted_text || '').toLowerCase().includes(q)
    )
  })
})

function shortSha(sha: string) {
  return sha ? sha.slice(0, 12) + '…' : '—'
}

function fmtTime(ts: string) {
  const d = new Date(ts)
  return d.toLocaleTimeString('zh-CN', { hour12: false }) + '.' + String(d.getMilliseconds()).padStart(3, '0')
}

function statusClass(code: number) {
  if (code < 300) return 'badge-wire'
  if (code < 400) return 'badge-display'
  return 'badge-danger'
}

watch([scenario, autoRefresh], () => {
  load()
  window.clearInterval(timer)
  if (autoRefresh.value) timer = window.setInterval(() => load(true), 2500)
})

watch(
  () => props.initialRecordId,
  (id) => {
    if (id) detailId.value = id
  },
)
watch(
  () => props.initialScenario,
  (s) => {
    if (s !== undefined) scenario.value = s
  },
)

onMounted(() => {
  load()
  if (autoRefresh.value) timer = window.setInterval(() => load(true), 2500)
})
onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <section class="inspector card" aria-labelledby="inspector-title">
    <div class="insp-toolbar">
      <div class="toolbar-left">
        <div class="search-wrap insp-search">
          <AppIcon name="search" :size="14" class="search-icon" />
          <input v-model="search" class="input" type="search" placeholder="搜索记录 ID / 路径 / 摘要 / 明文…" aria-label="搜索记录" />
          <button v-if="search" class="icon-btn search-clear" aria-label="清除搜索" @click="search = ''">
            <AppIcon name="x" :size="13" />
          </button>
        </div>
        <select v-model="scenario" class="select" aria-label="按场景过滤">
          <option value="">全部场景</option>
          <option v-for="s in meta?.scenarios || []" :key="s.id" :value="s.id">{{ s.id.toUpperCase() }} · {{ s.name }}</option>
        </select>
        <select v-model="statusFilter" class="select" aria-label="按校验结论过滤">
          <option value="">全部结论</option>
          <option value="ok">仅校验通过</option>
          <option value="fail">仅校验失败</option>
        </select>
      </div>
      <div class="toolbar-right">
        <AppSwitch v-model="autoRefresh" label="自动刷新" />
        <button class="btn btn-sm" :disabled="loading" @click="load()">
          <AppIcon name="refresh" :size="13" />
          刷新
        </button>
        <button class="btn btn-sm" @click="resetRecords">
          <AppIcon name="trash" :size="13" />
          重置记录
        </button>
        <button class="icon-btn" aria-label="检查台使用说明" @click="showInfo = true">
          <AppIcon name="info" :size="16" />
        </button>
      </div>
    </div>

    <div class="table-wrap">
      <table v-if="filtered.length" class="record-table">
        <thead>
          <tr>
            <th>时间</th>
            <th>记录 ID</th>
            <th>场景</th>
            <th>方法 / 路径</th>
            <th>请求体摘要 / 字节</th>
            <th>校验结论</th>
            <th>状态</th>
            <th>响应摘要 / 字节</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in filtered" :key="r.id" tabindex="0" @click="detailId = r.id" @keydown.enter="detailId = r.id">
            <td class="mono nowrap">{{ fmtTime(r.timestamp) }}</td>
            <td class="mono nowrap">{{ r.id }}</td>
            <td><span class="badge mono">{{ r.scenario.toUpperCase() }}</span></td>
            <td class="path-cell">
              <span class="mono method-text">{{ r.method }}</span>
              <span class="mono break-all">{{ r.path }}<template v-if="r.query">?{{ r.query }}</template></span>
            </td>
            <td>
              <div class="mono sha-text" :title="r.body_sha256">{{ shortSha(r.body_sha256) }}</div>
              <div class="text-muted bytes-text">{{ r.body_bytes }} B</div>
            </td>
            <td>
              <span class="badge" :class="r.validation.ok ? 'badge-wire' : 'badge-danger'">
                <AppIcon :name="r.validation.ok ? 'check' : 'x'" :size="11" />
                {{ r.validation.ok ? '通过' : r.validation.code || '失败' }}
              </span>
              <div v-if="r.validation.decrypted_text" class="decrypt-snippet" :title="r.validation.decrypted_text">
                {{ r.validation.decrypted_text }}
              </div>
            </td>
            <td><span class="badge mono" :class="statusClass(r.status)">{{ r.status }}</span></td>
            <td>
              <div class="mono sha-text" :title="r.response_body_sha256">{{ shortSha(r.response_body_sha256) }}</div>
              <div class="text-muted bytes-text">{{ r.response_bytes }} B</div>
            </td>
            <td><AppIcon name="chevronRight" :size="14" class="text-muted" /></td>
          </tr>
        </tbody>
      </table>
      <EmptyState
        v-else
        icon="activity"
        title="暂无匹配的请求记录"
        hint="在实验台点击「发送样例请求」，或让叮咚代理 / MCP / CLI 向 /api/lab/* 发送流量，即可在此核对线上字节摘要与服务端解出的明文。"
      />
    </div>

    <footer class="insp-footer">
      <span v-if="loadError" class="error-text">刷新失败：{{ loadError }}</span>
      <span v-else>显示 {{ filtered.length }} / {{ records.length }} 条（环形缓冲容量 {{ meta?.limits.record_capacity ?? 200 }} 条，重启清空）</span>
      <span class="mono">诊断头 X-Lab-Record-Id / X-Lab-Request-Sha256 可与叮咚历史逐条对照</span>
    </footer>
  </section>

  <RecordDetailModal
    v-if="detailId"
    :id="detailId"
    @close="detailId = null; emit('clearInitial')"
  />

  <BaseModal v-if="showInfo" title="检查台使用说明" width="640px" @close="showInfo = false">
    <div class="info-content">
      <p><strong>1. 双轨核对：</strong>在叮咚代理中未修改报文直接放行时，检查台的 <code>body_sha256</code> 与叮咚发出的密文体 SHA-256 应完全一致；若经过展示链解密，历史显示明文，而检查台仍记录线上真实密文字节。</p>
      <p><strong>2. 改包验证：</strong>在叮咚拦截中修改明文并放行后，<code>validation.decrypted_text</code> 会显示靶场实际解出的新明文。</p>
      <p><strong>3. 失败放行（fail-open）：</strong>流水线节点失败时，靶场收到的字节应与未配置流水线时一致，且 S9 对照端点始终返回 200。</p>
      <p><strong>4. 定位记录：</strong>每条业务响应都带有 <code>X-Lab-Record-Id</code> 与 <code>X-Lab-Request-Sha256</code> 响应头，也可通过 MCP/CLI 的 <code>records</code> / <code>record</code> 工具读取同一份数据。</p>
    </div>
  </BaseModal>
</template>

<style scoped>
.inspector {
  height: calc(100vh - 108px);
  min-height: 480px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.insp-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
  flex-wrap: wrap;
}
.toolbar-left,
.toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.insp-search {
  width: 320px;
}
.table-wrap {
  flex: 1;
  min-height: 0;
  overflow: auto;
  display: flex;
  flex-direction: column;
}
.record-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.record-table thead {
  position: sticky;
  top: 0;
  z-index: 2;
  background: var(--bg-subtle);
}
.record-table th {
  text-align: left;
  font-weight: 600;
  color: var(--text-secondary);
  font-size: 11px;
  padding: 9px 10px;
  border-bottom: 1px solid var(--border);
  white-space: nowrap;
}
.record-table td {
  padding: 9px 10px;
  border-bottom: 1px solid var(--border);
  vertical-align: middle;
}
.record-table tbody tr {
  cursor: pointer;
  transition: background 0.12s;
}
.record-table tbody tr:hover {
  background: #f8faff;
}
.nowrap {
  white-space: nowrap;
}
.path-cell {
  max-width: 280px;
  min-width: 180px;
}
.method-text {
  font-weight: 700;
  color: var(--accent-wire);
  margin-right: 6px;
}
.sha-text {
  font-size: 11px;
  color: var(--text-primary);
}
.bytes-text {
  font-size: 11px;
}
.decrypt-snippet {
  margin-top: 3px;
  font-size: 11px;
  color: var(--accent-display);
  max-width: 220px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.insp-footer {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  padding: 8px 14px;
  border-top: 1px solid var(--border);
  background: var(--bg-subtle);
  font-size: 11px;
  color: var(--text-muted);
  flex-shrink: 0;
}
.info-content {
  font-size: 13px;
  color: var(--text-secondary);
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.info-content p {
  margin: 0;
}
.error-text {
  color: var(--danger);
  font-weight: 600;
}
@media (max-width: 760px) {
  .inspector {
    height: auto;
    min-height: 420px;
  }
  .insp-search {
    width: 100%;
  }
}
</style>
