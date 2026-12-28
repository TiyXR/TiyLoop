import { ready, type Line, type Product, type Project, type Release, type Task, type Version } from './demo'
import { compareNumbers, currentRelease, lineFor } from './maintenance'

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

export function previewRelease(product: Product, line: Line, tasks: Task[], selected: number[]) {
  const changes = tasks
    .filter(t => t.product === product && t.line === line && ready(t) && selected.includes(t.id))
    .map(t => ({ taskId: t.id, title: t.text }))
  if (changes.length !== selected.length) return false
  return publishChanges(product, line, changes)
}

export function publishChanges(product: Product, line: Line, changes: Release['changes'], published?: (version: Version) => void) {
  if (!product.lines.includes(line) || line.publishing || !changes.length) return false
  // Freeze the chosen items. A different feature finishing cannot enter this release.
  const snapshot = { version: nextVersion(product, line), changes }
  line.publishing = snapshot
  window.setTimeout(() => {
    product.releases.push(snapshot)
    product.releases.sort((a, b) => compareNumbers(b.version, a.version))
    line.publishing = undefined
    published?.(snapshot.version)
  }, 1500)
  return true
}

export function updateBlock(site: Project, version: Version) {
  const installed = site.installations[0]
  if (installed === version) return '已是此版本'
  if (compareNumbers(installed, version) > 0) return '版本更高'
  if (!version.endsWith('.0') && !installed.startsWith(version.slice(0, version.lastIndexOf('.') + 1))) {
    return '其他维护线'
  }
  return ''
}

export function previewUpdate(product: Product, version: Version, selected: string[], installed?: () => void) {
  const line = lineFor(product, version)
  if (!line || line.publishing || product.updating || !selected.length) return
  if (!product.releases.some(r => r.version === version)) return
  if (!version.endsWith('.0') && currentRelease(product, line)?.version !== version) return
  const sites = product.projects.filter(p => selected.includes(p.name) && !updateBlock(p, version))
  if (sites.length !== selected.length) return

  product.updating = { version, sites: sites.map(p => p.name) }
  window.setTimeout(() => {
    for (const project of sites) project.installations.unshift(version)
    product.updating = undefined
    installed?.()
  }, 1600)
  return true
}
