import { reported } from './site-machines'
import { reactive, ref } from 'vue'
import { currentRelease, lineFor } from './maintenance'
import { taskRef } from './task-ref'
import { lineActivity, writeLine } from './line-lock'
import { inspect, machines, selectedMachine, type Assignment } from './resources'

export type MaintenanceLine = `${number}.${number}.${number}`
export type Version = `${MaintenanceLine}.${number}`

export interface Project {
  name: string
  machines: string[]
  installations: Version[]
}

export interface Release {
  version: Version
  changes: { title: string; taskId?: number }[]
}

export interface Line {
  code: MaintenanceLine
  base?: Version
  publishing?: Release
}

export interface Product {
  name: string
  color: 'violet' | 'teal' | 'coral'
  projects: Project[]
  lines: Line[]
  releases: Release[]
  updating?: { version: Version; sites: string[] }
}

export const products = reactive<Product[]>([
  {
    name: '云仓管理', color: 'violet',
    lines: [{ code: '2.6.2', base: '2.6.1.1' }, { code: '2.6.1', base: '2.5.8.0' }, { code: '2.5.8' }],
    projects: [
      { name: '杭州中心仓', machines: ['一号工作台', '二号工作台'], installations: ['2.6.1.1', '2.6.1.0'] },
      { name: '宁波配送仓', machines: ['出库工作台'], installations: ['2.6.1.0', '2.5.8.0'] },
      { name: '苏州中转仓', machines: ['入库工作台'], installations: ['2.6.1.1', '2.5.8.0'] },
    ],
    releases: [
      { version: '2.6.1.1', changes: [{ title: '库存明细显示批次号', taskId: 12 }] },
      { version: '2.6.1.0', changes: [{ title: '支持多仓库存调拨' }] },
      { version: '2.5.8.0', changes: [{ title: '优化出库单打印速度' }] },
    ],
  },
  {
    name: '门店助手', color: 'teal',
    lines: [{ code: '1.8.3', base: '1.8.2.0' }, { code: '1.8.2' }],
    projects: [
      { name: '湖滨店', machines: ['前台收银机'], installations: ['1.8.3.1', '1.8.3.0'] },
      { name: '新城店', machines: [], installations: ['1.8.3.0'] },
      { name: '万象城店', machines: ['一号收银机', '二号收银机'], installations: ['1.8.3.0', '1.8.2.0'] },
    ],
    releases: [
      { version: '1.8.3.1', changes: [{ title: '优化小票打印排版' }] },
      { version: '1.8.3.0', changes: [{ title: '支持查询交班记录' }] },
      { version: '1.8.2.0', changes: [{ title: '显示门店今日销售额' }] },
    ],
  },
  {
    name: '协同办公', color: 'coral',
    lines: [{ code: '3.1.4' }],
    projects: [
      { name: '运营中心', machines: ['前台电脑'], installations: ['3.1.4.9', '3.1.4.8'] },
    ],
    releases: [
      { version: '3.1.4.9', changes: [{ title: '支持按部门查询' }] },
      { version: '3.1.4.8', changes: [{ title: '新增会议提醒' }] },
    ],
  },
])

export type State = 'needsMachine' | 'needsRepair' | 'needsPatch' | 'needsUpdate' | 'failed' | 'working' | 'waiting' | 'done'
export type Page = 'tasks' | 'features' | 'products' | 'projects' | 'releases' | 'machines' | 'deployments' | 'inbox' | 'resources'
export type Draft = { text: string; conditions: string[]; attachments: string[]; runnerId?: string }

export interface Task extends Draft {
  id: number
  product: Product
  project: Project | null
  line?: Line
  startVersion?: Version
  state: State
  time: string
  machine?: string
  execution: Assignment
  localFix?: string
  fix?: { base: Version; summary: string; version?: Version }
  progress: string[]
  result?: string
  missing?: string
  supplement?: string
  attempts?: Attempt[]
  cancel?: () => void
  stopped?: boolean
}

export function isDelivery(task: Task) {
  return (task.state === 'needsMachine' && !!task.project && task.project.machines.length <= 1) ||
    task.state === 'needsRepair' || task.state === 'needsPatch' || task.state === 'needsUpdate'
}

