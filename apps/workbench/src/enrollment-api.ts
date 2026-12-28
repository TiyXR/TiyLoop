import { ApiError, getProductSelection, request } from './requirement-api'

type Reference = { id: string; name: string }
export type EnrollmentMode = 'first' | 'bind'

export interface EnrollmentPreview {
  product: Reference
  developmentProject: Reference
  repository: Reference
  machine: Reference
}

export interface EnrollmentTicket {
  mode: EnrollmentMode
  machineId: string
  confirmed: boolean
}

const pendingKey = (productId: string, actorId: string) => 'tiyloop.enrollment.' + JSON.stringify([actorId, productId])

export function readPendingEnrollment(productId: string, actorId: string): EnrollmentTicket | undefined {
  try {
    const saved = JSON.parse(sessionStorage.getItem(pendingKey(productId, actorId)) ?? 'null')
    if ((saved?.mode === 'first' || saved?.mode === 'bind') && typeof saved.machineId === 'string' &&
        /^[A-Za-z0-9_-]{1,128}$/.test(saved.machineId)) {
      return { mode: saved.mode, machineId: saved.machineId, confirmed: false }
    }
  } catch { /* A storage failure must not hide the read-only workbench. */ }
}

export function savePendingEnrollment(productId: string, actorId: string, ticket: EnrollmentTicket) {
  sessionStorage.setItem(pendingKey(productId, actorId), JSON.stringify({ mode: ticket.mode, machineId: ticket.machineId }))
}

export function clearPendingEnrollment(productId: string, actorId: string) {
  sessionStorage.removeItem(pendingKey(productId, actorId))
}

const fields = ['product', 'developmentProject', 'repository', 'machine'] as const
const path = (productId: string) => '/api/catalog/v1/products/' + productId + '/enrollment'

export async function verifyEnrollmentActor(productId: string, actorId: string, signal: AbortSignal) {
  const product = await getProductSelection(productId, signal)
  if (product.actorId !== actorId) throw new ApiError('当前账号已变化', 409, 'actor_changed')
  return product
}

export async function previewEnrollment(productId: string, signal: AbortSignal): Promise<EnrollmentPreview> {
  const data = await request(path(productId), 'GET', { signal })
  for (const field of fields) {
    const item = data[field]
    if (typeof item?.id !== 'string' || !/^[A-Za-z0-9_-]{1,128}$/.test(item.id) ||
        typeof item.name !== 'string' || !item.name.trim()) throw new Error('登记预览不完整')
  }
  if (data.product.id !== productId) throw new Error('登记产品不匹配')
  return { product: data.product, developmentProject: data.developmentProject, repository: data.repository, machine: data.machine }
}

export async function confirmEnrollment(productId: string, preview: EnrollmentPreview, signal: AbortSignal) {
  const data = await request(path(productId), 'POST', {
    signal, headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      confirmed: true, projectId: preview.developmentProject.id,
      repositoryId: preview.repository.id, runnerId: preview.machine.id,
    }),
  })
  if (data.productId !== productId || data.defaultMachineId !== preview.machine.id) {
    throw new Error('登记结果不匹配')
  }
}

export function enrollmentRejected(error: unknown) {
  if (!(error instanceof ApiError)) return false
  if (error.status === 401 || error.status === 404 && error.code === 'product_not_found') return true
  if (error.status === 400) return error.code === 'invalid_enrollment_confirmation'
  if (error.status === 403) return error.code === 'origin_forbidden' || error.code === 'enrollment_forbidden'
  return error.status === 409 && (error.code === 'enrollment_conflict' || error.code === 'development_binding_invalid')
}
