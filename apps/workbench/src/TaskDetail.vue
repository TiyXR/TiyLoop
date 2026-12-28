<script setup lang="ts">
import { computed } from 'vue'
import { ElDrawer } from 'element-plus'
import { Check, Paperclip, X } from '@lucide/vue'
import { canChooseRunner, label, needsAction, needsRunner, ready, type Task } from './demo'
import { siteStep } from './site-preview'

const props = defineProps<{ task: Task | null }>()
const step = computed(() => props.task && siteStep(props.task))
defineEmits<{ close: []; action: [task: Task]; choose: [task: Task] }>()
</script>

<template>
  <ElDrawer :model-value="!!task" size="min(440px, 100%)" :show-close="false" title="任务详情"
    class="task-detail" destroy-on-close @update:model-value="$emit('close')">
    <template #header="{ titleId }">
      <strong :id="titleId">任务详情</strong>
      <button class="icon-btn" aria-label="关闭详情" @click="$emit('close')"><X /></button>
    </template>
    <article v-if="task">
      <p class="detail-path">{{ task.product.name }} / {{ task.project?.name ?? '维护线 ' + task.line?.code }}</p>
      <p v-if="task.startVersion" class="detail-path">{{ task.project ? '调查时版本' : '开发起点' }} {{ task.startVersion }}</p>
      <h2>{{ task.text }}</h2>
      <div :class="['result', task.state]" aria-live="polite">
        <strong>{{ label(task) }}</strong>
        <p v-if="needsRunner(task)">原执行资源已变化，请重新选择本地执行机。</p>
        <p v-else-if="task.state === 'needsMachine'">请选择出现问题的现场机器，方便按原步骤复现。</p>
        <p v-else-if="step">{{ step.hint }}<template v-if="step.kind === 'update'">，仅更新{{ task.project?.name }}</template>。</p>
        <p v-if="task.result">{{ task.result }}</p>
        <button v-if="needsRunner(task)" class="primary" @click="$emit('choose', task)">选择本地执行机</button>
        <button v-else-if="step" class="primary" :disabled="step.kind === 'wait'" @click="$emit('action', task)">{{ step.text }}</button>
        <button v-else-if="ready(task)" class="primary" @click="$emit('action', task)">去发布</button>
        <button v-else-if="needsAction(task)" class="primary" @click="$emit('action', task)">
          {{ task.state === 'failed' ? '重新处理' : '选择现场机器' }}
        </button>
      </div>
      <section v-if="task.conditions.length">
        <h3>完成条件</h3>
        <ol><li v-for="(line, index) in task.conditions" :key="index">{{ line }}</li></ol>
      </section>
      <section v-if="task.attachments.length">
        <h3>附件</h3>
        <p v-for="name in task.attachments" :key="name" class="filename"><Paperclip />{{ name }}</p>
      </section>
      <section aria-label="本地执行机">
        <h3>本地执行机</h3>
        <p>{{ task.execution.name }} · {{ task.execution.developer }}</p>
        <p>{{ task.execution.account }}</p>
        <p>{{ task.execution.folder }} · 本盘上限 {{ task.execution.limit }} GB</p>
        <button v-if="canChooseRunner(task) && !needsRunner(task)" class="text-link" @click="$emit('choose', task)">更换执行机</button>
      </section>
      <section v-if="task.machine" aria-label="现场机器">
        <h3>现场机器</h3><p>{{ task.machine }}</p>
        <p>现场执行器只接收指令并回传结果</p>
      </section>
      <section>
        <h3>处理经过</h3>
        <ul class="timeline">
          <li v-for="(step, i) in task.progress" :key="i">
            <Check v-if="task.state === 'done' && i === task.progress.length - 1" />
            <i v-else class="step" :class="{ live: task.state === 'working' && i === task.progress.length - 1 }"></i>
            {{ step }}
          </li>
        </ul>
      </section>
    </article>
  </ElDrawer>
</template>
