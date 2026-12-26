import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import AccessView from '../../src/frontend/src/views/AccessView.vue'
import InspectorView from '../../src/frontend/src/views/InspectorView.vue'
import LabView from '../../src/frontend/src/views/LabView.vue'
import { toasts } from '../../src/frontend/src/clipboard'
import type { LabMeta, LabRecord } from '../../src/frontend/src/types'

const meta: LabMeta = {
  name: 'dingdong-pipeline-range',
  version: '0.1.0',
  base_url: 'http://127.0.0.1:18090',
  mcp_url: 'http://127.0.0.1:18090/mcp',
  notice: 'local only',
  uptime_seconds: 10,
  endpoints: [],
  scenarios: [
    { id: 's1', name: '对称加解密', summary: '', capabilities: [], endpoints: [], params: {}, steps: [], expected: [] },
    { id: 's3', name: 'RSA / SM2', summary: '', capabilities: [], endpoints: [], params: {}, steps: [], expected: [] },
  ],
  keys: {},
  limits: {
    max_body_bytes: 1048576,
    record_capacity: 200,
    log_capacity: 2000,
    default_send_timeout_ms: 10000,
    max_send_timeout_ms: 30000,
    max_redirect_hops: 6,
    max_wait_ms: 30000,
  },
}

function makeRecord(id: string, ok: boolean, scenario = 's1'): LabRecord {
  return {
    id,
    seq: Number(id.slice(-1)),
    timestamp: '2026-12-19T00:00:00.000Z',
    scenario,
    method: 'POST',
    path: '/api/lab/secret/settlement',
    query: '',
    host: '127.0.0.1:18090',
    request_headers: {},
    body_bytes: 32,
    body_sha256: 'a'.repeat(64),
    body_preview_hex: '00',
    validation: { ok, code: ok ? undefined : 'bad_padding', decrypted_text: ok ? '{"order_id":"A1"}' : undefined },
    status: ok ? 200 : 400,
    response_bytes: 10,
    response_body_sha256: 'b'.repeat(64),
  }
}

describe('views', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    toasts.splice(0, toasts.length)
  })

  it('AccessView renders MCP config, CLI commands and REST endpoints', () => {
    const wrapper = mount(AccessView, { props: { meta } })
    expect(wrapper.text()).toContain('http://127.0.0.1:18090/mcp')
    expect(wrapper.text()).toContain('"dingdong-pipeline-range"')
    expect(wrapper.findAll('.cli-item')).toHaveLength(7)
    expect(wrapper.findAll('.cli-extra-item')).toHaveLength(4)
    expect(wrapper.text()).toContain('doctor')
    expect(wrapper.text()).toContain('--cli-remote')
    expect(wrapper.findAll('.api-row').length).toBeGreaterThanOrEqual(8)
  })

  it('LabView 左侧导航点击后滚动到对应的场景卡片并高亮', async () => {
    vi.useFakeTimers()
    const originalScrollIntoView = HTMLElement.prototype.scrollIntoView
    const scrolledIds: string[] = []
    Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
      configurable: true,
      writable: true,
      value: vi.fn(function (this: HTMLElement) {
        scrolledIds.push(this.id)
      }),
    })
    const wrapper = mount(LabView, { props: { meta }, attachTo: document.body })
    try {
      expect(wrapper.find('#card-s1').exists()).toBe(true)
      expect(wrapper.find('#card-s3').exists()).toBe(true)
      expect(wrapper.find('#s1').exists()).toBe(false)

      await wrapper.findAll('.nav-item')[1].trigger('click')
      expect(scrolledIds).toEqual(['card-s3'])
      expect(wrapper.find('#card-s3').classes()).toContain('highlighted')
      expect(wrapper.find('#card-s1').classes()).not.toContain('highlighted')

      vi.advanceTimersByTime(1800)
      await wrapper.vm.$nextTick()
      expect(wrapper.find('#card-s3').classes()).not.toContain('highlighted')
    } finally {
      wrapper.unmount()
      if (originalScrollIntoView) {
        Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', {
          configurable: true,
          writable: true,
          value: originalScrollIntoView,
        })
      } else {
        delete (HTMLElement.prototype as { scrollIntoView?: unknown }).scrollIntoView
      }
      vi.useRealTimers()
    }
  })

  it('InspectorView filters records by search and status, resets, and opens detail modal', async () => {
    const records = [makeRecord('rec-000001', true), makeRecord('rec-000002', false, 's3')]
    const detail = { ...records[1], request_headers: { 'X-Test': '1' }, request_body_utf8: 'cipher', response_body_utf8: '{}' }
    const fetchMock = vi.fn().mockImplementation(async (url: string) => {
      if (url.startsWith('/api/lab/records/rec-000002')) {
        return new Response(JSON.stringify(detail), { headers: { 'Content-Type': 'application/json' } })
      }
      if (url === '/api/lab/records/reset') {
        return new Response(JSON.stringify({ ok: true, cleared: 2 }), { headers: { 'Content-Type': 'application/json' } })
      }
      return new Response(JSON.stringify({ records, count: 2, latest_seq: 2 }), { headers: { 'Content-Type': 'application/json' } })
    })
    vi.stubGlobal('fetch', fetchMock)

    const wrapper = mount(InspectorView, { props: { meta }, attachTo: document.body })
    await flushPromises()
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)

    await wrapper.find('input[type="search"]').setValue('rec-000002')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    await wrapper.find('.search-clear').trigger('click')
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)

    await wrapper.find('select[aria-label="按校验结论过滤"]').setValue('fail')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    await wrapper.find('select[aria-label="按校验结论过滤"]').setValue('')

    await wrapper.findAll('tbody tr')[1].trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('记录详情 · rec-000002')
    expect(document.body.textContent).toContain('bad_padding')

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    const resetBtn = wrapper.findAll('button').find((b: { text(): string }) => b.text().includes('重置记录'))!
    await resetBtn.trigger('click')
    await flushPromises()
    expect(fetchMock.mock.calls.some(([u]: any[]) => u === '/api/lab/records/reset')).toBe(true)
    expect(wrapper.findAll('tbody tr')).toHaveLength(0)
    wrapper.unmount()
  })
})
