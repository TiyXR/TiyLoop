<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowRight, ChevronRight, CircleAlert, CircleCheck, CircleDashed, CircleX, Search, X } from '@lucide/vue'
import { label, needsAction, publishing, ready, releasedIn, subject, type Task } from './demo'

const props = defineProps<{
  tasks: Task[]
  inbox: boolean
  platform: boolean
  project: boolean
  features: boolean
  query: string
}>()
const emit = defineEmits<{ detail: [task: Task]; action: [task: Task]; clear: [] }>()
const tab = ref('all')
const groups = computed(() => props.features ? [
  { key: 'all', name: '全部需求', items: props.tasks },
  { key: 'run', name: '进行中', items: props.tasks.filter(t => t.state === 'working' || publishing(t)) },
  { key: 'ready', name: '待发布', items: props.tasks.filter(ready) },
  { key: 'released', name: '已发布', items: props.tasks.filter(releasedIn) },
] : [
  { key: 'all', name: '全部', items: props.tasks },
  { key: 'ask', name: '待我处理', items: props.tasks.filter(needsAction) },
  { key: 'run', name: '处理中', items: props.tasks.filter(t => t.state === 'working') },
  { key: 'done', name: props.project ? '已解决' : '已完成', items: props.tasks.filter(t => t.state === 'done') },
])
const items = computed(() => groups.value.find(g => g.key === tab.value)!.items)
const icons = { needsMachine: CircleAlert, failed: CircleX, working: CircleDashed, done: CircleCheck }
const rowScope = (task: Task) => {
  if (props.project || props.features) return ''
  if (!props.platform) return task.project?.name ?? '产品需求'
  return [task.product.name, task.project?.name].filter(Boolean).join(' · ')
}

function reset() {
  tab.value = 'all'
}
watch(() => props.query, reset)
defineExpose({ reset })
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
    <ul v-if="items.length" class="rows">
      <li v-for="task in items" :key="task.id" :class="['task-row', task.state]">
        <button class="task-name" :aria-label="'查看详情，' + subject(task)" @click="emit('detail', task)">
          <component :is="publishing(task) ? CircleDashed : icons[task.state]" class="state-icon" />
          <span class="row-content">
            <span class="title">{{ subject(task) }}</span>
            <span v-if="rowScope(task)" class="row-sub">{{ rowScope(task) }}</span>
          </span>
        </button>
        <button v-if="ready(task)" class="inline-action release-link" @click="emit('action', task)">
          去发布<ArrowRight />
        </button>
        <button v-else-if="needsAction(task)" class="inline-action" @click="emit('action', task)">
          {{ task.state === 'needsMachine' ? '选择机器' : '重新处理' }}<ArrowRight />
        </button>
        <span v-else class="state-label" role="status">{{ label(task) }}</span>
        <span class="row-time">{{ task.time }}</span>
        <ChevronRight class="row-arrow" />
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
