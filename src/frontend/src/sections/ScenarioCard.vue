<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import CopyButton from '../components/CopyButton.vue'
import SegmentedControl from '../components/SegmentedControl.vue'
import { api } from '../api'
import { pushToast } from '../clipboard'
import type { SampleResponse, ScenarioMeta, SendResponse } from '../types'

const props = defineProps<{ scenario: ScenarioMeta; highlighted?: boolean }>()
const emit = defineEmits<{ viewRecords: [string]; openRecord: [string]; viewKeys: [string] }>()

const variant = ref(defaultVariant(props.scenario.id))
const algorithm = ref(props.scenario.id === 's3' ? 'rsa-pkcs1' : 'aes-128-cbc')
const encoding = ref('base64')
const order = ref('c1c3c2')
const loading = ref(false)
const showSample = ref(false)
const lastSample = ref<SampleResponse | null>(null)
const lastResult = ref<SendResponse | null>(null)

function defaultVariant(id: string): string {
  const map: Record<string, string> = {
    s1: '', s4: 'display', s5: 'base64', s6: 'json', s7: 'json', s8: 'sign', s9: 'plain', s10: 'whoami',
  }
  return map[id] ?? ''
}

const variantOptions = computed(() => {
  switch (props.scenario.id) {
    case 's1':
      return [{ value: '', label: '合法密文请求' }, { value: 'plain', label: '明文对照 (400)' }]
    case 's4':
      return [{ value: 'display', label: '摘要对照' }, { value: 'binary', label: '二进制体' }, { value: 'derived', label: '派生密钥' }]
    case 's5':
      return [
        ...['base64', 'base64url', 'hex', 'url', 'html', 'unicode', 'gzip', 'zlib', 'deflate', 'brotli', 'zstd'].map((c) => ({ value: c, label: c })),
        { value: 'layered', label: '三层封装' },
      ]
    case 's6':
      return [{ value: 'json', label: 'JSON' }, { value: 'form', label: 'Form' }, { value: 'header', label: 'Header' }, { value: 'query', label: 'URL Query' }]
    case 's7':
      return [{ value: 'json', label: 'JSON' }, { value: 'form', label: 'Form' }, { value: 'query', label: 'Query' }, { value: 'body', label: 'Body 正则' }, { value: 'fragmented', label: '碎片模板' }]
    case 's8':
      return [{ value: 'sign', label: '自定义签名' }, { value: 'obfuscate', label: 'XOR 混淆' }, { value: 'setvar', label: 'setVars 联动' }]
    case 's9':
      return [
        { value: 'plain', label: '明文对照' }, { value: 'bad-cipher', label: '坏 Base64' },
        { value: 'wrong-key', label: '错 Key' }, { value: 'no-key', label: '缺 Key' }, { value: 'wrong-iv', label: '错 IV' },
      ]
    case 's10':
      return [{ value: 'whoami', label: 'Whoami 观测' }, { value: 'redirect', label: '重定向链' }]
    default:
      return []
  }
})

const algOptions = computed(() => {
  if (props.scenario.id === 's2') return ['aes-128-cbc', 'aes-192-cbc', 'aes-256-cbc', 'aes-128-gcm', 'aes-256-gcm', 'sm4-ecb', 'sm4-cbc']
  if (props.scenario.id === 's3') return ['rsa-pkcs1', 'rsa-oaep-sha1', 'rsa-oaep-sha256', 'sm2']
  return []
})

function sampleOpts(): Record<string, string> {
  const opts: Record<string, string> = {}
  if (algOptions.value.length) {
    opts.algorithm = algorithm.value
    opts.encoding = encoding.value
    if (props.scenario.id === 's3') opts.order = order.value
  } else if (variantOptions.value.length) {
    if (props.scenario.id === 's5') {
      if (variant.value === 'layered') opts.variant = 'layered'
      else opts.codec = variant.value
    } else if (variant.value) {
      opts.variant = variant.value
    }
  }
  return opts
}