export function needsAction(task: Task) {
  return !!task.missing || task.state === 'needsMachine' || task.state === 'failed' || isDelivery(task)
}

export function recheckReason(task: Task) {
  if (!task.project || !task.startVersion || task.fix?.version) return ''
  if (reported(task)?.installed !== task.startVersion) return '现场版本已变化'
  const line = lineFor(task.product, task.startVersion)
  return task.state === 'needsPatch' && currentRelease(task.product, line)?.version !== task.fix?.base
    ? '版本有变化，需重新验证修复' : ''
}

export function canChooseRunner(task: Task) {
  if (task.missing) return true
  if (task.state === 'needsPatch') return !!recheckReason(task)
  return !task.fix?.version && ['failed', 'needsMachine', 'needsRepair'].includes(task.state)
}

export function needsRunner(task: Task) {
  if (!canChooseRunner(task)) return false
  const machine = selectedMachine(task.execution.id)
  const next = machine && inspect(machine).assignment
  return !next || next.folder !== task.execution.folder || next.account !== task.execution.account ||
    next.limit !== task.execution.limit
}

export function subject(task: Task) {
  return task.text.split('\n', 1)[0]
}

export function releasedIn(task: Task) {
  return task.product.releases.find(r => r.changes.some(c => c.taskId === task.id))?.version
}

export function publishing(task: Task) {
  return task.line?.publishing?.changes.some(c => c.taskId === task.id)
}

export function ready(task: Task) {
  return !!task.line && !task.project && task.state === 'done' && !releasedIn(task) && !publishing(task)
}

export function label(task: Task) {
  if (task.state === 'done') {
    if (task.project) return '已解决'
    if (publishing(task)) return '发布中'
    const version = releasedIn(task)
    return version ? '已发布 ' + version : '待发布'
  }
  if (task.state === 'needsMachine') return '待补充'
  if (task.state === 'needsRepair') return '待修复'
  if (task.state === 'needsPatch') return '待发布补丁'
  if (task.state === 'needsUpdate') return '待现场复测'
  if (task.missing) return task.supplement?.trim() ? '待继续' : '待补充'
  if (task.state === 'failed') return task.stopped ? '已停止' : '未解决'
  return task.progress.at(-1) ?? '处理中'
}

export function emptyDraft(): Draft {
  return { text: '', conditions: [], attachments: [] }
}

export function draftKey(product: Product, project: Project | null, line?: Line) {
  return JSON.stringify(project ? [product.name, project.name] : [product.name, null, line?.code])
}

