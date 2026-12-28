import { ready, subject, type Product, type Task } from './demo'

// Only the three-part example numbers in the offline preview use this sequence.
export function nextVersion(product: Product) {
  const [major, minor, patch] = product.releases[0].version.split('.')
  return [major, minor, Number(patch) + 1].join('.')
}

export function previewRelease(product: Product, tasks: Task[], selected: number[]) {
  if (product.publishing || product.updating || !selected.length) return
  const changes = tasks
    .filter(t => t.product === product && ready(t) && selected.includes(t.id))
    .map(t => ({ taskId: t.id, title: subject(t) }))
  if (changes.length !== selected.length) return

  // Freeze the chosen items. A different feature finishing cannot enter this release.
  const snapshot = { version: nextVersion(product), changes }
  product.publishing = snapshot
  window.setTimeout(() => {
    product.releases.unshift(snapshot)
    product.publishing = undefined
  }, 1500)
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
