import { computed, reactive, ref } from 'vue'

// Synthetic inventory returned for the signed-in developer in this offline preview.
export const developer = { id: 'lin', name: '林舟' }
const required = 12
type Volume = { drive: string; free: number; used: number; folders: string[] }
type Allocation = { folder: string; limit: number }
export type Settings = { account: string; volumes: Record<string, Allocation> }
export type Machine = {
  owner: string; id: string; name: string; online: boolean; accounts: string[]
  disks: Volume[]; binding?: Settings
}
export type Assignment = {
  developer: string; id: string; name: string; account: string; folder: string; limit: number
}

function disk(drive: string, free: number, used: number): Volume {
  return { drive, free, used, folders: ['开发工作区', '自动化测试'].map(name => drive + ':\\' + name) }
}

export function initialSettings(machine: Machine): Settings {
  const volumes: Settings['volumes'] = {}
  machine.disks.forEach((volume, i) => {
    volumes[volume.drive] = { folder: i ? '' : volume.folders[0], limit: 160 }
  })
  return { account: machine.accounts[0] ?? '', volumes }
}

const inventory: Machine[] = [
  { owner: 'lin', id: 'dev', name: '开发主机', online: true, accounts: ['Codex · 研发', 'Codex · 测试'],
    disks: [disk('D', 256, 48), disk('F', 430, 0)] },
  { owner: 'lin', id: 'qa', name: '测试工作站', online: true, accounts: ['Codex · 测试'],
    disks: [disk('F', 86, 32)] },
  { owner: 'lin', id: 'mobile', name: '笔记本', online: false, accounts: ['Codex · 研发'],
    disks: [disk('D', 80, 20)] },
  { owner: 'lin', id: 'build', name: '构建主机', online: true, accounts: ['Codex · 构建'],
    disks: [disk('E', 300, 0)] },
  { owner: 'lin', id: 'spare', name: '备用机', online: true, accounts: [], disks: [disk('D', 85, 0)] },
  { owner: 'other', id: 'other', name: '他人的电脑', online: true, accounts: ['其他账号'], disks: [disk('D', 90, 0)] },
]
for (const machine of inventory) {
  if (machine.id !== 'build' && machine.id !== 'spare') machine.binding = initialSettings(machine)
}
export const machines = reactive(inventory.filter(m => m.owner === developer.id))
export const registration = ref<'idle' | 'waiting' | 'desktop' | 'account' | 'ready'>('idle')

export function registerExample() {
  if (registration.value !== 'idle') return
  registration.value = 'waiting'
  window.setTimeout(() => { registration.value = 'desktop' }, 1100)
  window.setTimeout(() => { registration.value = 'account' }, 2200)
  window.setTimeout(() => {
    machines.push({
      owner: developer.id, id: 'local', name: '本地工作站', online: true,
      accounts: ['Codex · 研发'], disks: [disk('D', 120, 0)],
    })
    registration.value = 'ready'
  }, 3300)
}

export const defaultId = ref('dev')

export function available(disk: Volume, limit: number) {
  return Math.max(0, Math.min(disk.free, limit - disk.used))
}

export function check(machine: Machine, config: Settings) {
  if (!machine.online) return '已离线'
  if (!machine.accounts.length) return 'AI 账号未登录'
  if (!machine.accounts.includes(config.account)) return '请选择本机已登录的 AI 账号'
  let enabled = false
  for (const disk of machine.disks) {
    const { folder, limit } = config.volumes[disk.drive]
    if (!folder) continue
    enabled = true
    if (!disk.folders.includes(folder)) return disk.drive + ' 盘文件夹不可用'
    if (!Number.isSafeInteger(limit) || limit < Math.max(1, disk.used)) {
      return disk.drive + ' 盘上限应为不小于 ' + Math.max(1, disk.used) + ' GB 的整数'
    }
  }
  return enabled ? '' : '请至少选择一个工作文件夹'
}

export function inspect(machine: Machine, config = machine.binding) {
  if (!config) return { reason: '尚未绑定' }
  const reason = check(machine, config)
  if (reason) return { reason }
  for (const disk of machine.disks) {
    const { folder, limit } = config.volumes[disk.drive]
    const free = available(disk, limit)
    if (!folder || free < required) continue
    const assignment: Assignment = {
      developer: developer.name, id: machine.id, name: machine.name, account: config.account, folder, limit,
    }
    return { reason: '', assignment, free }
  }
  return { reason: '空间不足，单盘需 ' + required + ' GB' }
}

export const boundMachines = computed(() => machines.filter(m => m.binding).map(machine => {
  const { reason, free } = inspect(machine)
  return { machine, reason, free }
}))

export function selectedMachine(id?: string) {
  return machines.find(m => m.id === (id ?? defaultId.value) && m.binding)
}