function samples(): Task[] {
  const [warehouse, shop] = products
  const [hangzhou, ningbo] = warehouse.projects
  const base = { ...emptyDraft(), product: warehouse, project: hangzhou, execution: inspect(machines[0]).assignment! }
  return [
    { ...base, id: 1, text: '出库单打印时出现空白页', time: '10:42', state: 'needsMachine',
      progress: ['已收到问题'], attachments: ['打印预览.png'], localFix: '已调整本机打印设置' },
    { ...base, id: 2, text: '扫码入库后，库存数量没有更新', time: '10:16', state: 'waiting',
      machine: '二号工作台', startVersion: '2.6.1.0', missing: '采集中断，缺少扫码步骤，无法恢复',
      progress: ['已核对现场版本', '现场回传中断，已确认停止'] },
    { ...base, id: 3, text: '批量导出盘点表时软件闪退', time: '09:35', state: 'needsPatch',
      machine: '一号工作台', startVersion: '2.6.1.1', fix: { base: '2.6.1.1', summary: '修复批量导出盘点表时的闪退' },
      progress: ['现场执行器已回传版本 2.6.1.1 和导出异常', '开发主机已分析并修复闪退', '评审与测试通过'] },
    { ...base, id: 4, text: '库存明细中缺少批次号', time: '昨天', state: 'done',
      progress: ['已找回批次字段', '已核对库存明细'], result: '库存明细已显示批次号，抽查的 5 条记录与入库单一致。' },
    { ...base, id: 5, text: '退货单无法保存', time: '昨天', state: 'done',
      progress: ['已修复退货单保存', '已在原机复测'], result: '已成功保存退货单，重新打开后内容完整。' },
    { ...base, id: 6, text: '同一条码被重复计入库存', time: '周一', state: 'done',
      progress: ['已修复重复计数', '已复测连续扫码'], result: '连续扫描同一条码，库存只增加一次。' },
    { ...base, id: 7, text: '拣货单上的库位顺序不正确', project: ningbo, time: '09:12',
      state: 'failed', startVersion: '2.6.1.0', machine: '出库工作台', progress: ['已更新排序规则'], result: '现场复测时，跨区域的库位仍然排在一起。' },
    { ...base, id: 13, text: '库存明细看不到批次号', project: ningbo, time: '昨天', state: 'needsUpdate',
      machine: '出库工作台', startVersion: '2.6.1.0', fix: { base: '2.6.1.0', summary: '库存明细显示批次号', version: '2.6.1.1' },
      progress: ['已核对现场版本 2.6.1.0', '已有补丁 2.6.1.1 包含修复'] },
    { ...base, id: 14, text: '查看库存时批次号缺失', time: '昨天', state: 'needsUpdate',
      machine: '二号工作台', startVersion: '2.6.1.1', fix: { base: '2.6.1.0', summary: '库存明细显示批次号', version: '2.6.1.1' },
      progress: ['已有补丁 2.6.1.1 包含修复', '已核实装有 2.6.1.1，待原机复测'] },
    { ...base, id: 8, text: '盘点表支持按货架分组导出', project: null, line: warehouse.lines[0], state: 'waiting', time: '昨天',
      missing: '请补充空货架的显示要求', progress: ['已确认分组方式'], conditions: ['每个货架分组单独小计', '显示整仓合计'] },
    { ...base, id: 9, text: '小票底部的门店名称显示不全', product: shop, project: shop.projects[0], time: '周一',
      state: 'done', progress: ['已调整小票宽度', '已复测打印'], result: '小票已能完整显示门店名称。' },
    { ...base, id: 10, text: '库存不足时提醒采购', project: null, line: warehouse.lines[0], state: 'done', time: '昨天',
      progress: ['已完成开发', '评审通过', '测试通过'], result: '库存低于预警值时会通知采购人员。' },
    { ...base, id: 11, text: '入库单支持按供应商筛选', project: null, line: warehouse.lines[0], state: 'done', time: '昨天',
      progress: ['已完成开发', '评审通过', '测试通过'], result: '已验证按供应商筛选和清空筛选。' },
    { ...base, id: 12, text: '库存明细显示批次号', project: null, line: warehouse.lines[1], state: 'done', time: '周一',
      progress: ['已完成开发', '评审通过', '测试通过'], result: '批次号已在库存明细中显示。' },
    { ...base, id: 15, text: '小票逐项显示折扣', product: shop, project: null, line: shop.lines[1], startVersion: '1.8.2.0',
      state: 'done', time: '周一', progress: ['评审通过', '测试通过'], result: '每件商品下方显示折扣金额。' },
    { ...base, id: 16, text: '导出小票折扣明细', product: shop, project: null, line: shop.lines[1], startVersion: '1.8.2.0',
      state: 'done', time: '周一', progress: ['评审通过', '测试通过'], result: '导出顺序与小票折扣明细一致。' },
    { ...base, id: 17, text: '小票仅显示折扣合计', product: shop, project: null, line: shop.lines[1], startVersion: '1.8.2.0',
      state: 'done', time: '周一', progress: ['评审通过', '测试通过'], result: '只在小票底部显示折扣合计。' },
    { ...base, id: 18, text: '小票金额取整', product: shop, project: null, line: shop.lines[1], startVersion: '1.8.2.0',
      state: 'done', time: '周一', progress: ['评审通过', '测试通过'], result: '小票总额按元四舍五入。' },
  ]
}

type Attempt = {
  execution: Assignment
  workspace: string
  basis: string
  saved: string
  outcome?: string
  checked?: boolean
}

function recordAttempt(task: Task, basis: string, outcome?: string) {
  const history = task.attempts ??= []
  history.push({
    execution: task.execution, basis, saved: basis, outcome,
    workspace: task.execution.folder + '\\task-' + task.id + '-' + (history.length + 1),
  })
}

