import { beforeEach, describe, expect, it, vi } from 'vitest'
import { api } from '../../src/frontend/src/api'

function jsonResponse(data: unknown, status = 200, headers: Record<string, string> = {}) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json', ...headers },
  })
}

describe('api client', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  it('builds records query string only with provided filters', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ records: [], count: 0, latest_seq: 0 }))
    vi.stubGlobal('fetch', fetchMock)

    await api.records({ scenario: 's3', limit: 50 })
    expect(fetchMock.mock.calls[0][0]).toBe('/api/lab/records?scenario=s3&limit=50')

    await api.records()
    expect(fetchMock.mock.calls[1][0]).toBe('/api/lab/records')
  })

  it('encodes record id and sends POST reset', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ ok: true, cleared: 3 }))
    vi.stubGlobal('fetch', fetchMock)

    await api.reset()
    expect(fetchMock.mock.calls[0][0]).toBe('/api/lab/records/reset')
    expect(fetchMock.mock.calls[0][1].method).toBe('POST')

    await api.record('rec-000042')
    expect(fetchMock.mock.calls[1][0]).toBe('/api/lab/records/rec-000042')
  })

  it('throws structured ApiError on 4xx payloads', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ ok: false, error: { code: 'not_found', message: '记录不存在' } }, 404)))
    await expect(api.record('rec-999999')).rejects.toMatchObject({ code: 'not_found', status: 404, message: '记录不存在' })
  })

  it('calls sample management REST endpoint with query params', async () => {
    const sampleResp = { scenario: 's1', request: { method: 'POST', path: '/api/lab/secret/settlement' } }
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(sampleResp))
    vi.stubGlobal('fetch', fetchMock)

    const res = await api.sample('s1', { algorithm: 'AES-128-CBC' })
    expect(fetchMock.mock.calls[0][0]).toBe('/api/lab/sample?scenario=s1&algorithm=AES-128-CBC')
    expect(res.scenario).toBe('s1')
  })

  it('surfaces sample REST errors as structured ApiError', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ ok: false, error: { code: 'invalid_params', message: 'bad scenario' } }, 400)))
    await expect(api.sample('nope')).rejects.toMatchObject({ code: 'invalid_params', status: 400, message: 'bad scenario' })
  })

  it('decodes binary responses to base64 and reads diagnostic headers', async () => {
    const bytes = new Uint8Array([0x04, 0xff, 0x00, 0x7f])
    const resp = new Response(bytes, {
      status: 200,
      headers: { 'Content-Type': 'application/octet-stream', 'X-Lab-Record-Id': 'rec-000007' },
    })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(resp))

    const out = await api.sendSample({
      method: 'POST',
      path: '/api/lab/asym/sm2/decrypt',
      query: { order: 'c1c3c2' },
      headers: { 'Content-Type': 'text/plain' },
      body: 'aGVsbG8=',
      body_encoding: 'base64',
    })
    expect(out.status).toBe(200)
    expect(out.body_encoding).toBe('base64')
    expect(out.body).toBe(btoa(String.fromCharCode(4, 255, 0, 127)))
    expect(out.record_id).toBe('rec-000007')
    const [url, init] = (fetch as any).mock.calls[0]
    expect(url).toBe('/api/lab/asym/sm2/decrypt?order=c1c3c2')
    expect(Array.from(init.body)).toEqual([104, 101, 108, 108, 111])
  })
})
