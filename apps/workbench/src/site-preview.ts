import { register, reported, siteOf } from './site-machines'
import { investigate, isDelivery, needsRunner, recheckReason, repair, retest, type Task, type Version } from './demo'
import { compareNumbers, currentRelease, lineFor } from './maintenance'
import { lineActivity } from './line-lock'
import { nextVersion, previewUpdate, publishChanges } from './release-preview'

type Step = {
  kind: 'register' | 'continue' | 'wait' | 'recheck' | 'repair' | 'publish' | 'update' | 'retest'
  text: string
  hint: string
  version: Version
}

export function siteStep(task: Task): Step | undefined {
  const { product, project, fix, startVersion } = task
  if (!isDelivery(task) || !project) return
  if (task.state === 'needsMachine') {
    const version = siteOf(project).target
    return project.machines.length
      ? { kind: 'continue', text: '继续处理', hint: project.machines[0], version }
      : { kind: 'register', text: '登记并继续', hint: '暂无现场机器 · 模拟登记现场机 1，实装 ' + version, version }
  }
  if (!startVersion) return
  const device = reported(task)
  if (!device) return { kind: 'wait', text: '待登记', hint: '请核对报障机', version: startVersion }
  const installed = device.installed
  if (device.fault || device.changing) {
    return { kind: 'wait', text: '待核对', hint: device.name + ' · ' + (device.changing ? '正在核对' :
      (device.fault?.kind === 'offline' ? '离线' : '复测失败') + '，请在部署与更新恢复'), version: installed }
  }
  const line = lineFor(product, startVersion)
  const head = currentRelease(product, line)!.version
  if (product.updating) {
    return { kind: 'wait', text: '请稍候', hint: '正在更新项目', version: installed }
  }
  if (!fix?.version) {
    const busy = lineActivity(product, lineFor(product, installed))
    if (busy) return { kind: 'wait', text: '维护线已锁定', hint: busy, version: installed }
    const reason = recheckReason(task)
    if (reason) return { kind: 'recheck', text: '重新核对', hint: reason, version: installed }
    if (task.state === 'needsRepair') {
      return { kind: 'repair', text: '继续修复', hint: '维护线 ' + line.code + ' 已可用', version: installed }
    }
    const version = nextVersion(product, line)
    return { kind: 'publish', text: '发布补丁 ' + version, hint: '修复已验证 · 发布后需更新现场', version }
  }
  // Patches on one line are cumulative. Never use an old fix to switch lines.
  if (lineFor(product, installed) !== line || compareNumbers(installed, fix.version) >= 0) {
    return { kind: 'retest', text: '原机复测', hint: '现场已安装 ' + installed, version: installed }
  }
  if (line.publishing) return { kind: 'wait', text: '请稍候', hint: '本线正在发布', version: installed }
  return { kind: 'update', text: '更新并复测', hint: device.name + ' · 补丁已发布 · 现场 ' + installed + ' → ' + head, version: head }
}

export function performSiteAction(task: Task) {
  const { project, product, fix, startVersion } = task
  const step = siteStep(task)
  if (!step || !project || needsRunner(task)) return
  if (step.kind === 'register' && register(project, '现场机 1', step.version)) return investigate(task)
  if (step.kind === 'continue') return investigate(task)
  const device = reported(task)
  if (!startVersion || !device) return
  const { kind, version } = step
  if (kind === 'recheck') return investigate(task)
  if (kind === 'repair') return repair(task)
  if (kind === 'retest') return retest(task, version)
  if (kind === 'publish' && fix) {
    const changes = [{ title: fix.summary, taskId: task.id }]
    return publishChanges(product, lineFor(product, startVersion), changes, () => {
      task.state = 'working'
      task.progress.push('正在发布补丁')
    }, published => {
      fix.version = published
      task.progress.push('补丁 ' + published + ' 已发布')
      task.state = 'needsUpdate'
    })
  }
  if (kind === 'update') {
    if (!previewUpdate(product, version, [project.name], device, () => {
      if (device.fault || device.installed !== version) {
        task.progress.push(device.deployment + ' · ' + device.check)
        task.state = 'needsUpdate'
        return
      }
      task.progress.push('已安装 ' + version)
      retest(task, version)
    })) return
    task.progress.push('正在更新现场')
    task.state = 'working'
  }
}
