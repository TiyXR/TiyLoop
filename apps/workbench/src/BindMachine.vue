<script setup lang="ts">
import { computed } from 'vue'
import { ElDialog } from 'element-plus'
import { ChevronRight, Laptop, X } from '@lucide/vue'
import { initialSettings, inspect, machines } from './resources'

defineEmits<{ choose: [id: string]; close: [] }>()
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
    <p class="detail-path">选择已登记的个人设备</p>
    <ul v-if="rows.length" class="resources-list">
      <li v-for="{ machine, reason } in rows" :key="machine.id">
        <button :disabled="!!reason" @click="$emit('choose', machine.id)">
          <Laptop />
          <span>
            <strong>{{ machine.name }}</strong>
            <span v-if="reason" class="machine-note">{{ reason }}</span>
          </span>
          <ChevronRight v-if="!reason" />
        </button>
      </li>
    </ul>
    <p v-else class="no-machines">已绑定所有个人设备</p>
  </ElDialog>
</template>
