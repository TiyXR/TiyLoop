<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { ChevronRight, CircleAlert, CircleCheck, CircleDashed, Moon, Sun } from '@lucide/vue'
import Composer from './Composer.vue'
import EnrollmentPanel from './EnrollmentPanel.vue'
import type { EnrollmentTicket } from './enrollment-api'
import TaskDetail from './TaskDetail.vue'
import type { Draft } from './demo'
import {
  ApiError, getContext, getRequirement, recoverRequirement, statuses, submitRequirement,
  type DevelopmentContext, type ProductScope, type Requirement,
} from './requirement-api'

const { scope, deferTaskRead, initialContext, enrollmentPending } = defineProps<{
  scope: ProductScope; deferTaskRead?: boolean; initialContext?: DevelopmentContext
  enrollmentPending?: Map<string, EnrollmentTicket>
}>()
const emit = defineEmits<{ scopeDenied: [status: number, message: string]; actorChanged: []; signOut: [] }>()
const drafts = new Map<string, Draft>()
const legacyStorageKey = 'tiyloop.requirement.' + JSON.stringify([scope.source, scope.productId, scope.maintenanceLine])
const storageKey = scope.source === 'live'
  ? 'tiyloop.requirement.v2.' + JSON.stringify([scope.source, scope.actorId, scope.productId, scope.maintenanceLine])
  : legacyStorageKey
interface SavedSubmission {
  key: string
  id?: string
}

function readSubmission(stored: string): SavedSubmission | undefined {
  try {
    const value = JSON.parse(stored) as Partial<SavedSubmission> | null
    if (typeof value?.key !== 'string' || !/^[A-Za-z0-9_-]{1,128}$/.test(value.key)) return
    if (value.id !== undefined && (typeof value.id !== 'string' || !/^[A-Za-z0-9_-]+$/.test(value.id))) return
    return { key: value.key, id: value.id }
  } catch { /* Legacy markers, bare task IDs and malformed records are not claimable. */ }
}

function saveSubmission(submission: SavedSubmission) {
  sessionStorage.setItem(storageKey, JSON.stringify(submission))
}
const recoveryHint = '本页没有原提交键，请联系 TiyLoop 管理员核对原单。'
const context = ref(initialContext)
const productName = ref(scope.name)
const enrollmentOpen = ref(false)
const enrollmentStatus = ref(initialContext ? '研发登记已确认。' : '')
const bindingPending = computed(() => scope.source === 'live' && enrollmentPending?.get(scope.actorId)?.mode === 'bind')
const canEnroll = computed(() => scope.source === 'live' && !!enrollmentPending && !loadingContext.value &&
  (bindingPending.value || context.value?.canDevelop === true && context.value.machines.length === 0))
const loadingContext = ref(false)
const contextError = ref('')
const task = ref<Requirement>()
const taskId = ref('')
const submissionKey = ref('')
const legacy = ref<{ raw: string; submission?: SavedSubmission }>()
const detail = ref(false)
const submitting = ref(false)
const checking = ref(false)
const uncertain = ref(false)
const notice = ref('')
let readRevision = 0
let disposed = false
onUnmounted(() => {
  disposed = true
  readRevision++
})
const dark = ref(false)
try { dark.value = localStorage.getItem('tiyloop.theme') === 'dark' } catch { /* Theme stays in memory. */ }
watch(dark, value => {
  document.documentElement.classList.toggle('dark', value)
  try { localStorage.setItem('tiyloop.theme', value ? 'dark' : 'light') } catch { /* Theme stays in memory. */ }
}, { immediate: true })

const verification = computed(() => ({
  machines: context.value?.machines ?? [],
  defaultId: context.value?.defaultMachineId ?? undefined,
  pending: submitting.value,
  reason: loadingContext.value ? '正在核对研发范围' : contextError.value ||
    (!context.value ? '请先核对研发范围' : !context.value.canDevelop ? '当前账号无权提交开发需求' :
      scope.source === 'demo' ? '当前使用合成接口，提交已停用' :
      !context.value.machines.length ? '请先绑定本地执行机' : undefined),
}))
const canRecover = computed(() => scope.source === 'live' && !!submissionKey.value)
const canContinue = computed(() => canRecover.value && !loadingContext.value && context.value?.canDevelop &&
  task.value?.submissionNotDispatched && !notice.value)
const canAdoptLegacy = computed(() => !!legacy.value?.submission && !uncertain.value && !submissionKey.value &&
  !taskId.value && !submitting.value && !checking.value)
