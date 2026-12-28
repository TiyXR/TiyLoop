import { reactive, toRaw } from 'vue'
import type { Project, Task, Version } from './demo'
import { compareNumbers } from './maintenance'

export type Scenario = '正常' | '更新时断线' | '更新后复测失败'
export interface Device {
  name: string
  installed: Version
  scenario: Scenario
  deployment: string
  check: string
  history: string[]
  fault?: { kind: 'offline' | 'failed'; before: Version; target: Version }
  changing?: boolean
}

interface Site {
  target: Version
  devices: Device[]
  versions: Version[]
}

function device(name: string, installed: Version, scenario: Scenario = '正常'): Device {
  return { name, installed, scenario, deployment: '已核实加载', check: '未复测', history: ['已核实 ' + installed] }
}

// Only the initial sample knows a common baseline. Later reads use the individual reports.
const records = new WeakMap<Project, Site>()
export function siteOf(project: Project) {
  const key = toRaw(project)
  let site = records.get(key)
  if (!site) {
    const [baseline] = project.installations
    site = reactive({
      target: baseline,
      devices: project.machines.map(name => device(name, baseline)),
      versions: project.machines.length ? [...project.installations] : [],
    })
    records.set(key, site)
  }
  return site
}

export function register(project: Project, name: string, version: Version, scenario: Scenario = '正常') {
  const site = siteOf(project)
  if (!name.trim() || project.machines.includes(name.trim())) return
  site.devices.push(device(name.trim(), version, scenario))
  project.machines.push(name.trim())
  if (!site.versions.includes(version)) site.versions.unshift(version)
  return true
}

export function reported(task: Task) {
  return task.project && siteOf(task.project).devices.find(d => d.name === task.machine)
}

export function summary(project: Project) {
  const { devices, target } = siteOf(project)
  if (!devices.length) return '待登记现场机器'
  const ok = devices.filter(d => !d.fault && d.installed === target).length
  if (devices.some(d => d.changing)) return '核对中'
  if (ok === devices.length) return target
  if (!ok && !devices.some(d => d.fault) && devices.every(d => d.installed === devices[0].installed))
    return '实装 ' + devices[0].installed
  return (ok ? '部分完成 ' : '待处理 ') + ok + '/' + devices.length
}

export function blocked(d: Device, version: Version) {
  if (d.fault) return '请先在部署与更新恢复'
  if (d.changing) return '正在核对'
  if (d.installed === version) return '已是此版本'
  if (compareNumbers(d.installed, version) > 0) return '版本更高'
  if (!version.endsWith('.0') && !d.installed.startsWith(version.slice(0, version.lastIndexOf('.') + 1)))
    return '其他维护线'
  return ''
}

export function install(site: Site, d: Device, target: Version) {
  const before = d.installed
  const scenario = d.scenario
  d.scenario = '正常'
  d.changing = false
  if (scenario === '更新时断线') {
    d.fault = { kind: 'offline', before, target }
    d.deployment = '离线，安装结果未知'
    d.check = '未复测'
  } else {
    d.installed = target
    if (!site.versions.includes(target)) site.versions.unshift(target)
    d.deployment = '已核实加载'
    d.check = '启动复测通过'
    if (scenario === '更新后复测失败') {
      d.fault = { kind: 'failed', before, target }
      d.check = '复测失败，启动异常'
    }
  }
  d.history.unshift(before + ' → ' + target + ' · ' + d.deployment + ' · ' + d.check)
}

export function recover(project: Project, d: Device, rollback = false) {
  const fault = d.fault
  if (!fault || d.changing || (rollback && fault.kind !== 'failed')) return
  d.changing = true
  d.deployment = rollback ? '正在回退' : '正在回查实装'
  window.setTimeout(() => {
    d.fault = undefined
    if (d.installed !== fault.target) {
      d.history.unshift('恢复连接，回查仍为 ' + d.installed)
      install(siteOf(project), d, fault.target)
      return
    }
    if (rollback) d.installed = fault.before
    d.deployment = rollback ? '已回退并核实加载' : '已核实加载，未重复安装'
    d.check = '启动复测通过'
    d.history.unshift(d.deployment + ' ' + d.installed + ' · ' + d.check)
    d.changing = false
  }, 1200)
}
