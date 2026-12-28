<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ChevronRight, CircleAlert, CircleCheck, CircleDashed, Moon, Sun } from '@lucide/vue'
import Composer from './Composer.vue'
import TaskDetail from './TaskDetail.vue'
import type { Draft } from './demo'
import {
  ApiError, getContext, getRequirement, statuses, submitRequirement,
  type DevelopmentContext, type ProductScope, type Requirement,
} from './requirement-api'

const { scope } = defineProps<{ scope: ProductScope }>()
const drafts = new Map<string, Draft>()
const storageKey = 'tiyloop.requirement.' + JSON.stringify([scope.source, scope.productId, scope.maintenanceLine])
const submissionPending = 'pending:'
const recoveryHint = '请联系 TiyLoop 管理员核对原提交人和原单。'
const context = ref<DevelopmentContext>()
const loadingContext = ref(false)
const contextError = ref('')
const task = ref<Requirement>()
const taskId = ref('')
const detail = ref(false)
const submitting = ref(false)
const checking = ref(false)
const uncertain = ref(false)
const notice = ref('')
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
const subject = computed(() => task.value?.description.split('\n').find(line => line.trim())?.trim() ?? '')

async function loadContext() {
  if (loadingContext.value) return
  loadingContext.value = true
  try {
    context.value = await getContext(scope)
    contextError.value = ''
  } catch (error) {
    context.value = undefined
    contextError.value = error instanceof Error && !(error instanceof TypeError) && !(error instanceof DOMException) ? error.message : '暂无法核对研发范围'
  } finally {
    loadingContext.value = false
  }
}

async function refresh() {
  if (!context.value || !taskId.value || checking.value) return
  checking.value = true
  try {
    task.value = await getRequirement(scope, taskId.value)
    notice.value = ''
  } catch (error) {
    if (error instanceof ApiError && [401, 403, 404].includes(error.status)) {
      task.value = undefined
      detail.value = false
      notice.value = error.message
    } else {
      notice.value = task.value ? '本次回查失败，保留上次核对结果' : '暂无法核对原任务，请稍后刷新状态'
    }
  } finally {
    checking.value = false
  }
}

onMounted(async () => {
  try {
    const stored = sessionStorage.getItem(storageKey) ?? ''
    uncertain.value = stored === submissionPending
    if (uncertain.value) notice.value = '上次提交结果待核对，暂无任务编号。' + recoveryHint
    else taskId.value = stored
  } catch { /* Submission checks session storage before sending. */ }
  await loadContext()
  if (context.value) await refresh()
})

async function submit(draft: Draft, accepted: () => void) {
  if (scope.source !== 'live' || submitting.value || uncertain.value || taskId.value || verification.value.reason) return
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
    if (contextError.value) return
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
      sessionStorage.setItem(storageKey, submissionPending)
    } catch {
      notice.value = '当前浏览器无法保留回查位置，请启用本站会话存储'
      return
    }

    let result: Requirement
    try {
      result = await submitRequirement(scope, key, input)
    } catch (error) {
      if (error instanceof ApiError && error.rejectedBeforeSubmission) {
        try { sessionStorage.removeItem(storageKey) } catch { /* A later refresh will keep the submission blocked. */ }
        notice.value = error.message
        await loadContext()
      } else {
        uncertain.value = true
        notice.value = '提交结果待核对，暂无任务编号。' + recoveryHint
      }
      return
    }
    task.value = result
    taskId.value = result.id
    try {
      sessionStorage.setItem(storageKey, result.id)
    } catch {
      notice.value = '原任务已受理，本页可以回查，浏览器未保存刷新位置'
    }
    accepted()
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="workbench requirement-workbench">
    <div class="workspace">
      <header class="topbar">
        <nav class="breadcrumbs" aria-label="当前位置">
          <span>平台</span><ChevronRight /><span>{{ scope.name }}</span>
        </nav>
        <span class="mode">{{ scope.source === 'demo' ? '合成接口' : '真实接口' }}</span>
        <button class="icon-btn" :aria-label="dark ? '浅色模式' : '深色模式'" @click="dark = !dark">
          <Sun v-if="dark" /><Moon v-else />
        </button>
      </header>
      <main>
        <div class="canvas">
          <div class="heading"><h1>需求开发</h1></div>
          <p class="line-bar">维护线 {{ scope.maintenanceLine }}</p>
          <Composer v-if="!taskId" draft-id="verification" :drafts="drafts" :project="false"
            :verification="verification" :locked="uncertain" @submit="submit" />
          <p v-if="notice" class="notice verification-notice" role="status">{{ notice }}</p>
          <button v-if="contextError" class="text-link" :disabled="loadingContext || submitting"
            @click="loadContext">重新核对研发范围</button>
          <section v-if="taskId && context" class="task-list" aria-label="验证任务">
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
                <button class="text-link refresh" :disabled="checking" @click="refresh">刷新状态</button>
              </li>
            </ul>
            <button v-else class="text-link" :disabled="checking" @click="refresh">刷新状态</button>
            <p v-if="task?.submissionNotDispatched" class="notice verification-notice">
              当前入口无法核实原提交人。{{ recoveryHint }}
            </p>
          </section>
        </div>
      </main>
    </div>
    <TaskDetail :open="detail && !!task" @close="detail = false">
      <article v-if="task" class="requirement-detail">
        <p class="detail-path">{{ scope.name }} / 维护线 {{ scope.maintenanceLine }}</p>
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
.requirement-detail { overflow-wrap: anywhere; }
</style>