const subject = computed(() => task.value?.description.split('\n').find(line => line.trim())?.trim() ?? '')

function hideTask() {
  task.value = undefined
  detail.value = false
}

function invalidateRead(message: string) {
  // Ignore any task response already in flight when access is denied.
  readRevision++
  hideTask()
  notice.value = message
}

function handleActorChange(error: unknown) {
  if (!(error instanceof ApiError && error.actorChanged)) return false
  invalidateRead(error.message)
  emit('actorChanged')
  return true
}

function deniesAccess(error: unknown): error is ApiError {
  return error instanceof ApiError && [401, 403, 404].includes(error.status)
}

function applyReadDenial(error: ApiError, message = error.message) {
  if (error.status === 401) {
    context.value = undefined
    contextError.value = message
    invalidateRead(message)
    emit('scopeDenied', error.status, message)
  } else {
    hideTask()
    notice.value = message
  }
}

async function loadContext() {
  if (loadingContext.value) return
  const revision = readRevision
  loadingContext.value = true
  try {
    const next = await getContext(scope)
    if (revision !== readRevision) return
    context.value = next
    contextError.value = ''
  } catch (error) {
    if (revision !== readRevision) return
    context.value = undefined
    contextError.value = error instanceof Error && !(error instanceof TypeError) && !(error instanceof DOMException) ? error.message : '暂无法核对研发范围'
    if (deniesAccess(error)) {
      invalidateRead(error.message)
      emit('scopeDenied', error.status, error.message)
    }
  } finally {
    loadingContext.value = false
  }
}

async function refresh() {
  if (scope.source !== 'live' || !taskId.value || checking.value) return
  const revision = readRevision
  checking.value = true
  try {
    const result = await getRequirement(scope, taskId.value)
    if (revision !== readRevision) return
    task.value = result
    notice.value = ''
  } catch (error) {
    if (revision !== readRevision || handleActorChange(error)) return
    if (deniesAccess(error)) {
      applyReadDenial(error)
    } else if (error instanceof ApiError && [409, 503].includes(error.status)) {
      hideTask()
      notice.value = '暂无法确认原单读权，请稍后刷新状态'
    } else {
      notice.value = task.value ? '本次回查失败，保留上次核对结果' : '暂无法核对原任务，请稍后刷新状态'
    }
  } finally {
    checking.value = false
  }
}

onMounted(() => {
  try {
    const stored = sessionStorage.getItem(storageKey)
    if (stored !== null) {
      uncertain.value = true
      const submission = readSubmission(stored)
      submissionKey.value = submission?.key ?? ''
      taskId.value = submission?.id ?? ''
      uncertain.value = !taskId.value
    }
    if (scope.source === 'live') {
      const raw = sessionStorage.getItem(legacyStorageKey)
      if (raw !== null) legacy.value = { raw, submission: readSubmission(raw) }
    }
  } catch { /* Keep unrecognized stored submissions locked. */ }
  if (uncertain.value) notice.value = '上次提交结果待核对，暂无任务编号。' + (submissionKey.value ? '' : recoveryHint)
  if (!initialContext) void loadContext()
  if (!deferTaskRead) void refresh()
})

async function submit(draft: Draft, accepted: () => void) {
  if (scope.source !== 'live' || submitting.value || checking.value || uncertain.value || taskId.value || verification.value.reason) return
  const description = draft.text.trim()
  const executionBindingId = draft.runnerId ?? context.value?.defaultMachineId
  if (!description || !executionBindingId) return

  const input = {
    description, executionBindingId, maintenanceLine: scope.maintenanceLine,
    acceptanceCriteria: draft.conditions.map(condition => condition.trim()).filter(Boolean),
  }
  draft.runnerId = executionBindingId
  submitting.value = true
  notice.value = ''
  try {
    await loadContext()
    if (disposed || contextError.value) return
    const machine = context.value?.machines.find(m => m.id === executionBindingId)
    if (!context.value?.canDevelop || !machine || machine.reason) {
      notice.value = '执行条件已变化，请核对所选执行机'
      return
    }
    if (!globalThis.crypto?.randomUUID) {
      notice.value = '当前入口无法生成提交编号，请从 TiyLoop 重新进入'
      return
    }
    const key = globalThis.crypto.randomUUID()
    try {
      saveSubmission({ key })
      submissionKey.value = key
    } catch {
      notice.value = '当前浏览器无法保留回查位置，请启用本站会话存储'
      return
    }

    let result: Requirement
    try {
      result = await submitRequirement(scope, key, input)
    } catch (error) {
      if (disposed || handleActorChange(error)) return
      if (error instanceof ApiError && error.rejectedBeforeSubmission) {
        try {
          sessionStorage.removeItem(storageKey)
          submissionKey.value = ''
        } catch {
          uncertain.value = true
        }
        notice.value = error.message
        if (error.status === 401 || error.code === 'product_not_found') {
          invalidateRead(error.message)
          emit('scopeDenied', error.status, error.message)
          return
        }
        await loadContext()
      } else {
        uncertain.value = true
        notice.value = '提交结果待核对，暂无任务编号。'
      }
      return
    }
    if (disposed) return
    receive(result, key)
    accepted()
  } finally {
    submitting.value = false
  }
}

