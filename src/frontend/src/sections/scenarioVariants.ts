export interface VariantOption {
  value: string
  label: string
}

export interface SampleState {
  variant: string
  algorithm: string
  encoding: string
  order: string
}

export function defaultVariant(id: string): string {
  const map: Record<string, string> = {
    s1: '', s4: 'display', s5: 'base64', s6: 'json', s7: 'json', s8: 'sign', s9: 'plain', s10: 'whoami',
    s11: 'template', s12: 'split-join', s13: '', s14: 'hybrid',
  }
  return map[id] ?? ''
}

export function buildVariantOptions(id: string): VariantOption[] {
  switch (id) {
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
    case 's11':
      return [{ value: 'route', label: '分支路由' }, { value: 'template', label: '文本模板' }]
    case 's12':
      return [
        { value: 'split-join', label: '数组往返' }, { value: 'json', label: 'JSON' },
        { value: 'xml', label: 'XML' }, { value: 'yaml', label: 'YAML' },
        { value: 'csv', label: 'CSV' }, { value: 'html', label: 'HTML 提取' },
      ]
    case 's14':
      return [{ value: 'hybrid', label: '混合信封' }, { value: 'mixed', label: '同端点对称→非对称' }]
    default:
      return []
  }
}

export function buildAlgOptions(id: string, variant: string): string[] {
  if (id === 's2') return ['aes-128-cbc', 'aes-192-cbc', 'aes-256-cbc', 'aes-128-gcm', 'aes-256-gcm', 'sm4-ecb', 'sm4-cbc']
  if (id === 's3') return ['rsa-pkcs1', 'rsa-oaep-sha1', 'rsa-oaep-sha256', 'sm2']
  if (id === 's14' && variant === 'mixed') return ['rsa-pkcs1', 'rsa-oaep-sha1', 'rsa-oaep-sha256', 'sm2']
  return []
}

export function buildSampleOpts(id: string, state: SampleState): Record<string, string> {
  const opts: Record<string, string> = {}
  const algOptions = buildAlgOptions(id, state.variant)
  const variantOptions = buildVariantOptions(id)
  if (id === 's14') {
    opts.variant = state.variant
    if (state.variant === 'mixed') {
      opts.algorithm = state.algorithm
      opts.encoding = state.encoding
      opts.order = state.order
    }
    return opts
  }
  if (algOptions.length) {
    opts.algorithm = state.algorithm
    opts.encoding = state.encoding
    if (id === 's3') opts.order = state.order
  } else if (variantOptions.length) {
    if (id === 's5') {
      if (state.variant === 'layered') opts.variant = 'layered'
      else opts.codec = state.variant
    } else if (state.variant) {
      opts.variant = state.variant
    }
  }
  return opts
}
