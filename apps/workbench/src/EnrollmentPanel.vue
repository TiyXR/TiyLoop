<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { ElDialog } from 'element-plus'
import { ApiError, getContext, type DevelopmentContext } from './requirement-api'
import {
  clearPendingEnrollment, confirmEnrollment, enrollmentRejected, previewEnrollment, savePendingEnrollment, verifyEnrollmentActor,
  type EnrollmentMode, type EnrollmentPreview, type EnrollmentTicket,
} from './enrollment-api'

const props = defineProps<{
  mode: EnrollmentMode
  productId: string
  actorId: string
  pending: Map<string, EnrollmentTicket>
}>()
const emit = defineEmits<{
  close: []; signOut: []; actorChanged: []; expired: [message: string]
  saved: [name: string, context: DevelopmentContext]
}>()

const first = props.mode === 'first'
const title = first ? '确认研发登记' : '绑定研发执行机'
const heading = ref<HTMLElement>()
const preview = ref<EnrollmentPreview>()
const phase = ref<'ready' | 'review' | 'result' | 'incomplete' | 'denied'>('review')
const busy = ref(false)
const notice = ref('')
let active: AbortController | undefined
const details = computed(() => preview.value && [
  ['产品', preview.value.product.name],
  ['研发项目', preview.value.developmentProject.name],
  ['代码仓库', preview.value.repository.name],
  ['本地执行机', preview.value.machine.name],
])

function isCurrent(request: AbortController) {
  return active === request && !request.signal.aborted
}

async function run(operation: (request: AbortController) => Promise<void>) {
  if (active) return
  const request = new AbortController()
  active = request
  busy.value = true
  try {
    await operation(request)
  } finally {
    if (active === request) {
      active = undefined
      busy.value = false
    }
  }
}

function sessionChanged(error: unknown) {
  if (!(error instanceof ApiError)) return false
  if (error.actorChanged) emit('actorChanged')
  else if (error.status === 401) emit('expired', '登录已失效，请重新登录。')
  else return false
  return true
}

function review() {
  void run(async request => {
    preview.value = undefined
    phase.value = 'review'
    notice.value = '正在核对研发登记。'
    try {
      const candidate = await previewEnrollment(props.productId, request.signal)
      await verifyEnrollmentActor(props.productId, props.actorId, request.signal)
      if (!isCurrent(request)) return
      preview.value = candidate
      phase.value = 'ready'
      notice.value = ''
    } catch (error) {
      if (!isCurrent(request) || sessionChanged(error)) return
      if (error instanceof ApiError && [403, 404].includes(error.status)) {
        phase.value = 'denied'
        notice.value = '当前账号暂不能确认此项登记，请联系 TiyLoop 管理员核对产品和执行机。'
      } else {
        notice.value = '暂无法核对研发登记，请稍后重试。'
      }
    }
  })
}

function clearTicket() {
  try {
    clearPendingEnrollment(props.productId, props.actorId)
    props.pending.delete(props.actorId)
    return true
  } catch {
    notice.value = '暂无法清除登记待核标记，请稍后重新核对结果。'
    return false
  }
}

async function readResult(ticket: EnrollmentTicket, request: AbortController) {
  phase.value = 'result'
  notice.value = '正在核对登记结果。'
  try {
    const scope = await verifyEnrollmentActor(props.productId, props.actorId, request.signal)
    if (!isCurrent(request)) return
    if (scope.name) {
      const context = await getContext({ productId: props.productId, source: 'live' }, request.signal)
      const current = await verifyEnrollmentActor(props.productId, props.actorId, request.signal)
      if (!isCurrent(request)) return
      if (current.name && context.defaultMachineId === ticket.machineId &&
          context.machines.some(machine => machine.id === ticket.machineId)) {
        if (!clearTicket()) return
        emit('saved', current.name, context)
        return
      }
    }
    phase.value = 'incomplete'
    notice.value = '尚未核实产品和默认执行机，请继续核对登记结果。'
  } catch (error) {
    if (!isCurrent(request) || sessionChanged(error)) return
    notice.value = ticket.confirmed
      ? '登记已确认，暂时无法读取产品或执行机。'
      : '登记结果暂无法核对，请稍后重试。'
  }
}

