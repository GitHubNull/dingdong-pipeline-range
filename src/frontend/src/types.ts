export interface EndpointMeta {
  method: string
  path: string
  description: string
  query_params?: string[]
}

export interface ScenarioMeta {
  id: string
  name: string
  summary: string
  capabilities: string[]
  endpoints: EndpointMeta[]
  params: Record<string, unknown>
  steps: string[]
  expected: string[]
  sample_hint?: Record<string, unknown>
}

export interface LabMeta {
  name: string
  version: string
  base_url: string
  mcp_url: string
  notice: string
  uptime_seconds: number
  endpoints: EndpointMeta[]
  scenarios: ScenarioMeta[]
  keys: Record<string, any>
  limits: {
    max_body_bytes: number
    record_capacity: number
    log_capacity: number
    default_send_timeout_ms: number
    max_send_timeout_ms: number
    max_redirect_hops: number
    max_wait_ms: number
  }
}

export interface Validation {
  ok: boolean
  reason?: string
  code?: string
  algorithm?: string
  decrypted_text?: string
  body_sha256?: string
  extra?: Record<string, unknown>
}

export interface LabRecord {
  id: string
  seq: number
  timestamp: string
  scenario: string
  method: string
  path: string
  query: string
  host: string
  request_headers: Record<string, string>
  body_bytes: number
  body_sha256: string
  body_preview_hex: string
  validation: Validation
  status: number
  response_headers?: Record<string, string>
  response_bytes: number
  response_body_sha256: string
  response_preview_hex?: string
}

export interface LabRecordDetail extends LabRecord {
  request_body_base64?: string
  response_body_base64?: string
  request_body_utf8?: string
  response_body_utf8?: string
}

export interface SampleRequest {
  method: string
  path: string
  query?: Record<string, string>
  headers: Record<string, string>
  body: string
  body_encoding: 'text' | 'base64'
}

export interface SampleResponse {
  scenario: string
  variant: Record<string, unknown>
  request: SampleRequest
  expected: Record<string, unknown>
  plaintext: string
  notes: string
}

export interface SendResponse {
  status: number
  headers: Record<string, string>
  body: string
  body_encoding: 'text' | 'base64'
  record_id: string
  duration_ms: number
  hops: { status: number; location: string }[]
}
