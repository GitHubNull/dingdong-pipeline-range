import { ref } from 'vue'

export type Locale = 'zh' | 'en'

const stored = typeof localStorage !== 'undefined' ? localStorage.getItem('lab-locale') : null
export const locale = ref<Locale>(stored === 'en' ? 'en' : 'zh')

export function setLocale(l: Locale) {
  locale.value = l
  localStorage.setItem('lab-locale', l)
  document.documentElement.lang = l === 'zh' ? 'zh-CN' : 'en'
}

const dict = {
  zh: {
    lab: '实验台',
    inspector: '检查台',
    access: 'MCP / CLI 接入',
    meta: 'API 元数据',
    securityNotice: '仅限本机测试 · 所有测试密钥公开 · 禁止公网暴露',
    loopbackOnly: '本机回环',
    searchScenario: '搜索场景 / 能力标签…',
    sendSample: '发送样例请求',
    sendPlain: '发送明文对照',
    sending: '发送中…',
    viewRecords: '在检查台查看本场景记录',
    viewKeys: '查看 / 下载密钥材料',
    copy: '复制',
    copied: '已复制',
    close: '关闭',
    refresh: '刷新',
    reset: '重置记录',
    autoRefresh: '自动刷新',
    allScenarios: '全部场景',
    searchRecords: '搜索记录 ID / 路径 / 摘要…',
    emptyRecords: '暂无请求记录',
    emptyRecordsHint: '在实验台点击「发送样例请求」，或经叮咚代理 / MCP / CLI 发送流量后将实时出现在这里',
    detail: '请求详情',
    request: '请求',
    response: '响应',
    headers: '请求头 / 响应头',
    bodyPreview: '报文体预览',
    utf8: 'UTF-8',
    hex: 'HEX',
    validation: '校验结论',
    passed: '校验通过',
    failed: '校验失败',
    steps: '叮咚侧建议配置',
    expected: '你会看到什么',
    endpoints: '业务端点',
    params: '公开测试参数',
    capabilities: '覆盖能力',
    infoModalTitle: '实验台使用提示',
    download: '下载 JSON',
    noData: '无数据',
  },
  en: {
    lab: 'Lab',
    inspector: 'Inspector',
    access: 'MCP / CLI',
    meta: 'API Meta',
    securityNotice: 'Local testing only · All test keys are public · Do not expose to the Internet',
    loopbackOnly: 'Loopback',
    searchScenario: 'Search scenarios / tags…',
    sendSample: 'Send Sample',
    sendPlain: 'Send Plaintext Control',
    sending: 'Sending…',
    viewRecords: 'View scenario records',
    viewKeys: 'View / Download Keys',
    copy: 'Copy',
    copied: 'Copied',
    close: 'Close',
    refresh: 'Refresh',
    reset: 'Reset',
    autoRefresh: 'Auto-refresh',
    allScenarios: 'All scenarios',
    searchRecords: 'Search ID / path / digest…',
    emptyRecords: 'No requests recorded yet',
    emptyRecordsHint: 'Click "Send Sample" in the Lab, or send traffic via Dingdong proxy / MCP / CLI',
    detail: 'Record Detail',
    request: 'Request',
    response: 'Response',
    headers: 'Headers',
    bodyPreview: 'Body Preview',
    utf8: 'UTF-8',
    hex: 'Hex',
    validation: 'Validation',
    passed: 'Passed',
    failed: 'Failed',
    steps: 'Suggested Pipeline Setup',
    expected: 'Expected Behavior',
    endpoints: 'Endpoints',
    params: 'Public Parameters',
    capabilities: 'Capabilities',
    infoModalTitle: 'How to use the Lab',
    download: 'Download JSON',
    noData: 'No data',
  },
} as const

export type I18nKey = keyof typeof dict.zh

export function t(key: I18nKey): string {
  return dict[locale.value][key] ?? dict.zh[key]
}
