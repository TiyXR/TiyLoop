import { ready, type Product, type Task, type Version } from './demo'

export function edition(version: Version) {
  const patch = version.split('.')[3]
  return patch === '0' ? '首次发布' : '第 ' + patch + ' 个补丁'
}

// Preview only. Real numbers are assigned by Release for one product and line.
export function nextVersion(product: Product): Version {
  const line = product.releaseLine
  let next = 0
  for (const { version } of product.releases) {
    if (version.startsWith(line + '.')) {
      next = Math.max(next, Number(version.split('.')[3]) + 1)
    }
  }
  return `${line}.${next}`
}

export function previewRelease(product: Product, tasks: Task[], selected: number[]) {
  if (product.publishing || product.updating || !selected.length) return false
  const changes = tasks
    .filter(t => t.product === product && ready(t) && selected.includes(t.id))
    .map(t => ({ taskId: t.id, title: t.text }))
  if (changes.length !== selected.length) return false

  // Freeze the chosen items. A different feature finishing cannot enter this release.
  const snapshot = { version: nextVersion(product), changes }
  product.publishing = snapshot
  window.setTimeout(() => {
    product.releases.unshift(snapshot)
    product.publishing = undefined
  }, 1500)
  return true
}

export function previewUpdate(product: Product, selected: string[]) {
  if (product.publishing || product.updating || !selected.length) return
  const version = product.releases[0].version
  const sites = product.projects.filter(p =>
    selected.includes(p.name) && p.installations[0] !== version)
  if (sites.length !== selected.length) return

  product.updating = sites.map(p => p.name)
  window.setTimeout(() => {
    for (const project of sites) project.installations.unshift(version)
    product.updating = undefined
  }, 1600)
}
