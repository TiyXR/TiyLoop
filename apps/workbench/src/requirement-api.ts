export type Source = 'demo' | 'live'

export type ProductScope = { productId: string; name: string; maintenanceLine: string } &
  ({ source: 'live'; actorId: string } | { source: 'demo' })

export interface MachineOption {
  id: string
  name: string
  reason?: string
}

const machineReasons: Record<string, string> = {
  project_not_granted: '此机器未授权给当前产品',
  offline: '执行机离线',
  desktop_unavailable: '桌面暂不可用',
  account_unavailable: '执行账号暂不可用',
  workspace_unavailable: '工作目录暂不可用',
  insufficient_space: '工作盘空间不足',
  unverified: '执行条件待核对',
}

const errors: Record<string, string> = {
  authentication_required: '会话已失效，请在 TiyLoop 重新登录',
  actor_changed: '当前账号已变化，请重新核对会话',
  invalid_enrollment_confirmation: '登记信息无法确认',
  origin_forbidden: '登记信息无法确认',
  enrollment_forbidden: '当前账号暂不能确认此项登记',
  enrollment_conflict: '登记目标已变化',
  product_not_found: '当前产品不可用',
  development_project_unconfigured: '请先关联研发项目',
  repository_unconfigured: '请先关联代码仓库',
  development_binding_invalid: '请核对产品的研发项目和仓库关联',
  development_forbidden: '当前账号无权提交开发需求',
  development_context_blocked: '执行条件已变化，请重新核对本地执行机',
  catalog_unavailable: '暂无法核对研发范围，请稍后重试',
  invalid_submission: '请核对需求、完成条件和目标维护线',
  submission_key_conflict: '提交结果待核对，暂时无法确认原任务',
  task_not_found: '原任务暂不可查看',
  task_unavailable: '暂无法读取任务状态',
}

export const statuses = {
  accepted: '已受理', blocked: '等待处理', queued: '排队中', running: '处理中',
  waiting: '等待处理', unknown: '正在核对结果', failed: '执行失败', stopped: '已停止', passed: '验证通过',
} as const

const blockers: Record<string, string> = {
  execution_machine_unavailable: '执行机不可用，请核对所选执行机',
  upstream_unavailable: '暂无法确认执行端状态',
  release_lock_required: '尚未获准在目标维护线上执行',
  read_only_context_unverified: '只读验证条件待核对',
  execution_unconfirmed: '尚未确认执行结果',
  submission_not_dispatched: '尚未派发',
  dispatch_preflight_blocked: '派发前检查未通过',
  issue_confirmed_dispatch_not_started: '需求已登记，尚未派发',
  execution_failed: '本次执行失败',
  result_unverified: '执行结束，结果待核对',
}

function message(table: Record<string, string>, key: unknown) {
  return typeof key === 'string' && Object.hasOwn(table, key) ? table[key] : undefined
}

export interface Requirement {
  id: string
  description: string
  acceptanceCriteria: string[]
  status: keyof typeof statuses
  startVersion?: string
  lastCheckedAt?: string
  blocker?: string
  submissionNotDispatched: boolean
  summary?: string
}

export interface Input {
  description: string
  acceptanceCriteria: string[]
  executionBindingId: string
  maintenanceLine: string
}

export interface DevelopmentContext {
  canDevelop: boolean
  machines: MachineOption[]
  defaultMachineId: string | null
}

const segment = /^[A-Za-z0-9_-]+$/
const line = /^[0-9]+\.[0-9]+\.[0-9]+$/
const taskPath = (id: string) => '/api/task/v1/tasks/' + id

// The application entry point sets these attributes for one verified product.
// The unconfigured build remains a standalone offline preview.
export function scopeFrom(host: HTMLElement) {
  const { workbenchMode, productId, productName, maintenanceLine } = host.dataset
  if (!workbenchMode) return
  if ((workbenchMode !== 'live' && workbenchMode !== 'demo') || !productId ||
      !segment.test(productId) || (workbenchMode === 'demo' && !productName?.trim()) || !maintenanceLine || !line.test(maintenanceLine) ||
      !['https:', 'http:'].includes(window.location.protocol)) {
    throw new Error('工作台入口尚未配置产品和维护线')
  }
  const target = { productId, maintenanceLine }
  return workbenchMode === 'live'
    ? { ...target, source: 'live' as const }
    : { ...target, source: 'demo' as const, name: productName!.trim() }
}

export class ApiError extends Error {
  constructor(message: string, readonly status: number, readonly code?: string) { super(message) }

  get actorChanged() {
    return this.status === 409 && this.code === 'actor_changed'
  }

  get rejectedBeforeSubmission() {
    switch (this.status) {
      case 400: return this.code === 'invalid_submission'
      case 401: return this.code === 'authentication_required'
      case 403: return this.code === 'development_forbidden'
      case 404: return this.code === 'product_not_found'
      case 409: return this.code === 'development_context_blocked'
      default: return false
    }
  }
}

export async function request(path: string, method: 'GET' | 'POST', init?: RequestInit, allowCreated = false) {
  const timeout = AbortSignal.timeout(40_000)
  const response = await fetch(path, {
    method, credentials: 'same-origin', cache: 'no-store', redirect: 'error', ...init,
    signal: init?.signal ? AbortSignal.any([timeout, init.signal]) : timeout,
  })
  const contentType = response.headers.get('content-type')?.split(';', 1)[0].trim().toLowerCase()
  const data = contentType === 'application/json' ? await response.json().catch(() => null) : null
  if (!response.ok) {
    const code = message(errors, data?.code) ? data.code as string : undefined
    throw new ApiError(message(errors, code) ??
      (response.status === 401 ? errors.authentication_required : '请求暂不可用'), response.status, code)
  }
  if (!data || (response.status !== 200 && (!allowCreated || response.status !== 201))) {
    throw new Error('暂无法核对响应')
  }
  return data
}