function confirm() {
  const candidate = preview.value
  if (phase.value !== 'ready' || !candidate) return
  void run(async request => {
    notice.value = '正在确认研发登记。'
    try {
      await verifyEnrollmentActor(props.productId, props.actorId, request.signal)
    } catch (error) {
      if (!isCurrent(request) || sessionChanged(error)) return
      preview.value = undefined
      phase.value = 'review'
      notice.value = '暂无法确认当前账号，请重新核对登记信息。'
      return
    }
    if (!isCurrent(request)) return
    let ticket: EnrollmentTicket = { mode: props.mode, machineId: candidate.machine.id, confirmed: false }
    try {
      savePendingEnrollment(props.productId, props.actorId, ticket)
    } catch {
      notice.value = '无法保存待核目标，请检查本站会话存储后再确认。'
      return
    }
    props.pending.set(props.actorId, ticket)
    phase.value = 'result'
    preview.value = undefined
    try {
      await confirmEnrollment(props.productId, candidate, request.signal)
      if (!isCurrent(request)) return
      ticket = { ...ticket, confirmed: true }
      props.pending.set(props.actorId, ticket)
    } catch (error) {
      if (!isCurrent(request)) return
      if (enrollmentRejected(error)) {
        const cleared = clearTicket()
        if (sessionChanged(error) || !cleared) return
        phase.value = 'review'
        notice.value = error instanceof ApiError && error.status === 409
          ? '登记目标已变化，请重新核对登记信息。'
          : '登记信息无法确认，请重新核对登记信息。'
      } else {
        notice.value = '登记结果尚未确认，请核对登记结果。'
      }
      return
    }
    await readResult(ticket, request)
  })
}

function recheck() {
  const ticket = props.pending.get(props.actorId)
  if (ticket) void run(request => readResult(ticket, request))
}

onMounted(() => {
  heading.value?.focus()
  if (props.pending.has(props.actorId)) {
    phase.value = 'result'
    notice.value = '上次登记结果尚未确认，请先核对原登记结果。'
  } else {
    review()
  }
})

onUnmounted(() => {
  active?.abort()
  active = undefined
})
</script>

<template>
  <div :class="{ 'entry-card-page': first }">
    <component :is="first ? 'main' : ElDialog"
      v-bind="first ? { class: 'entry-card' } : {
        modelValue: true, class: 'selection', title, width: 'min(440px, 92%)',
        alignCenter: true, showClose: false, closeOnClickModal: false, closeOnPressEscape: !busy,
      }"
      @update:model-value="!busy && $emit('close')">
      <h1 v-if="first" ref="heading" tabindex="-1">{{ title }}</h1>
      <dl v-if="phase === 'ready' && details" class="enrollment-details">
        <div v-for="[label, value] in details" :key="label">
          <dt>{{ label }}</dt>
          <dd>{{ value }}</dd>
        </div>
      </dl>
      <p v-if="phase === 'ready'" class="enrollment-default">这台执行机会设为你的个人默认执行机。</p>
      <p v-if="notice" class="enrollment-notice" role="status">{{ notice }}</p>
      <div class="enrollment-actions">
        <button v-if="phase === 'ready'" type="button" class="primary" :disabled="busy" @click="confirm">
          {{ first ? '确认登记并进入需求页' : '绑定为我的默认执行机' }}
        </button>
        <button v-else-if="phase === 'result' || phase === 'incomplete'" type="button"
          class="primary" :disabled="busy" @click="recheck">重新核对登记结果</button>
        <button v-if="phase === 'review' && !busy || phase === 'incomplete'" type="button"
          :class="phase === 'review' ? 'primary' : 'text-link'" :disabled="busy" @click="review">重新核对登记信息</button>
        <button v-if="first" type="button" class="text-link" @click="$emit('signOut')">退出登录</button>
        <button v-else type="button" class="text-link" :disabled="busy" @click="$emit('close')">取消</button>
      </div>
    </component>
  </div>
</template>

<style scoped>
.enrollment-details { display: grid; gap: 10px; margin: 16px 0; }
.enrollment-details div { display: grid; grid-template-columns: 6em minmax(0, 1fr); gap: 8px; }
.enrollment-details dt, .enrollment-default { color: var(--muted); }
.enrollment-details dd { margin: 0; overflow-wrap: anywhere; }
.enrollment-notice { margin-top: 12px; color: var(--muted); }
.enrollment-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; padding: 16px 0; }
.entry-card .enrollment-actions { padding-bottom: 0; }
</style>
