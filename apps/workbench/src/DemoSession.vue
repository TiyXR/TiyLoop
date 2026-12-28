<script setup lang="ts">
import { ref } from 'vue'
import { ElDialog } from 'element-plus'
import { parallel } from './catalog'
import { developer } from './resources'

const emit = defineEmits<{ close: [] }>()
const limit = ref(parallel.value)
function setup() {
  if (!Number.isSafeInteger(limit.value) || limit.value < 1) return
  parallel.value = limit.value
  step.value = 'login'
}
const titles = { menu: '演示账号', setup: '首次设置', login: '登录', expired: '会话已过期', out: '已退出登录' }
const step = ref<keyof typeof titles>('menu')
</script>

<template>
  <ElDialog :model-value="true" class="selection" :title="titles[step]" width="min(384px, 92%)"
    align-center :show-close="false" :close-on-click-modal="false" :close-on-press-escape="step === 'menu' || step === 'setup'"
    @update:model-value="emit('close')">
    <template #header="{ titleId }"><strong :id="titleId" aria-live="polite">{{ titles[step] }}</strong></template>
    <p class="detail-path">TiyLoop · {{ developer.name }} · 仅用示例身份</p>
    <div v-if="step === 'menu'">
      <button class="side-link" @click="step = 'setup'">首次设置</button>
      <button class="side-link" @click="step = 'expired'">模拟会话过期</button>
      <button class="side-link" @click="step = 'out'">退出登录</button>
    </div>
    <form v-else-if="step === 'setup'" id="initial-setup" class="settings" @submit.prevent="setup">
      <p>将{{ developer.name }}设为示例平台管理员，保留当前数据。</p>
      <label class="limit">并行任务上限<input v-model.number="limit" required min="1" type="number"></label>
    </form>
    <p v-else-if="step === 'expired'">草稿已保留。请重新登录后继续。</p>
    <p v-else>使用示例身份返回工作台，保留当前草稿。</p>
    <template #footer>
      <button v-if="step === 'menu' || step === 'setup'" class="soft-btn" @click="emit('close')">返回演示</button>
      <button v-if="step === 'setup'" class="primary" form="initial-setup">完成设置</button>
      <button v-else-if="step !== 'menu'" class="primary" @click="emit('close')">{{ step === 'expired' ? '重新登录' : '登录' }}</button>
    </template>
  </ElDialog>
</template>
