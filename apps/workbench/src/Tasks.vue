<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowRight, ChevronRight, CircleAlert, CircleCheck, CircleDashed, CircleX, Package, PackageCheck, Search, Wrench, X } from '@lucide/vue'
import MachineSelect from './MachineSelect.vue'
import { blocked, retryHint, canChooseRunner, label, needsAction, needsRunner, publishing, ready, releasedIn, subject, type Task } from './demo'
import { siteStep } from './site-preview'

const props = defineProps<{
  tasks: Task[]
  inbox: boolean
  platform: boolean
  project: boolean
  features: boolean
  query: string
}>()
const emit = defineEmits<{ detail: [task: Task]; action: [task: Task]; choose: [task: Task, id: string]; manage: []; clear: [] }>()
const editing = ref<Task>()
const tab = ref('all')
const groups = computed(() => props.features ? [
  { key: 'all', name: '本线需求', items: props.tasks },
  { key: 'run', name: '进行中', items: props.tasks.filter(t => t.state === 'working' || t.state === 'waiting' || publishing(t)) },
  { key: 'ready', name: '待发布', items: props.tasks.filter(ready) },
  { key: 'released', name: '已发布', items: props.tasks.filter(releasedIn) },
] : [
  { key: 'all', name: '全部', items: props.tasks },
  { key: 'ask', name: '待我处理', items: props.tasks.filter(needsAction) },
  { key: 'run', name: '处理中', items: props.tasks.filter(t => t.state === 'working' || t.state === 'waiting') },
  { key: 'done', name: props.project ? '已解决' : '已完成', items: props.tasks.filter(t => t.state === 'done') },
])
const items = computed(() => groups.value.find(g => g.key === tab.value)!.items.map(task => {
  const reselect = needsRunner(task)
  const step = reselect ? undefined : siteStep(task)
  const hint = reselect ? '原执行资源已变化，请重新选机' : blocked(task) || step?.hint || retryHint(task)
  return { task, step, reselect, subtitle: [rowScope(task), hint].filter(Boolean).join(' · ') }
}))
const icons = { needsMachine: CircleAlert, needsRepair: Wrench, needsPatch: Package, needsUpdate: PackageCheck, failed: CircleX, working: CircleDashed, waiting: CircleDashed, done: CircleCheck }
const rowScope = (task: Task) => {
  if (props.project || props.features) return ''
  const target = task.project?.name ?? '维护线 ' + task.line?.code
  return props.platform ? task.product.name + ' · ' + target : target
}

function reset() {
  tab.value = 'all'
}
// A completed click can remove a row from the inbox or expose its details link.
function ignoreRepeatedClick(event: MouseEvent) {
  if (event.detail > 1) event.stopPropagation()
}
watch(() => props.query, reset)
defineExpose({ reset, tab })
</script>

<template>
  <section class="task-list" aria-label="任务列表">
    <div v-if="query" class="search-note">
      <Search />“{{ query }}” 的搜索结果
      <button class="icon-btn" aria-label="结束搜索" @click="emit('clear')"><X /></button>
    </div>
    <div v-else-if="!inbox" class="tabs" role="group" aria-label="按任务状态筛选">
      <button v-for="group in groups" :key="group.key" :aria-pressed="tab === group.key"
        @click="tab = group.key">
        {{ group.name }}
        <span v-if="['ask', 'ready'].includes(group.key) && group.items.length" class="counter">{{ group.items.length }}</span>
      </button>
    </div>
    <ul v-if="items.length" class="rows" @click.capture="ignoreRepeatedClick">
      <li v-for="{ task, step, subtitle, reselect } in items" :key="task.id" :class="['task-row', task.state]">
        <button class="task-name" :aria-label="'查看详情，' + subject(task)" @click="emit('detail', task)">
          <component :is="publishing(task) ? CircleDashed : icons[task.state]" class="state-icon" />
          <span class="row-content">
            <span class="title">{{ subject(task) }}</span>
            <span v-if="subtitle" class="row-sub">{{ subtitle }}</span>
          </span>
        </button>
        <MachineSelect v-if="canChooseRunner(task)" :selected="reselect ? '' : task.execution.id"
          @choose="emit('choose', task, $event)" @manage="emit('manage')" />
        <button v-if="task.missing && !reselect" class="inline-action" :disabled="!!blocked(task)"
          :aria-expanded="editing === task" @click="editing = editing === task ? undefined : task">
          {{ editing === task ? '收起' : '补充信息' }}
        </button>
        <button v-else-if="step" class="inline-action release-link" :disabled="step.kind === 'wait'" @click="emit('action', task)">
          {{ step.text }}<ArrowRight />
        </button>
        <button v-else-if="ready(task)" class="inline-action release-link" @click="emit('action', task)">
          去发布<ArrowRight />
        </button>
        <button v-else-if="!reselect && needsAction(task)" class="inline-action" :disabled="!!blocked(task)" @click="emit('action', task)">
          {{ task.state === 'needsMachine' ? '选择现场机器' : task.stopped ? '继续处理' : '重新处理' }}<ArrowRight />
        </button>
        <span v-else-if="!reselect" class="state-label" role="status">{{ label(task) }}</span>
        <button v-if="task.cancel" class="stop-task" @click="task.cancel()">取消任务</button>
        <span class="row-time">{{ task.time }}</span>
        <ChevronRight class="row-arrow" />
        <form v-if="task.missing && editing === task && !reselect" class="task-input"
          @submit.prevent="emit('action', task)" @keydown.esc="editing = undefined">
          <input v-model="task.supplement" :aria-label="task.missing" :placeholder="task.missing">
          <button class="primary" :disabled="!task.supplement?.trim() || !!blocked(task)">继续处理</button>
        </form>
      </li>
    </ul>
    <div v-else class="empty">
      <CircleCheck v-if="inbox || tab === 'ask'" /><Search v-else-if="query" /><CircleDashed v-else />
      <span v-if="query">没有找到匹配的任务</span>
      <span v-else-if="inbox || tab === 'ask'">暂时没有需要你处理的任务</span>
      <span v-else-if="tab !== 'all'">暂无{{ groups.find(g => g.key === tab)?.name }}的{{ features ? '需求' : '任务' }}</span>
      <span v-else-if="features">还没有需求，在上方写下想增加的功能</span>
      <span v-else>{{ project ? '还没有现场问题' : '还没有任务' }}</span>
      <button v-if="query" class="text-link" @click="emit('clear')">查看全部任务</button>
      <button v-else-if="tab !== 'all'" class="text-link" @click="reset">查看全部</button>
    </div>
  </section>
</template>

<style scoped>
.stop-task, .task-input { z-index: 2; }
.stop-task { color: var(--muted); font-size: 12px; padding-block: 8px; white-space: nowrap; }
.stop-task:hover { color: var(--danger); }
.task-row:has(.task-input) { flex-wrap: wrap; row-gap: 0; }
.task-input { display: flex; flex-basis: 100%; grid-column: 1 / -1; gap: 8px; padding: 4px 0 12px; }
.task-input input { flex: 1; min-width: 0; border: 1px solid var(--line); padding: 6px 10px; border-radius: 8px; }
</style>
