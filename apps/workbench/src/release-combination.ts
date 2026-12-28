import { toRaw } from 'vue'
import type { Line, Product, Release } from './demo'
import { currentRelease } from './maintenance'
import { taskRef } from './task-ref'

export function baseline(product: Product, line: Line) {
  return currentRelease(product, line)?.version ?? line.base
}

export type AcceptedChange = Required<Release['changes'][number]>

// Fixed task IDs in the shop preview, never inferred from request text.
const detail = 15
const download = 16
const compact = 17
const rounding = 18
let sequence = 0

export function combine(product: Product, line: Line, changes: AcceptedChange[]) {
  // Samples 15–18 are in dependency order. Include prior patches when checking the baseline.
  const prior = product.releases.filter(r => r.version.startsWith(line.code + '.'))
    .flatMap(r => r.changes)
  const items = changes.map(change => ({ ...change, ...taskRef(change.taskId) }))
  const included = new Set([...prior, ...items].map(c => c.taskId))
  if (included.has(download) && !included.has(detail)) return '导出折扣明细需要先选「小票逐项显示折扣」。'
  if (included.has(detail) && included.has(compact)) return '「小票逐项显示折扣」与「小票仅显示折扣合计」冲突，不能同时使用。'

  const candidate = {
    base: baseline(product, line),
    commit: '组合稿 ' + ++sequence,
    items,
  }
  // Simulate the affected totals check on the very items handed to publishing.
  if (included.has(detail) && included.has(rounding)) return '组合检查未通过。逐项显示折扣后，取整金额与明细合计不符。'
  return candidate
}

type Combination = Exclude<ReturnType<typeof combine>, string>
const checks = new WeakMap<Release, Combination>()

export function recordCheck(release: Release, combination: Combination) {
  checks.set(toRaw(release), combination)
}

export function checkOf(release: Release) {
  return checks.get(toRaw(release))
}