async function previewSample() {
  try {
    lastSample.value = await api.sample(props.scenario.id, sampleOpts())
    lastResult.value = null
    showSample.value = true
  } catch (e: any) {
    pushToast(e.message || '生成样例失败', 'error')
  }
}

async function send() {
  loading.value = true
  try {
    const sample = await api.sample(props.scenario.id, sampleOpts())
    lastSample.value = sample
    const res = await api.sendSample(sample.request)
    lastResult.value = res
    const expectedStatus = Number(sample.expected.status ?? 200)
    if (res.status === expectedStatus) {
      pushToast(`已发送并记录 ${res.record_id}（HTTP ${res.status}，符合预期）`, 'success')
    } else {
      pushToast(`已发送 ${res.record_id}：HTTP ${res.status}（预期 ${expectedStatus}，若经叮咚代理请检查流水线配置）`, 'info')
    }
  } catch (e: any) {
    pushToast(e.message || '发送失败', 'error')
  } finally {
    loading.value = false
  }
}

function fmtParam(v: unknown): string {
  return typeof v === 'string' ? v : JSON.stringify(v)
}

const statusMatches = computed(() => {
  if (!lastResult.value || !lastSample.value) return false
  return lastResult.value.status === Number(lastSample.value.expected.status ?? 200)
})
</script>