export async function getProductSelection(productId: string, signal: AbortSignal) {
  const { products, actorId } = await request('/api/catalog/v1/products', 'GET', { signal })
  if (typeof actorId !== 'string' || !/^[1-9][0-9]*$/.test(actorId)) {
    throw new ApiError('暂无法核对当前账号，请刷新后重试。', 503, 'actor_unverified')
  }
  if (!Array.isArray(products)) throw new Error('无法核对产品列表')
  const matches = products.filter((item: { id?: unknown } | null) => item?.id === productId)
  if (matches.length === 0) return { actorId, name: undefined }
  const name: unknown = matches[0]?.name
  if (matches.length !== 1 || typeof name !== 'string' || !name.trim()) throw new Error('无法核对产品列表')
  return { name: name.trim(), actorId }
}

export async function getContext(
  scope: Pick<ProductScope, 'productId' | 'source'>, signal?: AbortSignal,
): Promise<DevelopmentContext> {
  const data = await request('/api/catalog/v1/products/' + scope.productId + '/development-context', 'GET', { signal })
  if (data.productId !== scope.productId || data.source !== scope.source ||
      typeof data.canDevelop !== 'boolean' || !Array.isArray(data.machines)) {
    throw new Error('研发范围与当前入口不一致，请重新核对')
  }
  const machines: MachineOption[] = data.machines.map((machine: Record<string, unknown>) => {
    if (!machine || typeof machine.id !== 'string' || !machine.id ||
        typeof machine.name !== 'string' || !machine.name.trim()) {
      throw new Error('暂无法核对执行机')
    }
    return {
      id: machine.id, name: machine.name,
      reason: machine.state === 'selectable' ? undefined : message(machineReasons, machine.reason) ?? '执行条件待核对',
    }
  })
  return {
    canDevelop: data.canDevelop,
    machines,
    defaultMachineId: machines.find(m => m.id === data.defaultMachineId)?.id ?? null,
  }
}

function readTask(data: Record<string, unknown>, scope: ProductScope, id?: string): Requirement {
  const { status, description, acceptanceCriteria, startVersion, lastCheckedAt, blocker, result } = data
  if (typeof data.id !== 'string' || !segment.test(data.id) || data.url !== taskPath(data.id) ||
      (id !== undefined && id !== data.id) || data.productId !== scope.productId ||
      data.maintenanceLine !== scope.maintenanceLine || !message(statuses, status) ||
      typeof description !== 'string' || !description.trim()) {
    throw new Error('暂无法核对原任务')
  }
  const summary = (result as { summary?: unknown } | undefined)?.summary
  const version = typeof startVersion === 'string' &&
    /^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$/.test(startVersion) &&
    startVersion.startsWith(scope.maintenanceLine + '.') ? startVersion : undefined
  const awaitingEvidence = status === 'passed' && (!version || typeof summary !== 'string' || !summary.trim())
  return {
    id: data.id, description, status: awaitingEvidence ? 'unknown' : status as Requirement['status'],
    acceptanceCriteria: Array.isArray(acceptanceCriteria) ? acceptanceCriteria.filter(c => typeof c === 'string') : [],
    startVersion: version,
    lastCheckedAt: typeof lastCheckedAt === 'string' && Number.isFinite(Date.parse(lastCheckedAt)) ?
      new Date(lastCheckedAt).toLocaleString() : undefined,
    blocker: awaitingEvidence ? blockers.result_unverified : message(blockers, blocker),
    submissionNotDispatched: status === 'blocked' && blocker === 'submission_not_dispatched',
    summary: !awaitingEvidence && typeof summary === 'string' ? summary : undefined,
  }
}

function taskActorHeader(scope: ProductScope) {
  if (scope.source !== 'live') throw new Error('当前为合成接口验证')
  return { 'X-TiyLoop-Expected-Actor': scope.actorId }
}

export async function getRequirement(scope: ProductScope, id: string) {
  if (!segment.test(id)) throw new Error('暂无法核对原任务')
  return readTask(await request(taskPath(id), 'GET', { headers: taskActorHeader(scope) }), scope, id)
}

function postRequirement(scope: ProductScope, key: string, body: Input | { mode: 'recover'; continueIfUnsent?: true },
  allowCreated: boolean) {
  return request('/api/task/v1/products/' + scope.productId + '/requirements', 'POST', {
    headers: { ...taskActorHeader(scope), 'Content-Type': 'application/json', 'Idempotency-Key': key },
    body: JSON.stringify(body),
  }, allowCreated)
}

export async function submitRequirement(scope: ProductScope, key: string, input: Input) {
  return readTask(await postRequirement(scope, key, input, true), scope)
}

export async function recoverRequirement(scope: ProductScope, key: string, id: string | undefined, continueIfUnsent: boolean) {
  const body = continueIfUnsent ? { mode: 'recover', continueIfUnsent: true } as const : { mode: 'recover' } as const
  return readTask(await postRequirement(scope, key, body, false), scope, id)
}
