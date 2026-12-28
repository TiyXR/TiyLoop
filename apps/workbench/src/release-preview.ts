import { combine, recordCheck, type AcceptedChange } from './release-combination'
import { blocked, install, siteOf, type Device } from './site-machines'
import { ready, type Line, type Product, type Project, type Task, type Version } from './demo'
import { compareNumbers, currentRelease, lineFor } from './maintenance'
import { delay, writeLine } from './line-lock'

export function edition(version: Version) {
  const patch = version.split('.')[3]
  return patch === '0' ? '首次发布' : '第 ' + patch + ' 个补丁'
}

// Preview only. Real numbers are assigned by Release for one product and line.
export function nextVersion(product: Product, line: Line): Version {
  const last = currentRelease(product, line)
  const next = last ? Number(last.version.split('.')[3]) + 1 : 0
  return `${line.code}.${next}`
}

export function previewRelease(product: Product, line: Line, tasks: Task[], selected: number[],
  started: () => void, failed: (reason: string) => void) {
  const changes = tasks
    .filter(t => t.product === product && t.line === line && ready(t) && selected.includes(t.id))
    .map(t => ({ taskId: t.id, title: t.text }))
  if (changes.length !== selected.length) return failed('待发布内容有变化，请重新勾选。')
  return publishChanges(product, line, changes, started, undefined, failed)
}

export function publishChanges(product: Product, line: Line, changes: AcceptedChange[],
  started: () => void, published?: (version: Version) => void, failed?: (reason: string) => void) {
  if (!changes.length) return
  return writeLine(product, line, '发布', async () => {
    const combination = combine(product, line, changes)
    if (typeof combination === 'string') return failed?.(combination)
    const snapshot = { version: nextVersion(product, line), changes: combination.items }
    line.publishing = snapshot
    started()
    await delay(1500)
    recordCheck(snapshot, combination)
    product.releases.push(snapshot)
    product.releases.sort((a, b) => compareNumbers(b.version, a.version))
    line.publishing = undefined
    published?.(snapshot.version)
  })
}

export function updateBlock(site: Project, version: Version) {
  const { devices } = siteOf(site)
  if (!devices.length) return '待登记现场机器'
  const reasons = devices.map(d => blocked(d, version))
  return reasons.find(reason => reason && reason !== '已是此版本') ||
    (reasons.every(Boolean) ? '已是此版本' : '')
}

export function previewUpdate(product: Product, version: Version, selected: string[], original?: Device,
  finished?: () => void) {
  const line = lineFor(product, version)
  if (!line || line.publishing || product.updating || !selected.length) return
  if (!product.releases.some(r => r.version === version)) return
  if (!version.endsWith('.0') && currentRelease(product, line)?.version !== version) return
  const sites = product.projects.filter(p => selected.includes(p.name))
  if (sites.length !== selected.length) return
  if (original) {
    if (sites.length !== 1 || !siteOf(sites[0]).devices.includes(original) || blocked(original, version)) return
  } else if (sites.some(p => updateBlock(p, version))) return

  const batch = sites.map(project => {
    const site = siteOf(project)
    // A fix on one machine must not lower a higher project target.
    if (!original || compareNumbers(version, site.target) > 0) site.target = version
    const devices = original ? [original] : site.devices.filter(d => d.installed !== version)
    for (const d of devices) d.changing = true
    return { site, devices }
  })
  product.updating = { version, sites: selected.slice() }
  window.setTimeout(() => {
    for (const { site, devices } of batch) for (const d of devices) install(site, d, version)
    product.updating = undefined
    finished?.()
  }, 1600)
  return true
}
