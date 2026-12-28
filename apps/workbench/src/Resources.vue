<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElDrawer } from 'element-plus'
import { ArrowLeft, Check, ChevronRight, HardDrive, Laptop, Plus, Settings2, X } from '@lucide/vue'
import { available, check, defaultId, developer, initialSettings, inspect, machines, type Machine, type Settings } from './resources'

const props = defineProps<{ choosing: boolean; selected?: string }>()
const emit = defineEmits<{ close: []; choose: [id: string] }>()
const screen = ref<'pick' | 'manage' | 'bind'>(props.choosing ? 'pick' : 'manage')
const editing = ref<Machine>()
const config = ref<Settings>()
const makeDefault = ref(false)
const saved = ref('')
const title = computed(() => editing.value?.name ?? ({
  pick: '选择本地执行机', manage: '我的资源', bind: '绑定执行机',
})[screen.value])
const rows = computed(() => machines.filter(m => !!m.binding === (screen.value !== 'bind')).map(machine => {
  const { reason, free } = inspect(machine, machine.binding ?? initialSettings(machine))
  return { machine, reason, free }
}))
const error = computed(() => editing.value && config.value ? check(editing.value, config.value) : '')
const canBack = computed(() => editing.value || screen.value === 'bind' || (props.choosing && screen.value === 'manage'))

function back() {
  saved.value = ''
  if (editing.value) editing.value = undefined
  else screen.value = screen.value === 'bind' ? 'manage' : 'pick'
}

function select(machine: Machine) {
  if (screen.value === 'pick') {
    if (inspect(machine).assignment) emit('choose', machine.id)
    return
  }
  saved.value = ''
  editing.value = machine
  makeDefault.value = defaultId.value === machine.id
  const copy = initialSettings(machine)
  if (machine.binding) {
    copy.account = machine.binding.account
    for (const drive of Object.keys(copy.volumes)) copy.volumes[drive] = { ...machine.binding.volumes[drive] }
  }
  config.value = copy
}

function save() {
  const machine = editing.value
  if (!machine || !config.value || error.value) return
  saved.value = machine.name + (machine.binding ? '设置已保存' : '已绑定')
  machine.binding = config.value
  if (makeDefault.value) defaultId.value = machine.id
  editing.value = undefined
  screen.value = 'manage'
}
</script>

<template>
  <ElDrawer :model-value="true" size="min(440px, 100%)" :show-close="false" :title="title"
    class="task-detail resources" @update:model-value="emit('close')">
    <template #header="{ titleId }">
      <button v-if="canBack" class="icon-btn" aria-label="返回" @click="back"><ArrowLeft /></button>
      <strong :id="titleId">{{ title }}</strong>
      <button class="icon-btn" aria-label="关闭资源" @click="emit('close')"><X /></button>
    </template>
    <form v-if="editing && config" class="settings" @submit.prevent="save">
      <p class="detail-path">{{ developer.name }} · 本地开发与测试</p>
      <label>AI 账号
        <select v-model="config.account">
          <option v-for="account in editing.accounts" :key="account">{{ account }}</option>
        </select>
      </label>
      <fieldset v-for="disk in editing.disks" :key="disk.drive">
        <legend><HardDrive />{{ disk.drive }} 盘</legend>
        <p>磁盘剩余 {{ disk.free }} GB · 已占用 {{ disk.used }} GB</p>
        <label>工作文件夹
          <select v-model="config.volumes[disk.drive].folder" :aria-label="disk.drive + ' 盘工作文件夹'">
            <option value="">不使用此盘</option>
            <option v-for="folder in disk.folders" :key="folder">{{ folder }}</option>
          </select>
        </label>
        <template v-if="config.volumes[disk.drive].folder">
          <label class="limit">容量上限
            <input v-model.number="config.volumes[disk.drive].limit" :aria-label="disk.drive + ' 盘容量上限'"
              type="number" :min="Math.max(1, disk.used)" required> GB
          </label>
          <p v-if="!error" class="remaining">可供任务使用 {{ available(disk, config.volumes[disk.drive].limit) }} GB</p>
        </template>
      </fieldset>
      <label v-if="editing.id !== defaultId" class="default-choice">
        <input v-model="makeDefault" type="checkbox">设为默认执行机
      </label>
      <p v-if="error" class="validation" role="alert">{{ error }}</p>
      <p v-else-if="inspect(editing, config).reason" class="capacity-note">{{ inspect(editing, config).reason }}</p>
      <div class="resource-actions">
        <button type="button" class="soft-btn" @click="back">取消</button>
        <button class="primary" :disabled="!!error">{{ editing.binding ? '保存设置' : '确认绑定' }}</button>
      </div>
    </form>
    <template v-else>
      <p class="detail-path">{{ developer.name }} ·
        {{ screen === 'pick' ? '只为本次任务选择' : screen === 'bind' ? '选择已登记的个人设备' : '本地开发与测试' }}
      </p>
      <p v-if="saved" class="remaining" role="status">{{ saved }}</p>
      <ul class="resources-list">
        <li v-for="{ machine, reason, free } in rows" :key="machine.id">
          <button :disabled="!!reason && (screen !== 'manage' || !machine.online)"
            :aria-pressed="screen === 'pick' ? machine.id === (selected ?? defaultId) : undefined"
            @click="select(machine)">
            <Laptop />
            <span>
              <strong>{{ machine.name }}</strong><small v-if="machine.id === defaultId">默认</small>
              <span class="machine-note">{{ reason || '可用 ' + free + ' GB' }}</span>
            </span>
            <ChevronRight v-if="screen !== 'pick'" />
            <Check v-else-if="machine.id === (selected ?? defaultId)" />
          </button>
        </li>
      </ul>
      <button v-if="screen === 'pick'" class="text-link" @click="screen = 'manage'"><Settings2 />管理我的资源</button>
      <button v-if="screen === 'manage'" class="text-link" @click="screen = 'bind'; saved = ''"><Plus />绑定执行机</button>
    </template>
  </ElDrawer>
</template>