function begin(task: Task, base: string) {
  const previous = task.attempts?.at(-1)
  if (previous) task.progress.push('按保存提交 ' + previous.saved + ' 和任务材料新建工作区，核对基线 ' + base)
  recordAttempt(task, previous?.saved ?? base)
  if (task.result) task.progress.push(task.result)
  task.result = undefined
  task.state = 'working'
  task.time = '刚刚'
}

// Keep the writer and runner occupied until the simulated stop acknowledgement.
function stages(task: Task, duration: number, steps: [number, string, string?][]) {
  return new Promise<boolean>(resolve => {
    const timers = steps.map(([ms, text, saved]) => window.setTimeout(() => {
      if (saved) task.attempts!.at(-1)!.saved = saved
      task.progress.push(text)
    }, ms))
    timers.push(window.setTimeout(() => {
      task.cancel = undefined
      resolve(true)
    }, duration))
    task.cancel = () => {
      task.cancel = undefined
      timers.forEach(id => window.clearTimeout(id))
      task.progress.push('正在停止')
      window.setTimeout(() => {
        task.state = 'failed'
        task.stopped = true
        task.attempts!.at(-1)!.outcome = '已停止'
        task.progress.push('已确认停止')
        resolve(false)
      }, 900)
    }
  })
}

export function retryHint(task: Task) {
  if (task.missing && task.attempts?.length && task.supplement?.trim()) return '继续后按保存的提交和材料新建工作区'
  if (task.missing) return task.missing
  if (task.state !== 'failed' || task.fix?.version) return ''
  if (!task.attempts?.length) return task.result ?? ''
  return (task.stopped ? '已停止' : '处理失败，已停') + ' · 将按保存提交和材料新建工作区'
}

export function blocked(task: Task) {
  if (task.project || !task.line || !needsAction(task)) return ''
  return lineActivity(task.product, task.line)
}

async function develop(task: Task) {
  const base = currentRelease(task.product, task.line!)?.version ?? task.line!.base!
  task.startVersion = base
  begin(task, base)
  task.progress.push('正在分析')
  const review: [number, string, string?][] = task.id === 8 ? [
    [3100, '独立评审退回初稿：空货架漏行，应显示小计 0'],
    [3900, '开发已修正：空货架保留零值行', '修正稿 ' + task.id],
    [4700, '独立复评通过：空货架和有货货架均正确'],
  ] : [[3400, '正在评审'], [4800, '独立评审通过']]
  if (!await stages(task, 7000, [
    [700, '正在设计'], [1400, '正在开发'], [2900, '开发已提交初稿', '初稿 ' + task.id],
    ...review, [5200, '正在测试'],
  ])) return
  task.state = 'done'
  task.progress.push('评审与测试通过')
  const attempt = task.attempts!.at(-1)!
  attempt.saved = taskRef(task.id).commit
  attempt.checked = true
  attempt.outcome = '评审与测试通过'
  task.result = '功能已完成，评审和测试均已通过。'
}

export function retest(task: Task, version: Version) {
  task.state = 'working'
  task.progress.push('正在原机复测')
  window.setTimeout(() => {
    const device = reported(task)
    if (!device || device.changing || device.fault || device.installed !== version) {
      task.state = 'failed'
      task.result = '现场版本或机器发生变化，未能确认复测结果。'
      const attempt = task.attempts?.at(-1)
      if (attempt && !attempt.outcome) attempt.outcome = '复测失败，已停'
      return
    }
    device.check = '原机复测通过'
    device.history.unshift(version + ' · 原机复测通过 · ' + subject(task))
    task.state = 'done'
    task.progress.push('原机复测通过')
    task.result = (task.localFix ? task.localFix + '，无需发版。' : '') + version + ' 已生效，按原步骤复测通过。'
  }, 1400)
}

export async function investigate(task: Task) {
  const site = task.project!
  if (!task.machine && site.machines.length === 1) task.machine = site.machines[0]
  const device = reported(task)
  if (!device) {
    task.state = 'needsMachine'
    task.progress.push('已收到问题')
    return
  }
  if (device.changing || device.fault) {
    task.state = 'failed'
    task.result = '请在部署与更新核对' + device.name + '后重新处理。'
    return
  }
  const version = device.installed
  begin(task, version)
  task.startVersion = version
  task.progress.push(task.execution.name + ' 已请求现场采集', '正在调查')
  if (task.localFix) {
    if (!await stages(task, 3500, [])) return
    task.progress.push('现场执行器已回传打印设置', task.execution.name + ' 已分析原因', task.localFix)
    return retest(task, version)
  }
  if (!await stages(task, 2000, [])) return
  task.progress.push('现场执行器已回传版本 ' + version + ' 和复现记录', task.execution.name + ' 已分析原因')
  await repair(task, true)
}

