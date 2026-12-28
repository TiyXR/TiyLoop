<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { ArrowUp, Check, ListChecks, Paperclip, Plus, X } from '@lucide/vue'
import MachineSelect from './MachineSelect.vue'
import { emptyDraft, type Draft } from './demo'
import { boundMachines, inspect, selectedMachine } from './resources'

import type { MachineOption } from './requirement-api'

const props = defineProps<{ project: boolean; draftId: string; drafts: Map<string, Draft>; base?: string; locked?: boolean
  verification?: { machines: MachineOption[]; defaultId?: string; reason?: string; pending: boolean }
}>()
const emit = defineEmits<{ submit: [value: Draft, accepted: () => void]; manage: [] }>()
const draft = ref(props.drafts.get(props.draftId) ?? emptyDraft())
const selected = computed(() => draft.value.runnerId ?? props.verification?.defaultId)
const machine = computed(() => selectedMachine(draft.value.runnerId))
const unavailable = computed(() => {
  if (props.verification) {
    if (props.verification.reason) return props.verification.reason
    const choice = props.verification.machines.find(m => m.id === selected.value)
    return choice ? choice.reason : '请选择本地执行机'
  }
  if (machine.value) return inspect(machine.value).reason
  if (!boundMachines.value.length) return '请先绑定本地执行机'
  return draft.value.runnerId ? '原执行机已移除，请重新选择' : '请选择本地执行机'
})
const picker = ref<HTMLInputElement>()
const fields = ref<HTMLInputElement[]>([])
const input = ref<HTMLTextAreaElement>()
const form = ref<HTMLFormElement>()
const submittedHeight = ref(0)
let reset: number | undefined
onUnmounted(() => window.clearTimeout(reset))
const invalid = ref(false)
const hint = computed(() => props.verification ? '描述要验证的需求' : props.project
  ? '描述遇到的问题，例如「更新后无法打印出库单」'
  : props.base ? '想在 ' + props.base + ' 上修复或改进什么？' : '想增加什么功能？例如「报表支持按月份导出」')

watch(draft, value => {
  if (value.text.trim()) invalid.value = false
  props.drafts.set(props.draftId, value)
}, { deep: true, immediate: true, flush: 'sync' })

function attach() {
  const files = picker.value?.files
  if (!files || !picker.value) return
  const names = Array.from(files, file => file.name)
  draft.value.attachments = [...new Set([...draft.value.attachments, ...names])]
  picker.value.value = ''
}

async function addCondition() {
  if (props.verification && draft.value.conditions.length >= 50) return
  draft.value.conditions.push('')
  await nextTick()
  fields.value.at(-1)?.focus()
}

function submit() {
  if (submittedHeight.value || props.verification?.pending || props.locked || unavailable.value) return
  if (!draft.value.text.trim()) {
    invalid.value = true
    input.value?.focus()
    return
  }
  // Keep the draft if another window gets the line first.
  emit('submit', draft.value, () => {
    if (!form.value) return
    submittedHeight.value = form.value.offsetHeight
    reset = window.setTimeout(() => { submittedHeight.value = 0 }, 850)
    draft.value = emptyDraft()
    input.value?.focus()
  })
}
</script>

<template>
  <form ref="form" class="composer" :style="{ minHeight: submittedHeight + 'px' }" @submit.prevent="submit">
    <textarea ref="input" v-model="draft.text" rows="2" :disabled="verification?.pending" :aria-label="project ? '描述问题' : '描述需求'"
      :aria-invalid="invalid" :placeholder="hint" @keydown.ctrl.enter.prevent="submit"
      @keydown.meta.enter.prevent="submit" />
    <p v-if="invalid" class="validation" role="alert">{{ project ? '请先描述遇到的问题' : verification ? '请先描述要验证的需求' : '请先描述想实现的功能' }}</p>
    <div v-if="draft.conditions.length" class="conditions">
      <div v-for="(_, i) in draft.conditions" :key="i" class="condition">
        <span>{{ i + 1 }}.</span>
        <input ref="fields" v-model="draft.conditions[i]" :disabled="verification?.pending" :aria-label="'完成条件 ' + (i + 1)"
          placeholder="怎样算完成？" @keydown.enter.exact.prevent="addCondition">
        <button type="button" class="icon-btn" :disabled="verification?.pending" :aria-label="'移除完成条件 ' + (i + 1)" @click="draft.conditions.splice(i, 1)"><X /></button>
      </div>
    </div>
    <ul v-if="draft.attachments.length" class="attachments">
      <li v-for="(file, index) in draft.attachments" :key="file">
        <span>{{ file }}</span>
        <button type="button" :aria-label="'移除附件 ' + file" @click="draft.attachments.splice(index, 1)"><X /></button>
      </li>
    </ul>
    <p v-if="unavailable" class="validation" role="alert">{{ unavailable }}。</p>
    <slot name="machine-help" />
    <div class="composer-actions">
      <input v-if="!verification" ref="picker" type="file" multiple hidden @change="attach">
      <button v-if="!verification" type="button" class="soft-btn" aria-label="添加附件" @click="picker?.click()">
        <Paperclip /><span>添加附件</span>
      </button>
      <button type="button" class="soft-btn" :disabled="verification && (verification.pending || draft.conditions.length >= 50)" :aria-label="draft.conditions.length ? '再加一条' : '完成条件'" @click="addCondition">
        <Plus v-if="draft.conditions.length"/><ListChecks v-else /><span>{{ draft.conditions.length ? '再加一条' : '完成条件' }}</span>
      </button>
      <MachineSelect :selected="selected" :options="verification?.machines" :disabled="verification?.pending" @choose="draft.runnerId = $event" @manage="emit('manage')" />
      <button class="primary" type="submit" :disabled="!!submittedHeight || verification?.pending || locked || !!unavailable">
        <template v-if="submittedHeight">已提交<Check /></template>
        <template v-else>{{ verification ? (verification.pending ? '正在提交' : '提交验证') : project ? '开始处理' : '开始开发' }}<ArrowUp /></template>
      </button>
    </div>
  </form>
</template>