<template>
  <article :id="`card-${scenario.id}`" class="scenario-card card" :class="{ highlighted }">
    <header class="sc-head">
      <div class="sc-title-row">
        <span class="sc-num mono">{{ scenario.id.toUpperCase() }}</span>
        <h2 class="sc-title">{{ scenario.name }}</h2>
      </div>
      <p class="sc-summary">{{ scenario.summary }}</p>
      <div class="sc-tags">
        <span v-for="cap in scenario.capabilities" :key="cap" class="badge">{{ cap }}</span>
      </div>
    </header>

    <div class="sc-section">
      <h3 class="sc-subtitle"><AppIcon name="layers" :size="14" /> 业务端点</h3>
      <div class="endpoint-list">
        <div v-for="ep in scenario.endpoints" :key="ep.method + ep.path" class="endpoint-row">
          <span class="method-pill mono" :class="ep.method.toLowerCase()">{{ ep.method }}</span>
          <code class="endpoint-path break-all">{{ ep.path }}</code>
          <span class="endpoint-desc">{{ ep.description }}<template v-if="ep.query_params?.length">（{{ ep.query_params.join(', ') }}）</template></span>
        </div>
      </div>
    </div>

    <div class="sc-section">
      <div class="sc-section-head">
        <h3 class="sc-subtitle"><AppIcon name="key" :size="14" /> 公开测试参数</h3>
        <button class="btn btn-sm" @click="emit('viewKeys', scenario.id === 's3' ? 'rsa' : 'symmetric')">
          <AppIcon name="lock" :size="13" />
          完整密钥材料
        </button>
      </div>
      <div class="param-grid">
        <div v-for="(val, key) in scenario.params" :key="key" class="param-item">
          <span class="param-key mono">{{ key }}</span>
          <code class="param-val break-all">{{ fmtParam(val) }}</code>
          <CopyButton :text="fmtParam(val)" compact />
        </div>
      </div>
    </div>

    <div class="sc-send-panel">
      <div class="send-controls">
        <SegmentedControl v-if="variantOptions.length" v-model="variant" :options="variantOptions" :aria-label="`${scenario.id} 变体`" class="variant-seg" />
        <div v-if="algOptions.length" class="alg-controls">
          <select v-model="algorithm" class="select" aria-label="选择算法">
            <option v-for="a in algOptions" :key="a" :value="a">{{ a }}</option>
          </select>
          <select v-model="encoding" class="select" aria-label="载荷编码">
            <option value="base64">base64</option>
            <option value="hex">hex</option>
          </select>
          <select v-if="scenario.id === 's3' && algorithm === 'sm2'" v-model="order" class="select" aria-label="SM2 密文顺序">
            <option value="c1c3c2">c1c3c2</option>
            <option value="c1c2c3">c1c2c3</option>
          </select>
        </div>
        <div class="send-actions">
          <button class="btn btn-primary" :disabled="loading" @click="send">
            <AppIcon name="send" :size="14" />
            {{ loading ? '发送中…' : '发送样例请求' }}
          </button>
          <button class="btn" :disabled="loading" @click="previewSample">
            <AppIcon name="eye" :size="14" />
            预览样例
          </button>
          <button class="btn btn-ghost-link" @click="emit('viewRecords', scenario.id)">
            <AppIcon name="activity" :size="14" />
            检查台记录
          </button>
        </div>
      </div>

      <div v-if="showSample && lastSample" class="sample-preview">
        <div class="preview-row">
          <span class="preview-label">样例明文</span>
          <code class="code-block min-w-0">{{ lastSample.plaintext || '(空体 / 见说明)' }}</code>
          <CopyButton :text="lastSample.plaintext" compact />
        </div>
        <div class="preview-row">
          <span class="preview-label">线上载荷</span>
          <code class="code-block min-w-0">{{ lastSample.request.body || '(无请求体)' }}</code>
          <CopyButton :text="lastSample.request.body" compact />
        </div>
        <p class="preview-notes">{{ lastSample.notes }}</p>
      </div>

      <div v-if="lastResult && lastSample" class="send-result" :class="statusMatches ? 'result-ok' : 'result-warn'">
        <div class="result-head">
          <AppIcon :name="statusMatches ? 'checkCircle' : 'alert'" :size="16" />
          <strong>HTTP {{ lastResult.status }}</strong>
          <span>{{ statusMatches ? '符合预期' : `非预期状态（期望 ${lastSample.expected.status}）` }}</span>
          <span class="mono">记录 {{ lastResult.record_id || '未返回' }}</span>
          <button v-if="lastResult.record_id" class="btn btn-sm" @click="emit('openRecord', lastResult.record_id)">
            查看检查台详情
            <AppIcon name="arrowRight" :size="12" />
          </button>
        </div>
        <div v-if="lastSample.expected.wire_body_sha256" class="result-sha mono break-all">
          线上请求体 SHA-256：<br />{{ lastResult.headers['x-lab-request-sha256'] }}
          <span v-if="lastResult.headers['x-lab-request-sha256'] === lastSample.expected.wire_body_sha256" class="badge badge-wire">与发出字节一致</span>
        </div>
      </div>
    </div>

    <div class="sc-bottom">
      <section class="sc-steps">
        <h3 class="sc-subtitle"><AppIcon name="code" :size="14" /> 叮咚侧建议配置</h3>
        <ol class="step-list">
          <li v-for="(step, i) in scenario.steps" :key="i">{{ step }}</li>
        </ol>
      </section>
      <section class="sc-expected">
        <h3 class="sc-subtitle"><AppIcon name="checkCircle" :size="14" /> 你会看到什么</h3>
        <ul class="expected-list">
          <li v-for="(exp, i) in scenario.expected" :key="i">{{ exp }}</li>
        </ul>
      </section>
    </div>
  </article>
</template>

