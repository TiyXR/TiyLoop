<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElDialog } from 'element-plus'
import { ArrowLeft, HardDrive, Laptop, Plus, X } from '@lucide/vue'
import type { Task } from './demo'
import BindMachine from './BindMachine.vue'
import { available, boundMachines, check, defaultId, developer, initialSettings, inspect, machines, type Machine, type Settings } from './resources'

const props = defineProps<{ tasks: Task[]; returning: boolean }>()
defineEmits<{ back: [] }>()
const binding = ref(false)
const editing = ref<Machine>()
const removing = ref<Machine>()
const config = ref<Settings>()
const makeDefault = ref(false)
const saved = ref('')
const active = computed(() => new Set(props.tasks.filter(t => t.state === 'working').map(t => t.execution.id)))
const error = computed(() => editing.value && config.value ? check(editing.value, config.value) : '')

function edit(id: string) {
  const machine = machines.find(m => m.id === id)
  if (!machine || !machine.online) return
  binding.value = false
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
}

function remove() {
  const machine = removing.value
  if (!machine?.binding || active.value.has(machine.id)) return
  machine.binding = undefined
  if (machine.id === defaultId.value) defaultId.value = ''
  saved.value = '已删除「' + machine.name + '」的绑定'
  removing.value = undefined
}
</script>

<template>
  <section class="resource-page" aria-label="本地执行机">
    <div class="resource-toolbar">
      <h2>本地执行机 <span>{{ developer.name }}</span></h2>
      <button class="primary" @click="binding = true"><Plus />绑定执行机</button>
    </div>
    <ul v-if="boundMachines.length" class="bound-list">
      <li v-for="{ machine, reason, free } in boundMachines" :key="machine.id">
        <span class="device-icon" :class="{ offline: !machine.online }"><Laptop /></span>
        <div class="device-info">
          <strong>{{ machine.name }}</strong><small v-if="machine.id === defaultId">默认</small>
          <span class="machine-note">
            {{ reason || '可用 ' + free + ' GB' }}
            <span v-if="active.has(machine.id)"> · 任务执行中，结束后可删除</span>
          </span>
        </div>
        <div class="device-actions">
          <button class="soft-btn" :aria-label="'设置，' + machine.name" :disabled="!machine.online"
            @click="edit(machine.id)">设置</button>
          <button class="soft-btn unbind" :aria-label="'删除绑定，' + machine.name"
            :disabled="active.has(machine.id)" @click="removing = machine">删除绑定</button>
        </div>
      </li>
    </ul>
    <p v-else class="no-machines">还没有绑定本地执行机。绑定后就可以用它开发和测试。</p>
    <p v-if="saved" role="status" class="remaining">{{ saved }}</p>
    <button v-if="returning" class="text-link return-task" @click="$emit('back')"><ArrowLeft />返回任务</button>
  </section>

  <BindMachine v-if="binding" @choose="edit" @close="binding = false" />
  <ElDialog class="selection resource-editor" :model-value="!!editing" align-center width="min(480px, 92%)"
    :title="editing?.name" :show-close="false" destroy-on-close :close-on-click-modal="false"
    @update:model-value="editing = undefined">
    <template #header="{ titleId }">
      <strong :id="titleId">{{ editing?.name }}</strong>
      <button class="icon-btn" aria-label="关闭设置" @click="editing = undefined"><X /></button>
    </template>
    <form v-if="editing && config" id="machine-settings" class="settings" @submit.prevent="save">
      <p class="detail-path">{{ developer.name }} · 后台可用 · 桌面可用 · 账号就绪</p>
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
    </form>
    <template #footer>
      <button class="soft-btn" @click="editing = undefined">取消</button>
      <button form="machine-settings" class="primary" :disabled="!!error">{{ editing?.binding ? '保存设置' : '确认绑定' }}</button>
    </template>
  </ElDialog>
  <ElDialog class="selection remove-binding" :model-value="!!removing" align-center width="min(440px, 92%)"
    title="删除绑定" :show-close="false" destroy-on-close @update:model-value="removing = undefined">
    <template #header="{ titleId }">
      <strong :id="titleId">删除「{{ removing?.name }}」的绑定？</strong>
    </template>
    <template v-if="removing">
      <p>将移除这台执行机的账号关联、工作目录和容量设置。可以重新绑定。</p>
      <p>保留本机文件、AI 账号、已安装的程序和任务历史。</p>
      <p v-if="removing.id === defaultId">这是默认执行机。下次提交前需要重新选机。</p>
    </template>
    <template #footer>
      <button class="soft-btn" @click="removing = undefined">取消</button>
      <button class="primary" :disabled="!removing || active.has(removing.id)" @click="remove">确认删除绑定</button>
    </template>
  </ElDialog>
</template>