function bindingSaved(name: string, nextContext: DevelopmentContext) {
  productName.value = name
  context.value = nextContext
  contextError.value = ''
  enrollmentStatus.value = '已绑定为个人默认执行机。'
  enrollmentOpen.value = false
}

function showTask(result: Requirement, key: string) {
  submissionKey.value = key
  task.value = result
  taskId.value = result.id
  uncertain.value = false
  notice.value = ''
}

function receive(result: Requirement, key: string) {
  showTask(result, key)
  try {
    saveSubmission({ key, id: result.id })
  } catch {
    notice.value = '已取得原任务，本页可以回查，浏览器未保存刷新位置'
  }
}

async function recover(continueIfUnsent = false) {
  if (!canRecover.value || submitting.value || checking.value ||
      (continueIfUnsent ? !canContinue.value : !uncertain.value || !!taskId.value)) return
  const key = submissionKey.value
  const revision = readRevision
  checking.value = true
  try {
    const result = await recoverRequirement(scope, key, taskId.value || undefined, continueIfUnsent)
    if (revision !== readRevision) return
    receive(result, key)
  } catch (error) {
    if (revision !== readRevision || handleActorChange(error)) return
    if (deniesAccess(error)) {
      applyReadDenial(error, error.status === 404 ? '当前会话查不到原单，提交结果仍待核对。' : error.message)
    } else {
      notice.value = '暂无法核对原单，请稍后再查。'
    }
  } finally {
    checking.value = false
  }
}

async function recoverLegacy() {
  const previous = legacy.value
  if (!canAdoptLegacy.value || !previous?.submission) return
  const { key, id } = previous.submission
  const revision = readRevision
  checking.value = true
  notice.value = ''
  try {
    const result = await recoverRequirement(scope, key, id, false)
    if (revision !== readRevision) return
    if (sessionStorage.getItem(storageKey) !== null || sessionStorage.getItem(legacyStorageKey) !== previous.raw) {
      notice.value = '原单索引已变化，旧提交仍待核对。'
      return
    }
    saveSubmission({ key, id: result.id })
    showTask(result, key)
    try {
      sessionStorage.removeItem(legacyStorageKey)
      legacy.value = undefined
    } catch {
      notice.value = '已核对这笔旧提交，旧索引暂未清除。'
    }
  } catch (error) {
    if (revision !== readRevision || handleActorChange(error)) return
    if (error instanceof ApiError && error.status === 401) applyReadDenial(error)
    else if (error instanceof ApiError && error.status === 404) notice.value = '当前账号查不到这笔旧提交。旧键仍保留。'
    else notice.value = '暂无法核对这笔旧提交，请稍后重试。'
  } finally {
    checking.value = false
  }
}
</script>

