import { reactive } from 'vue'
import type { Line, Product } from './demo'

type Action = '开发' | '修复' | '发布'
const actions: Action[] = ['开发', '修复', '发布']
const namespace = 'tiyloop:preview:line:'
const keyFor = (product: Product, line: Line) => namespace + product.name + '/' + line.code
const here = reactive(new Map<string, Action>())
const other = reactive(new Map<string, string>())
const channel = typeof BroadcastChannel !== 'undefined' && navigator.locks ? new BroadcastChannel(namespace) : null
export const supportsLineLock = !!channel

// Only availability and the action name are shared by preview windows.
// A shared lock notifies us when the writer exits, even if its tab closes.
function observe(key: string, action: string) {
  if (other.has(key)) {
    if (action) other.set(key, action)
    return
  }
  other.set(key, action || '操作')
  void navigator.locks.request(key, { mode: 'shared' }, () => { other.delete(key) })
}

if (channel) {
  channel.onmessage = ({ data }) => {
    if (data === 'opened') {
      here.forEach((action, key) => channel.postMessage({ key, action }))
    } else if (typeof data?.key === 'string' && data.key.startsWith(namespace) && actions.includes(data.action)) {
      observe(data.key, data.action)
    }
  }
  channel.postMessage('opened')
}

export function lineActivity(product: Product, line: Line) {
  if (!channel) return '请使用支持维护线锁的浏览器'
  const key = keyFor(product, line)
  if (here.has(key)) return '本窗口正在' + here.get(key)
  return other.has(key) ? '另一窗口正在' + other.get(key) : ''
}

// Hints are advisory. The browser arbitrates simultaneous clicks before any write.
export async function writeLine(product: Product, line: Line, action: Action, run: () => Promise<void>) {
  if (!channel || !product.lines.includes(line) || lineActivity(product, line)) return false
  const key = keyFor(product, line)
  here.set(key, action)
  try {
    return await navigator.locks.request(key, { ifAvailable: true }, async lock => {
      if (!lock) {
        observe(key, '')
        return false
      }
      channel.postMessage({ key, action })
      await run()
      return true
    })
  } finally {
    here.delete(key)
  }
}

export const delay = (ms: number) => new Promise<void>(done => window.setTimeout(done, ms))
