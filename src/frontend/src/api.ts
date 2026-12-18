import type { LabMeta, LabRecord, LabRecordDetail, SampleResponse, SendResponse } from './types'

export class ApiError extends Error {
  constructor(
    public code: string,
    message: string,
    public status: number,
  ) {
    super(message)
  }
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const resp = await fetch(url, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...(init?.headers || {}) },
  })
  const data = await resp.json().catch(() => ({}))
  if (!resp.ok || data?.ok === false) {
    const err = data?.error || {}
    throw new ApiError(err.code || `http_${resp.status}`, err.message || `HTTP ${resp.status}`, resp.status)
  }
  return data as T
}

export const api = {
  meta: () => request<LabMeta>('/api/lab/meta'),
  records: (params: { scenario?: string; limit?: number; since_id?: string } = {}) => {
    const q = new URLSearchParams()
    if (params.scenario) q.set('scenario', params.scenario)
    if (params.limit) q.set('limit', String(params.limit))
    if (params.since_id) q.set('since_id', params.since_id)
    const qs = q.toString()
    return request<{ records: LabRecord[]; count: number; latest_seq: number }>(`/api/lab/records${qs ? '?' + qs : ''}`)
  },
  record: (id: string) => request<LabRecordDetail>(`/api/lab/records/${encodeURIComponent(id)}`),
  reset: () => request<{ ok: boolean; cleared: number }>('/api/lab/records/reset', { method: 'POST', body: '{}' }),
  sample: (scenario: string, opts: Record<string, string> = {}) =>
    request<SampleResponse>('/mcp', {
      method: 'POST',
      body: JSON.stringify({
        jsonrpc: '2.0',
        id: Date.now(),
        method: 'tools/call',
        params: { name: 'sample', arguments: { scenario, ...opts } },
      }),
    }).then((r: any) => {
      if (r.error) throw new ApiError(`rpc_${r.error.code}`, r.error.message, 400)
      if (r.result?.isError) throw new ApiError(r.result.structuredContent?.error?.code || 'tool_error', r.result.structuredContent?.error?.message || 'sample failed', 400)
      return r.result.structuredContent as SampleResponse
    }),
  sendSample: async (sample: SampleResponse['request']): Promise<SendResponse> => {
    const q = new URLSearchParams(sample.query || {})
    const qs = q.toString()
    const resp = await fetch(`${sample.path}${qs ? '?' + qs : ''}`, {
      method: sample.method,
      headers: sample.headers,
      body: sample.body_encoding === 'base64' ? Uint8Array.from(atob(sample.body), (c) => c.charCodeAt(0)) : sample.body || undefined,
    })
    const buf = await resp.arrayBuffer()
    const bytes = new Uint8Array(buf)
    let body = ''
    let encoding: 'text' | 'base64' = 'text'
    const ct = resp.headers.get('Content-Type') || ''
    if (ct.startsWith('text/') || ct.includes('json') || ct.includes('form')) {
      body = new TextDecoder().decode(bytes)
    } else {
      encoding = 'base64'
      let bin = ''
      bytes.forEach((b) => (bin += String.fromCharCode(b)))
      body = btoa(bin)
    }
    const headers: Record<string, string> = {}
    resp.headers.forEach((v, k) => (headers[k] = v))
    return {
      status: resp.status,
      headers,
      body,
      body_encoding: encoding,
      record_id: resp.headers.get('X-Lab-Record-Id') || '',
      duration_ms: 0,
      hops: [],
    }
  },
}