<template>
  <div class="workbench requirement-workbench">
    <div class="workspace">
      <header class="topbar">
        <nav class="breadcrumbs" aria-label="当前位置">
          <span>平台</span><ChevronRight /><span>{{ productName }}</span>
        </nav>
        <span class="mode">{{ scope.source === 'demo' ? '合成接口' : '真实接口' }}</span>
        <button v-if="scope.source === 'live'" class="text-link" @click="emit('signOut')">退出登录</button>
        <button class="icon-btn" :aria-label="dark ? '浅色模式' : '深色模式'" @click="dark = !dark">
          <Sun v-if="dark" /><Moon v-else />
        </button>
      </header>
      <main>
        <div class="canvas">
          <div class="heading"><h1>需求开发</h1></div>
          <p class="line-bar">维护线 {{ scope.maintenanceLine }}</p>
          <Composer v-if="!taskId" draft-id="verification" :drafts="drafts" :project="false"
            :verification="verification" :locked="uncertain || checking" @submit="submit">
            <template #machine-help>
              <button v-if="canEnroll" type="button" class="text-link enroll-machine" @click="enrollmentOpen = true">
                {{ bindingPending ? '重新核对登记结果' : '核对可登记的执行机' }}
              </button>
            </template>
          </Composer>
          <button v-if="taskId && canEnroll" type="button" class="text-link enroll-machine" @click="enrollmentOpen = true">
            {{ bindingPending ? '重新核对登记结果' : '核对可登记的执行机' }}
          </button>
          <p v-if="enrollmentStatus" class="notice verification-notice" role="status">{{ enrollmentStatus }}</p>
          <p v-if="notice" class="notice verification-notice" role="status">{{ notice }}</p>
          <button v-if="uncertain && canRecover && !taskId" class="text-link" :disabled="checking || submitting"
            @click="recover()">核对原单</button>
          <button v-if="legacy?.submission" class="text-link" :disabled="!canAdoptLegacy"
            @click="recoverLegacy">核对旧提交</button>
          <p v-else-if="legacy" class="notice verification-notice">{{ recoveryHint }}</p>
          <button v-if="contextError" class="text-link" :disabled="loadingContext || submitting"
            @click="loadContext">重新核对研发范围</button>
          <section v-if="scope.source === 'live' && taskId" class="task-list" aria-label="验证任务">
            <ul v-if="task" class="rows">
              <li class="task-row" :class="{ done: task.status === 'passed', failed: task.status === 'failed' }">
                <button class="task-name" :aria-label="'查看详情，' + subject" @click="detail = true">
                  <CircleCheck v-if="task.status === 'passed'" class="state-icon" />
                  <CircleAlert v-else-if="task.status === 'failed' || task.status === 'blocked'" class="state-icon" />
                  <CircleDashed v-else class="state-icon" />
                  <span class="row-content">
                    <span class="title">{{ subject }}</span>
                    <span class="row-sub" role="status">{{ statuses[task.status] }}{{ task.blocker ? ' · ' + task.blocker : '' }}</span>
                  </span>
                </button>
                <button v-if="canContinue" class="inline-action" :disabled="checking" @click="recover(true)">继续提交</button>
                <button class="text-link refresh" :disabled="checking" @click="refresh">刷新状态</button>
              </li>
            </ul>
            <button v-else class="text-link" :disabled="checking" @click="refresh">刷新状态</button>
            <p v-if="task?.submissionNotDispatched && !submissionKey" class="notice verification-notice">
              {{ recoveryHint }}
            </p>
          </section>
        </div>
      </main>
    </div>
    <EnrollmentPanel v-if="enrollmentOpen && scope.source === 'live' && enrollmentPending" mode="bind"
      :product-id="scope.productId" :actor-id="scope.actorId" :pending="enrollmentPending"
      @close="enrollmentOpen = false" @saved="bindingSaved" @actor-changed="$emit('actorChanged')"
      @expired="$emit('scopeDenied', 401, $event)" />
    <TaskDetail :open="detail && !!task" @close="detail = false">
      <article v-if="task" class="requirement-detail">
        <p class="detail-path">{{ productName }} / 维护线 {{ scope.maintenanceLine }}</p>
        <p v-if="task.startVersion" class="detail-path">验证起点 {{ task.startVersion }}</p>
        <h2>{{ task.description }}</h2>
        <div class="result">
          <strong>{{ statuses[task.status] }}</strong>
          <p v-if="task.blocker">{{ task.blocker }}</p>
          <p v-if="task.summary">{{ task.summary }}</p>
          <p v-if="task.lastCheckedAt">上次核对 {{ task.lastCheckedAt }}</p>
        </div>
        <section v-if="task.acceptanceCriteria.length">
          <h3>完成条件</h3>
          <ol><li v-for="(condition, index) in task.acceptanceCriteria" :key="index">{{ condition }}</li></ol>
        </section>
      </article>
    </TaskDetail>
  </div>
</template>

<style scoped>
.requirement-workbench .breadcrumbs { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.requirement-workbench .mode { font-size: 13px; color: var(--muted); white-space: nowrap; }
.requirement-workbench .line-bar { margin-bottom: 12px; }
.requirement-workbench .verification-notice { color: var(--warning); margin-top: 12px; }
.requirement-workbench .refresh { z-index: 2; flex: none; }
.enroll-machine { align-self: flex-start; margin: 4px 6px; }
.requirement-detail { overflow-wrap: anywhere; }
</style>
