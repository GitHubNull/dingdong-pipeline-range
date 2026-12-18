import { reactive } from 'vue'

export interface ToastItem {
  id: number
  kind: 'success' | 'error' | 'info'
  text: string
}

export const toasts = reactive<ToastItem[]>([])
let seq = 0

export function pushToast(text: string, kind: ToastItem['kind'] = 'success') {
  const id = ++seq
  toasts.push({ id, kind, text })
  window.setTimeout(() => {
    const idx = toasts.findIndex((t) => t.id === id)
    if (idx >= 0) toasts.splice(idx, 1)
  }, 2600)
}

export async function copyText(text: string, label = '已复制到剪贴板') {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
    } else {
      const ta = document.createElement('textarea')
      ta.value = text
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      ta.remove()
    }
    pushToast(label, 'success')
  } catch {
    pushToast('复制失败，请手动选择文本复制', 'error')
  }
}

export function downloadJSON(filename: string, data: unknown) {
  const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}
