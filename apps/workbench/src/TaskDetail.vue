<script setup lang="ts">
import { computed } from 'vue'
import { ElDialog } from 'element-plus'
import { Check, Paperclip, X } from '@lucide/vue'
import { taskRef } from './task-ref'
import { blocked, retryHint, label, needsAction, needsRunner, ready, type Task } from './demo'
import { siteStep } from './site-preview'

const props = defineProps<{ task?: Task | null; open?: boolean }>()
const step = computed(() => props.task && siteStep(props.task))
defineEmits<{ close: []; action: [task: Task] }>()
</script>

<template>
  <ElDialog :model-value="!!task || !!open" align-center width="min(600px, 92%)" :show-close="false" title="任务详情"
    class="selection task-detail" destroy-on-close @update:model-value="$emit('close')">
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
        <p v-if="needsRunner(task)">原执行资源已变化，请在任务列表中重新选择本地执行机。</p>
        <p v-else-if="step">{{ step.hint }}<template v-if="step.kind === 'update'">，仅更新{{ task.project?.name }}的报障机</template>。</p>
        <p v-else-if="task.state === 'needsMachine'">请选择出现问题的现场机器，方便按原步骤复现。</p>
        <p v-else-if="blocked(task)">{{ blocked(task) }}</p>
        <p v-else-if="task.missing && !task.supplement?.trim()">{{ task.missing }}，请在任务行补充信息。</p>
        <p v-else-if="task.missing">{{ task.attempts?.length ? retryHint(task) + '。' : '' }}请在任务行继续处理。</p>
        <p v-else-if="retryHint(task) && retryHint(task) !== task.result">{{ retryHint(task) }}</p>
        <p v-if="task.result">{{ task.result }}</p>
        <button v-if="task.cancel" class="soft-btn" @click="task.cancel()">取消任务</button>
        <button v-else-if="!needsRunner(task) && step" class="primary" :disabled="step.kind === 'wait'" @click="$emit('action', task)">{{ step.text }}</button>
        <button v-else-if="ready(task)" class="primary" @click="$emit('action', task)">去发布</button>
        <button v-else-if="!task.missing && !blocked(task) && !needsRunner(task) && needsAction(task)" class="primary" @click="$emit('action', task)">
          {{ task.stopped ? '继续处理' : task.state === 'failed' ? '重新处理' : '选择现场机器' }}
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
      <div class="task-machines">
        <section aria-label="本地执行机">
          <h3>本地执行机<template v-if="task.attempts && task.attempts.at(-1)?.execution !== task.execution"> · 下次使用</template></h3>
          <p>{{ task.execution.name }} · {{ task.execution.developer }}</p>
          <p>{{ task.execution.account }}</p>
          <p>{{ task.execution.folder }} · 本盘上限 {{ task.execution.limit }} GB</p>
        </section>
        <section v-if="task.machine" aria-label="现场机器">
          <h3>现场机器</h3><p>{{ task.machine }}</p>
          <p>现场执行器只接收指令并回传结果</p>
        </section>
      </div>
      <section v-if="task.line || task.attempts">
        <h3>执行记录 · 离线示例</h3>
        <p>{{ taskRef(task.id).branch }}</p>
        <p v-if="task.line && task.state === 'done'">
          独立评审与测试 · {{ taskRef(task.id).commit }} · 正常路径和边界检查通过
        </p>
        <details v-for="(attempt, index) in task.attempts" :key="index">
          <summary>尝试 {{ index + 1 }} · {{ attempt.execution.name }} · {{ attempt.outcome || label(task) }}</summary>
          <p v-if="attempt.checked">独立评审和测试核对同一提交：{{ attempt.saved }} · 检查通过</p>
          <p>工作区 {{ attempt.workspace }}</p>
          <p><template v-if="attempt.execution !== task.execution">账号 {{ attempt.execution.account }} · </template>起点 {{ attempt.basis }} · 保存提交 {{ attempt.saved }}</p>
        </details>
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
    <slot v-else />
  </ElDialog>
</template>

<style scoped>
summary { cursor: pointer; padding-block: 6px; }
details p { font-size: 13px; }
</style>
