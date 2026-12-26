<script setup lang="ts">
import { computed } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import CopyButton from '../components/CopyButton.vue'
import { downloadJSON } from '../clipboard'
import type { LabMeta } from '../types'

const props = defineProps<{ meta: LabMeta | null }>()

const mcpUrl = computed(() => props.meta?.mcp_url || `${location.origin}/mcp`)
const baseUrl = computed(() => props.meta?.base_url || location.origin)

const mcpConfig = computed(() =>
  JSON.stringify(
    {
      mcpServers: {
        'dingdong-pipeline-range': {
          url: mcpUrl.value,
        },
      },
    },
    null,
    2,
  ),
)

const cliCommands = computed(() => [
  { name: 'info', desc: '读取场景、公开密钥与限额', cmd: `info --scenario s1` },
  { name: 'sample', desc: '生成合法密文样例与期望断言', cmd: `sample --scenario s1` },
  { name: 'send', desc: '发送请求（可经本机叮咚代理）', cmd: `send --method POST --path /api/lab/secret/settlement --header 'Content-Type: text/plain' --body '<密文>' --proxy http://127.0.0.1:8080` },
  { name: 'records', desc: '长轮询等待并读取检查台记录', cmd: `records --scenario s1 --wait-ms 5000` },
  { name: 'record', desc: '查看单条记录全量详情', cmd: `record rec-000001` },
  { name: 'logs', desc: '查看校验/解密失败原因与审计', cmd: `logs --scenario s1 --level warn` },
  { name: 'records_reset', desc: '测试前清空检查台记录', cmd: `records_reset` },
])

const controlCommands = computed(() => [
  { name: 'status', desc: '读取控制面版本、profile 与可用命令', cmd: `status` },
  { name: 'doctor', desc: '自检端点/token 来源、连通性与鉴权', cmd: `doctor` },
  { name: 'invoke', desc: '通用调用入口（--args JSON / @file / -）', cmd: `invoke sample --args '{"scenario":"s1"}'` },
  { name: 'token', desc: '离线生成 32 字节随机远程 token', cmd: `token` },
])

const restApis = [
  { method: 'GET', path: '/api/lab/health', desc: '存活探针与版本' },
  { method: 'GET', path: '/api/lab/meta', desc: '场景、密钥与限额元数据（同 info）' },
  { method: 'GET', path: '/api/lab/tools', desc: '7 个工具的 JSON Schema 列表' },
  { method: 'GET', path: '/api/lab/sample', desc: '生成样例（同 sample，供 Web 控制台使用）' },
  { method: 'GET', path: '/api/lab/records', desc: '记录列表（scenario / limit / since_id / wait_ms）' },
  { method: 'GET', path: '/api/lab/records/{id}', desc: '单条记录详情（同 record）' },
  { method: 'POST', path: '/api/lab/records/reset', desc: '清空记录（同 records_reset）' },
  { method: 'GET', path: '/cli/v1/status', desc: '控制面状态（受 --cli 开关与鉴权保护）' },
  { method: 'POST', path: '/cli/v1/invoke', desc: '控制面通用工具调用（受 --cli 开关与鉴权保护）' },
  { method: 'POST', path: '/mcp', desc: 'MCP Streamable HTTP（JSON-RPC 2.0，受控制面开关与鉴权保护）' },
]
</script>

