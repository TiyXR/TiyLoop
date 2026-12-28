import { reactive, ref } from 'vue'
import { products, type Product, type Project, type Version } from './demo'

export type Panel = 'product' | 'project' | 'repository' | 'settings'
export const repositories = reactive(new Map<Product, string>(
  products.map((product, i) => [product, 'demo/app-' + (i + 1)])
))
export const parallel = ref(5)
export const timeouts = reactive(new Map<Product | Project | null, number>([[null, 60]]))

export function effectiveTimeout(product: Product | null, project: Project | null) {
  if (project && timeouts.has(project)) return { value: timeouts.get(project)!, source: '项目 · ' + project.name }
  if (product && timeouts.has(product)) return { value: timeouts.get(product)!, source: '产品 · ' + product.name }
  return { value: timeouts.get(null)!, source: '平台' }
}

export function addProduct(name: string) {
  products.push({
    name, color: 'teal', projects: [], lines: [{ code: '1.0.0' }],
    releases: [{ version: '1.0.0.0', changes: [{ title: '初始版本' }] }],
  })
  return products.at(-1)!
}

export function addProject(product: Product, name: string, version: Version) {
  if (!product.releases.some(r => r.version === version)) return
  product.projects.push({ name, machines: [], installations: [version] })
  return product.projects.at(-1)
}
