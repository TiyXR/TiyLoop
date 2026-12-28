<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElDialog } from 'element-plus'
import { ChevronDown, Plus, X } from '@lucide/vue'
import { checkLine, compareNumbers, createLine, currentRelease, suggestLine } from './maintenance'
import type { Line, Product, Version } from './demo'

const props = defineProps<{ product: Product; line: Line }>()
const emit = defineEmits<{ select: [line: Line]; created: [line: Line] }>()
const open = ref(false)
const code = ref('')
const base = ref<Version>()
// The closing dialog stays mounted briefly after its line joins the list.
const error = computed(() => open.value ? checkLine(props.product, code.value.trim()) : '')
const options = computed(() => [...props.product.lines]
  .sort((a, b) => compareNumbers(b.code, a.code))
  .map(line => {
    const current = currentRelease(props.product, line)
    const status = current ? '当前 ' + current.version : '首发 ' + line.code + '.0'
    return { line, label: line.code + ' · ' + status }
  }))
const selected = computed({
  get: () => props.line.code,
  set: code => {
    const line = props.product.lines.find(item => item.code === code)
    if (line) emit('select', line)
  },
})

function start() {
  code.value = suggestLine(props.product)
  base.value = currentRelease(props.product, props.line)?.version ?? props.line.base ?? props.product.releases[0].version
  open.value = true
}

function submit() {
  if (!open.value || !base.value || error.value) return
  const line = createLine(props.product, code.value.trim(), base.value)
  if (!line) return
  open.value = false
  emit('created', line)
}
</script>

<template>
  <div class="line-bar">
    <label class="line-select">
      <span>维护线</span>
      <select v-model="selected" aria-label="目标维护线">
        <option v-for="option in options" :key="option.line.code" :value="option.line.code">
          {{ option.label }}
        </option>
      </select>
      <ChevronDown />
    </label>
    <button class="text-link" @click="start"><Plus />新建维护线</button>
  </div>

  <ElDialog v-model="open" title="新建维护线" width="min(420px, 92%)" class="selection"
    align-center destroy-on-close :show-close="false">
    <template #header="{ titleId }">
      <strong :id="titleId">新建维护线</strong>
      <button class="icon-btn" aria-label="关闭新建维护线" @click="open = false"><X /></button>
    </template>
    <p class="selection-title">{{ product.name }}</p>
    <form class="new-line" @submit.prevent="submit">
      <label>基于版本
        <select v-model="base">
          <option v-for="r in product.releases" :key="r.version" :value="r.version">{{ r.version }}</option>
        </select>
      </label>
      <label>维护线编号
        <input v-model="code" placeholder="例如 2.7.0" autocomplete="off" :aria-invalid="!!error"
          aria-describedby="line-preview" @focus="($event.target as HTMLInputElement).select()">
      </label>
      <p v-if="error" id="line-preview" class="line-error" role="alert">{{ error }}</p>
      <p v-else id="line-preview" role="status">首发版本 {{ code.trim() }}.0</p>
      <div class="line-buttons">
        <button type="button" class="soft-btn" @click="open = false">取消</button>
        <button type="submit" class="primary" :disabled="!!error || !base">创建并切换</button>
      </div>
    </form>
  </ElDialog>
</template>
