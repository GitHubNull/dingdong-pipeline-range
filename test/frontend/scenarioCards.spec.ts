import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ScenarioCard from '../../src/frontend/src/sections/ScenarioCard.vue'
import { api } from '../../src/frontend/src/api'
import type { ScenarioMeta } from '../../src/frontend/src/types'

vi.mock('../../src/frontend/src/api', () => ({
  api: {
    sample: vi.fn(),
    sendSample: vi.fn(),
  },
}))

function scenario(id: string, name: string, endpoints: ScenarioMeta['endpoints']): ScenarioMeta {
  return {
    id,
    name,
    summary: '摘要',
    capabilities: [],
    endpoints,
    params: {},
    steps: [],
    expected: [],
  }
}

describe('S11–S13 场景卡片', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  it('s11 提供分支路由与文本模板变体并请求对应样例', async () => {
    const sampleMock = vi.mocked(api.sample)
    sampleMock.mockResolvedValue({
      scenario: 's11',
      variant: {},
      request: { method: 'POST', path: '/api/lab/flow/template', headers: {}, body: 'dd-template:flow-ok', body_encoding: 'text' },
      expected: {},
      plaintext: '',
      notes: '',
    })
    const wrapper = mount(ScenarioCard, {
      props: {
        scenario: scenario('s11', '分支路由与报文改写', [
          { method: 'POST', path: '/api/lab/flow/route', description: '' },
          { method: 'POST', path: '/api/lab/flow/template', description: '' },
        ]),
      },
    })
    expect(wrapper.text()).toContain('分支路由')
    expect(wrapper.text()).toContain('文本模板')
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(sampleMock).toHaveBeenCalledWith('s11', expect.objectContaining({ variant: 'template' }))
  })

  it('s12/s13 默认变体请求样例', async () => {
    const sampleMock = vi.mocked(api.sample)
    sampleMock.mockResolvedValue({
      scenario: 's12',
      variant: {},
      request: { method: 'POST', path: '/api/lab/seq/split-join', headers: {}, body: '["alpha","beta"]', body_encoding: 'text' },
      expected: {},
      plaintext: '',
      notes: '',
    })
    const wrapper = mount(ScenarioCard, {
      props: {
        scenario: scenario('s12', '序列与解析', [
          { method: 'POST', path: '/api/lab/seq/split-join', description: '' },
        ]),
      },
    })
    for (const label of ['数组往返', 'JSON', 'XML', 'YAML', 'CSV', 'HTML 提取']) {
      expect(wrapper.text()).toContain(label)
    }
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(sampleMock).toHaveBeenLastCalledWith('s12', { variant: 'split-join' })

    const jsonBtn = wrapper.findAll('button[role="radio"]').find((b) => b.text() === 'JSON')
    expect(jsonBtn).toBeTruthy()
    await jsonBtn!.trigger('click')
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(sampleMock).toHaveBeenLastCalledWith('s12', { variant: 'json' })

    const htmlBtn = wrapper.findAll('button[role="radio"]').find((b) => b.text() === 'HTML 提取')
    expect(htmlBtn).toBeTruthy()
    await htmlBtn!.trigger('click')
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(sampleMock).toHaveBeenLastCalledWith('s12', { variant: 'html' })

    const wrapper13 = mount(ScenarioCard, {
      props: {
        scenario: scenario('s13', '函数、网络与本地 IO', [
          { method: 'POST', path: '/api/lab/fn/echo', description: '' },
        ]),
      },
    })
    await wrapper13.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(sampleMock).toHaveBeenCalledWith('s13', expect.anything())
  })
})

describe('S14 混合信封与同端点对称→非对称卡片', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  it('s14 默认混合信封样例，切到同端点变体后带算法/编码/顺序选项', async () => {
    const sampleMock = vi.mocked(api.sample)
    sampleMock.mockResolvedValue({
      scenario: 's14',
      variant: {},
      request: { method: 'POST', path: '/api/lab/hybrid/envelope', headers: {}, body: 'cipher', body_encoding: 'text' },
      expected: { status: 200 },
      plaintext: '{"hello":"hybrid","n":1}',
      notes: '',
    })
    vi.mocked(api.sendSample).mockResolvedValue({ status: 200, record_id: 'r-s14', headers: {} } as any)

    const wrapper = mount(ScenarioCard, {
      props: {
        scenario: scenario('s14', '混合信封与同端点对称→非对称', [
          { method: 'POST', path: '/api/lab/hybrid/envelope', description: '' },
          { method: 'POST', path: '/api/lab/mixed/sym-asym', description: '' },
        ]),
      },
    })
    expect(wrapper.text()).toContain('混合信封')
    expect(wrapper.text()).toContain('同端点对称→非对称')
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(sampleMock).toHaveBeenLastCalledWith('s14', { variant: 'hybrid' })

    const mixedBtn = wrapper.findAll('button[role="radio"]').find((b) => b.text().includes('同端点'))
    expect(mixedBtn).toBeTruthy()
    await mixedBtn!.trigger('click')
    const algSelect = wrapper.find('select[aria-label="选择算法"]')
    expect(algSelect.exists()).toBe(true)
    await algSelect.setValue('sm2')
    expect(wrapper.find('select[aria-label="SM2 密文顺序"]').exists()).toBe(true)
    await wrapper.find('button.btn-primary').trigger('click')
    await flushPromises()
    expect(sampleMock).toHaveBeenLastCalledWith('s14', {
      variant: 'mixed',
      algorithm: 'sm2',
      encoding: 'base64',
      order: 'c1c3c2',
    })

    const keyBtn = wrapper.findAll('button').find((b) => b.text().includes('完整密钥材料'))
    expect(keyBtn).toBeTruthy()
    await keyBtn!.trigger('click')
    expect(wrapper.emitted('viewKeys')?.[0]?.[0]).toBe('rsa')
  })
})