<template>
  <div class="access-grid">
    <section class="card panel">
      <div class="panel-head">
        <AppIcon name="terminal" :size="18" />
        <div>
          <h2 class="panel-title">MCP 本机 HTTP 接入</h2>
          <p class="panel-sub">协议版本 2025-06-18 · JSON-RPC 2.0 over HTTP · dev 默认开启 / prod 默认关闭 · 回环免 token</p>
        </div>
      </div>
      <div class="field-row">
        <span class="field-label">MCP 端点</span>
        <code class="field-val mono break-all">{{ mcpUrl }}</code>
        <CopyButton :text="mcpUrl" compact />
      </div>
      <div class="sub-label-row">
        <span>客户端 mcp.json 配置</span>
        <CopyButton :text="mcpConfig" label="复制配置" />
      </div>
      <pre class="code-block">{{ mcpConfig }}</pre>
      <div class="notice-box">
        <AppIcon name="shield" :size="15" />
        <div>
          <strong>控制面开关与鉴权：</strong>开发构建（<code>go run</code> / <code>--cli auto</code>）默认开启；
          生产构建（Release / Docker）默认关闭，需显式加 <code>--cli on</code> 或 <code>DINGDONG_CLI=1</code>。
          非回环访问必须同时开启 <code>--cli-remote</code> 并配置去空白后长度 ≥16 的 token
          （<code>--cli-token</code> / <code>--cli-token-file</code> / <code>DINGDONG_CLI_TOKEN</code> / 配置文件
          <code>remoteToken</code>），请求头带 <code>Authorization: Bearer &lt;token&gt;</code>；
          任何携带 <code>Origin</code> 的浏览器请求一律返回 403。业务与 <code>/api/lab/*</code> 管理 REST 不受开关影响。
        </div>
      </div>
      <div class="notice-box">
        <AppIcon name="shield" :size="15" />
        <div>
          <strong>安全边界：</strong>不提供 stdio；<code>send</code> 仅允许靶场 <code>/api/lab/*</code> 路径，
          <code>proxy_url</code> 仅允许 <code>127.0.0.1</code> / <code>localhost</code> / <code>::1</code>；
          重定向最多 6 跳且每跳须落在靶场内；请求体 ≤ 1 MiB，超时 ≤ 30s；不提供文件读写或命令执行。
        </div>
      </div>
    </section>

    <section class="card panel">
      <div class="panel-head">
        <AppIcon name="code" :size="18" />
        <div>
          <h2 class="panel-title">CLI 调试工具（7 工具 + 控制面辅助子命令）</h2>
          <p class="panel-sub">默认输出机器可读 JSON · <code>--pretty</code> 摘要/缩进 · 失败 stderr 结构化错误 · 退出码 0/1/2/3/4</p>
        </div>
      </div>
      <div class="field-row">
        <span class="field-label">服务地址</span>
        <code class="field-val mono break-all">{{ baseUrl }}（--endpoint / DINGDONG_CLI_ENDPOINT，兼容 DINGDONG_LAB_ENDPOINT）</code>
        <CopyButton :text="baseUrl" compact />
      </div>
      <div class="notice-box">
        <AppIcon name="shield" :size="15" />
        <div>
          <strong>远程访问示例：</strong><code>dingdong-pipeline-range token</code> 生成 token →
          服务端 <code>serve --cli on --cli-remote --cli-token &lt;token&gt;</code>（或 <code>DINGDONG_CLI_TOKEN</code>）→
          客户端 <code>--token &lt;token&gt;</code> 或 <code>DINGDONG_CLI_TOKEN</code>。
          <strong>注意：</strong>Docker/生产构建默认关闭控制面，<code>0.0.0.0</code> 下需显式开启远程与 token；
          回环客户端自动免 token。
        </div>
      </div>
      <div class="cli-list">
        <div v-for="c in cliCommands" :key="c.name" class="cli-item">
          <div class="cli-meta">
            <span class="mono cli-name">{{ c.name }}</span>
            <span class="cli-desc">{{ c.desc }}</span>
          </div>
          <div class="cli-cmd-row">
            <code class="cli-cmd break-all">dingdong-pipeline-range {{ c.cmd }}</code>
            <CopyButton :text="`./dingdong-pipeline-range ${c.cmd}`" compact />
          </div>
        </div>
        <div v-for="c in controlCommands" :key="c.name" class="cli-extra-item">
          <div class="cli-meta">
            <span class="mono cli-name">{{ c.name }}</span>
            <span class="cli-desc">{{ c.desc }}</span>
          </div>
          <div class="cli-cmd-row">
            <code class="cli-cmd break-all">dingdong-pipeline-range {{ c.cmd }}</code>
            <CopyButton :text="`./dingdong-pipeline-range ${c.cmd}`" compact />
          </div>
        </div>
      </div>
    </section>

    <section class="card panel wide">
      <div class="panel-head">
        <AppIcon name="code" :size="18" />
        <div>
          <h2 class="panel-title">HTTP API 与元数据</h2>
          <p class="panel-sub">字段统一 snake_case · 与实验台、MCP、CLI 共用同一存储与校验逻辑</p>
        </div>
        <div class="head-actions">
          <CopyButton v-if="meta" :text="JSON.stringify(meta, null, 2)" label="复制 Meta JSON" />
          <button v-if="meta" class="btn btn-sm" @click="downloadJSON('lab-meta.json', meta)">
            <AppIcon name="download" :size="13" />
            下载
          </button>
        </div>
      </div>
      <div class="api-table">
        <div v-for="a in restApis" :key="a.method + a.path" class="api-row">
          <span class="badge mono" :class="a.method === 'GET' ? 'badge-display' : 'badge-wire'">{{ a.method }}</span>
          <code class="mono break-all">{{ a.path }}</code>
          <span class="text-secondary">{{ a.desc }}</span>
        </div>
      </div>
      <details class="raw-meta">
        <summary>查看当前运行时 /api/lab/meta 原始 JSON</summary>
        <pre class="code-block">{{ meta ? JSON.stringify(meta, null, 2) : '加载中…' }}</pre>
      </details>
    </section>
  </div>
</template>

<style scoped>
.access-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 18px;
  align-items: start;
}
.panel {
  padding: 18px 20px;
}
.panel.wide {
  grid-column: 1 / -1;
}
.panel-head {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  color: var(--accent-display);
  margin-bottom: 14px;
}
.panel-head > div:first-of-type {
  flex: 1;
}
.panel-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  color: var(--text-primary);
}
.panel-sub {
  margin: 2px 0 0;
  font-size: 12px;
  color: var(--text-muted);
}
.head-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}
.field-row {
  display: grid;
  grid-template-columns: 76px minmax(0, 1fr) 28px;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  margin-bottom: 12px;
  font-size: 12px;
}
.field-label {
  color: var(--text-muted);
}
.sub-label-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
  margin-bottom: 6px;
}
.notice-box {
  display: flex;
  gap: 8px;
  margin-top: 12px;
  padding: 10px 12px;
  background: var(--warning-bg);
  border: 1px solid var(--warning-border);
  border-radius: var(--radius-sm);
  color: #92400e;
  font-size: 12px;
  line-height: 1.6;
}
.cli-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.cli-item,
.cli-extra-item {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  padding: 8px 10px;
  background: var(--bg-subtle);
}
.cli-meta {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 4px;
}
.cli-name {
  font-size: 12px;
  font-weight: 700;
  color: var(--accent-display);
}
.cli-desc {
  font-size: 11px;
  color: var(--text-muted);
}
.cli-cmd-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 28px;
  gap: 8px;
  align-items: center;
}
.cli-cmd {
  font-size: 11.5px;
  color: var(--text-primary);
}
.api-table {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  overflow: hidden;
}
.api-row {
  display: grid;
  grid-template-columns: 64px 260px minmax(0, 1fr);
  gap: 10px;
  align-items: center;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  font-size: 12px;
}
.api-row:last-child {
  border-bottom: none;
}
.raw-meta {
  margin-top: 12px;
  font-size: 12px;
  color: var(--text-secondary);
}
.raw-meta summary {
  cursor: pointer;
  margin-bottom: 8px;
}
.raw-meta .code-block {
  max-height: 420px;
  overflow-y: auto;
}
@media (max-width: 900px) {
  .access-grid {
    grid-template-columns: 1fr;
  }
  .api-row {
    grid-template-columns: 56px minmax(0, 1fr);
  }
}
</style>