<style scoped>
.scenario-card {
  scroll-margin-top: 76px;
  overflow: hidden;
  transition: box-shadow 0.25s, border-color 0.25s;
}
.scenario-card.highlighted {
  border-color: var(--accent-display);
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.14);
}
.sc-head {
  padding: 18px 22px 14px;
  border-bottom: 1px solid var(--border);
}
.sc-title-row {
  display: flex;
  align-items: center;
  gap: 10px;
}
.sc-num {
  font-size: 12px;
  font-weight: 800;
  padding: 3px 8px;
  border-radius: 6px;
  background: var(--brand-dark);
  color: #ffffff;
  letter-spacing: 0.03em;
}
.sc-title {
  margin: 0;
  font-size: 17px;
  font-weight: 700;
}
.sc-summary {
  margin: 8px 0 10px;
  color: var(--text-secondary);
  font-size: 13px;
}
.sc-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.sc-section {
  padding: 14px 22px;
  border-bottom: 1px solid var(--border);
}
.sc-section-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}
.sc-subtitle {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 10px;
  font-size: 13px;
  font-weight: 700;
  color: var(--text-primary);
}
.sc-section-head .sc-subtitle {
  margin: 0;
}
.endpoint-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.endpoint-row {
  display: grid;
  grid-template-columns: 52px minmax(200px, 1.1fr) minmax(0, 1.4fr);
  gap: 10px;
  align-items: center;
  padding: 7px 10px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}
.method-pill {
  font-size: 11px;
  font-weight: 700;
  text-align: center;
  padding: 2px 0;
  border-radius: 4px;
  background: var(--accent-wire-bg);
  color: #047857;
  border: 1px solid var(--accent-wire-border);
}
.method-pill.get {
  background: var(--accent-display-bg);
  color: #4338ca;
  border-color: var(--accent-display-border);
}
.endpoint-path {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-primary);
}
.endpoint-desc {
  font-size: 12px;
  color: var(--text-secondary);
}
.param-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 14px;
}
.param-item {
  display: grid;
  grid-template-columns: 130px minmax(0, 1fr) 28px;
  align-items: center;
  gap: 8px;
  padding: 5px 8px;
  border-radius: var(--radius-sm);
  background: var(--bg-subtle);
  border: 1px solid var(--border);
}
.param-key {
  font-size: 11px;
  color: var(--text-muted);
}
.param-val {
  font-size: 12px;
  color: var(--text-primary);
}
.sc-send-panel {
  padding: 14px 22px;
  background: #fbfcfe;
  border-bottom: 1px solid var(--border);
}
.send-controls {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.variant-seg {
  align-self: flex-start;
  max-width: 100%;
  overflow-x: auto;
  flex-wrap: wrap;
}
.alg-controls {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.send-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.btn-ghost-link {
  border-color: transparent;
  background: transparent;
  color: var(--accent-display);
  margin-left: auto;
}
.btn-ghost-link:hover:not(:disabled) {
  background: var(--accent-display-bg);
  border-color: var(--accent-display-border);
}
.sample-preview {
  margin-top: 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.preview-row {
  display: grid;
  grid-template-columns: 64px minmax(0, 1fr) 28px;
  align-items: start;
  gap: 8px;
}
.preview-label {
  font-size: 12px;
  color: var(--text-muted);
  padding-top: 9px;
}
.preview-notes {
  margin: 0;
  font-size: 12px;
  color: var(--text-secondary);
}
.send-result {
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: var(--radius-md);
  border: 1px solid;
  font-size: 12px;
}
.result-ok {
  background: var(--accent-wire-bg);
  border-color: var(--accent-wire-border);
  color: #065f46;
}
.result-warn {
  background: var(--warning-bg);
  border-color: var(--warning-border);
  color: #92400e;
}
.result-head {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.result-head .btn {
  margin-left: auto;
}
.result-sha {
  margin-top: 6px;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.sc-bottom {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  padding: 16px 22px 18px;
}
.step-list,
.expected-list {
  margin: 0;
  padding-left: 18px;
  font-size: 12.5px;
  color: var(--text-secondary);
  display: flex;
  flex-direction: column;
  gap: 6px;
}
@media (max-width: 980px) {
  .param-grid,
  .sc-bottom {
    grid-template-columns: 1fr;
  }
  .endpoint-row {
    grid-template-columns: 52px minmax(0, 1fr);
  }
  .endpoint-desc {
    grid-column: 2;
  }
}
</style>
