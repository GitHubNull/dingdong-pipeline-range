import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AppSwitch from '../../src/frontend/src/components/AppSwitch.vue'
import SegmentedControl from '../../src/frontend/src/components/SegmentedControl.vue'
import BaseModal from '../../src/frontend/src/components/BaseModal.vue'
import CopyButton from '../../src/frontend/src/components/CopyButton.vue'
import EmptyState from '../../src/frontend/src/components/EmptyState.vue'
import { toasts } from '../../src/frontend/src/clipboard'

describe('base components', () => {
  beforeEach(() => {
    toasts.splice(0, toasts.length)
  })

  it('AppSwitch toggles model value', async () => {
    const wrapper = mount(AppSwitch, { props: { modelValue: true, label: '自动刷新' } })
    expect(wrapper.text()).toContain('自动刷新')
    await wrapper.find('button').trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([false])
  })

  it('SegmentedControl emits selected option', async () => {
    const wrapper = mount(SegmentedControl, {
      props: {
        modelValue: 'utf8',
        options: [
          { value: 'utf8', label: 'UTF-8' },
          { value: 'hex', label: 'HEX' },
        ],
      },
    })
    await wrapper.findAll('button')[1].trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['hex'])
  })

  it('BaseModal closes on Escape and backdrop click, not inner click', async () => {
    const wrapper = mount(BaseModal, {
      props: { title: '详情' },
      slots: { default: '<p class="inner">内容</p>' },
      attachTo: document.body,
    })
    expect(document.body.textContent).toContain('内容')
    document.body.querySelector<HTMLElement>('.inner')!.click()
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('close')).toBeUndefined()
    document.body.querySelector<HTMLElement>('.modal-backdrop')!.click()
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('close')?.length).toBe(1)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(wrapper.emitted('close')?.length).toBe(2)
    wrapper.unmount()
  })

  it('CopyButton writes clipboard and pushes toast', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    Object.defineProperty(window, 'isSecureContext', { value: true, configurable: true })

    const wrapper = mount(CopyButton, { props: { text: '0123456789abcdef' } })
    await wrapper.find('button').trigger('click')
    await vi.waitFor(() => expect(writeText).toHaveBeenCalledWith('0123456789abcdef'))
    expect(toasts.length).toBe(1)
    expect(toasts[0].kind).toBe('success')
  })

  it('EmptyState renders centered title and hint', () => {
    const wrapper = mount(EmptyState, { props: { icon: 'activity', title: '暂无记录', hint: '去发送一条请求' } })
    expect(wrapper.text()).toContain('暂无记录')
    expect(wrapper.text()).toContain('去发送一条请求')
  })
})
