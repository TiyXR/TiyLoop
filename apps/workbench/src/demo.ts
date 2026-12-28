import { ref } from 'vue'

export interface Project {
  name: string
  machines: string[]
  version: string
  previous: string
}

export interface Product {
  name: string
  color: 'violet' | 'teal' | 'coral'
  projects: Project[]
}

export const products: Product[] = [
  {
    name: '云仓管理', color: 'violet',
    projects: [
      { name: '杭州中心仓', machines: ['一号工作台', '二号工作台'], version: '2.6.1', previous: '2.6.0' },
      { name: '宁波配送仓', machines: ['出库工作台'], version: '2.6.0', previous: '2.5.8' },
      { name: '苏州中转仓', machines: ['入库工作台'], version: '2.6.1', previous: '2.5.8' },
    ],
  },
  {
    name: '门店助手', color: 'teal',
    projects: [
      { name: '湖滨店', machines: ['前台收银机'], version: '1.8.3', previous: '1.8.2' },
      { name: '万象城店', machines: ['一号收银机', '二号收银机'], version: '1.8.2', previous: '1.8.1' },
    ],
  },
  {
    name: '协同办公', color: 'coral',
    projects: [
      { name: '运营中心', machines: ['前台电脑'], version: '3.1.4', previous: '3.1.3' },
    ],
  },
]

export type State = 'needsMachine' | 'failed' | 'working' | 'done'
export type Page = 'tasks' | 'products' | 'projects' | 'releases' | 'machines' | 'deployments' | 'inbox'
export type Draft = { text: string; conditions: string[]; attachments: string[] }

export interface Task extends Draft {
  id: number
  product: Product
  project: Project | null
  state: State
  time: string
  machine?: string
  progress: string[]
  result?: string
}

export function needsAction(task: Task) {
  return task.state === 'needsMachine' || task.state === 'failed'
}

export function subject(task: Task) {
  return task.text.split('\n', 1)[0]
}

export function label(task: Task) {
  if (task.state === 'done') return task.project ? '已解决' : '已完成'
  if (task.state === 'needsMachine') return '待补充'
  if (task.state === 'failed') return '未解决'
  return task.progress.at(-1) ?? '处理中'
}

export function emptyDraft(): Draft {
  return { text: '', conditions: [], attachments: [] }
}

export function draftKey(product: Product, project: Project | null) {
  return JSON.stringify([product.name, project?.name])
}

function samples(): Task[] {
  const [warehouse, shop] = products
  const [hangzhou, ningbo] = warehouse.projects
  const base = { ...emptyDraft(), product: warehouse, project: hangzhou }
  return [
    { ...base, id: 1, text: '出库单打印时出现空白页', time: '10:42', state: 'needsMachine',
      progress: ['已收到问题'], attachments: ['打印预览.png'] },
    { ...base, id: 2, text: '扫码入库后，库存数量没有更新', time: '10:16', state: 'working',
      machine: '二号工作台', progress: ['已核对现场版本', '正在复现'] },
    { ...base, id: 3, text: '批量导出盘点表时软件闪退', time: '09:35', state: 'working',
      machine: '一号工作台', progress: ['已复现导出异常', '正在修复'] },
    { ...base, id: 4, text: '库存明细中缺少批次号', time: '昨天', state: 'done',
      progress: ['已找回批次字段', '已核对库存明细'], result: '库存明细已显示批次号，抽查的 5 条记录与入库单一致。' },
    { ...base, id: 5, text: '退货单无法保存', time: '昨天', state: 'done',
      progress: ['已修复退货单保存', '已在原机复测'], result: '已成功保存退货单，重新打开后内容完整。' },
    { ...base, id: 6, text: '同一条码被重复计入库存', time: '周一', state: 'done',
      progress: ['已修复重复计数', '已复测连续扫码'], result: '连续扫描同一条码，库存只增加一次。' },
    { ...base, id: 7, text: '拣货单上的库位顺序不正确', project: ningbo, time: '09:12',
      state: 'failed', machine: '出库工作台', progress: ['已更新排序规则'], result: '现场复测时，跨区域的库位仍然排在一起。' },
    { ...base, id: 8, text: '盘点表支持按货架分组导出', project: null, state: 'working', time: '昨天',
      progress: ['已确认分组方式', '正在开发'], conditions: ['每个货架分组单独小计', '显示整仓合计'] },
    { ...base, id: 9, text: '小票底部的门店名称显示不全', product: shop, project: shop.projects[0], time: '周一',
      state: 'done', progress: ['已调整小票宽度', '已复测打印'], result: '小票已能完整显示门店名称。' },
  ]
}

// The design preview never sends requests. Only new submissions and explicit
// continuations advance, so static examples stay available for comparison.
export function usePreview() {
  const tasks = ref<Task[]>(samples())
  let nextId = tasks.value.length + 1
  const drafts = new Map<string, Draft>()

  function advance(task: Task) {
    window.setTimeout(() => {
      task.progress.push(task.project ? '正在复测' : '正在验证')
    }, 3500)
    window.setTimeout(() => {
      task.state = 'done'
      task.progress.push(task.project ? '原机复测通过' : '完成条件已核对')
      task.result = task.project ? '已按原步骤复测，问题未再出现。' : '需求已完成，验证通过。'
    }, 7000)
  }

  function submit(product: Product, project: Project | null, draft: Draft) {
    if (!draft.text.trim()) return
    const task: Task = {
      id: nextId++, product, project, state: 'working', time: '刚刚',
      text: draft.text.trim(), conditions: draft.conditions.map(c => c.trim()).filter(Boolean),
      attachments: [...draft.attachments], progress: [project ? '正在调查' : '正在分析'],
    }
    tasks.value.unshift(task)
    advance(tasks.value[0])
  }

  function resume(task: Task, machine?: string) {
    if (!needsAction(task)) return
    if (task.state === 'needsMachine') {
      if (!machine || !task.project?.machines.includes(machine)) return
      task.machine = machine
      task.progress.push('已选择' + machine)
    } else {
      task.progress.push(task.result!)
      task.result = undefined
    }
    task.state = 'working'
    task.time = '刚刚'
    task.progress.push('正在调查')
    tasks.value.splice(tasks.value.findIndex(t => t.id === task.id), 1)
    tasks.value.unshift(task)
    advance(task)
  }

  return { tasks, drafts, submit, resume }
}
