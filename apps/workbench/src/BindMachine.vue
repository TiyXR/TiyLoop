<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElDialog } from 'element-plus'
import { ChevronRight, Laptop, X } from '@lucide/vue'
import { initialSettings, inspect, machines, registerExample, registration } from './resources'

defineEmits<{ choose: [id: string]; close: [] }>()
const materials = ref(false)
const progress = {
  idle: '', waiting: '等待自动登记', desktop: '后台可用 · 等待桌面',
  account: '后台可用 · 桌面可用 · 等待 AI 账号', ready: '本地工作站已登记 · 账号就绪',
}
const rows = computed(() => machines.filter(m => !m.binding).map(machine => {
  const { reason } = inspect(machine, initialSettings(machine))
  return { machine, reason }
}))
</script>

<template>
  <ElDialog class="selection bind-machine" :model-value="true" align-center width="min(440px, 92%)"
    :show-close="false" title="绑定执行机" @update:model-value="$emit('close')">
    <template #header="{ titleId }">
      <strong :id="titleId">绑定执行机</strong>
      <button class="icon-btn" aria-label="关闭选择" @click="$emit('close')"><X /></button>
    </template>
    <div v-if="registration === 'idle'" class="registration">
      <button v-if="!materials" class="text-link" @click="materials = true">添加本地执行机</button>
      <template v-else>
        <strong>安装材料 · Windows 本地执行机</strong>
        <p>示例安装包含后台服务和桌面程序。仅模拟安装和自动登记，不下载文件。</p>
        <button class="primary" @click="registerExample">模拟安装</button>
      </template>
    </div>
    <p v-else role="status" class="registration">{{ progress[registration] }}</p>
    <p class="detail-path">选择已登记的个人设备</p>
    <ul v-if="rows.length" class="resources-list">
      <li v-for="{ machine, reason } in rows" :key="machine.id">
        <button :disabled="!!reason" @click="$emit('choose', machine.id)">
          <Laptop />
          <span>
            <strong>{{ machine.name }}</strong>
            <span class="machine-note">{{ machine.online ? '后台可用 · 桌面可用 · ' : '' }}{{ reason || '账号就绪' }}</span>
          </span>
          <ChevronRight v-if="!reason" />
        </button>
      </li>
    </ul>
    <p v-else class="no-machines">已绑定所有个人设备</p>
  </ElDialog>
</template>

<style scoped>
.registration { margin-bottom: 16px; line-height: 1.65; }
.registration p { margin: 6px 0 12px; color: var(--muted); }
</style>