export async function repair(task: Task, continuing = false) {
  const version = task.startVersion!
  const line = lineFor(task.product, version)
  const device = reported(task)
  if (!device || device.changing || device.fault || device.installed !== version) {
    if (continuing) task.attempts!.at(-1)!.outcome = '待核对现场'
    task.state = 'needsRepair'
    return
  }
  // New issues simulate a code fix. Keep the site report out of product release notes.
  const started = await writeLine(task.product, line, '修复', async () => {
    const base = currentRelease(task.product, line)!.version
    if (!continuing) begin(task, base)
    task.fix = { base, summary: task.fix?.summary ?? '修复现场反馈的运行异常' }
    task.state = 'working'
    task.progress.push('正在修复')
    if (!await stages(task, 5000, [[3200, '正在评审和测试', '修复稿 ' + task.id]])) return
    const attempt = task.attempts!.at(-1)!
    attempt.saved = taskRef(task.id).commit
    attempt.checked = true
    attempt.outcome = '修复已验证'
    task.state = 'needsPatch'
    task.progress.push('评审与测试通过')
  })
  if (!started) {
    if (continuing) task.attempts!.at(-1)!.outcome = '调查完成，待修复'
    task.state = 'needsRepair'
  }
}

// The design preview never sends requests. Only new submissions and explicit
// continuations advance, so static examples stay available for comparison.
export function usePreview() {
  const tasks = ref<Task[]>(samples())
  for (const task of tasks.value) {
    if (task.project && task.startVersion && !task.fix?.version) {
      recordAttempt(task, task.startVersion, task.state === 'failed' ? '复测失败，已停' : task.progress.at(-1))
    }
  }
  let nextId = Math.max(...tasks.value.map(t => t.id)) + 1
  const drafts = new Map<string, Draft>()

  function submit(product: Product, project: Project | null, draft: Draft, accepted: () => void, line?: Line) {
    if (!draft.text.trim()) return
    const machine = selectedMachine(draft.runnerId)
    const execution = machine && inspect(machine).assignment
    if (!execution) return
    const createTask = () => {
      tasks.value.unshift({
        id: nextId++, product, project, execution, line: project ? undefined : line, state: 'working', time: '刚刚',
        startVersion: !project && line ? currentRelease(product, line)?.version ?? line.base : undefined,
        text: draft.text.trim(), conditions: draft.conditions.map(c => c.trim()).filter(Boolean),
        attachments: [...draft.attachments], progress: [],
      })
      accepted()
      return tasks.value[0]
    }
    if (project) return investigate(createTask())
    if (line) return writeLine(product, line, '开发', () => develop(createTask()))
  }

  function resume(task: Task, machine?: string) {
    if (needsRunner(task) || blocked(task) || (task.missing && !task.supplement?.trim())) return
    function acceptInput() {
      if (task.missing) task.progress.push('已补充：' + task.supplement!.trim())
      task.missing = undefined
      task.stopped = false
    }
    if (!task.project && task.line && (task.state === 'failed' || task.missing)) {
      return writeLine(task.product, task.line, '开发', async () => {
        if (needsRunner(task)) return
        acceptInput()
        await develop(task)
      })
    }
    if (task.state === 'needsMachine') {
      if (!machine || !task.project?.machines.includes(machine)) return
      task.machine = machine
      task.progress.push('已选择' + machine)
    } else if (task.state !== 'failed' && !task.missing) return
    acceptInput()
    if (task.result) task.progress.push(task.result)
    task.result = undefined
    task.time = '刚刚'
    tasks.value.splice(tasks.value.findIndex(t => t.id === task.id), 1)
    tasks.value.unshift(task)
    if (task.fix?.version) task.state = 'needsUpdate'
    else investigate(task)
  }

  return { tasks, drafts, submit, resume }
}
