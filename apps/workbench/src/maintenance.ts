import type { Line, MaintenanceLine, Product, Version } from './demo'

const numbers = new Intl.Collator('en', { numeric: true })
export const compareNumbers = numbers.compare

export function currentRelease(product: Product, line: Line) {
  return product.releases.find(r => r.version.startsWith(line.code + '.'))
}

export function lineFor(product: Product, version: Version) {
  return product.lines.find(l => version.startsWith(l.code + '.'))!
}

export function suggestLine(product: Product) {
  const highest = product.lines.map(l => l.code).sort(compareNumbers).at(-1)!
  return highest.replace(/\d+$/, n => String(BigInt(n) + 1n))
}

export function checkLine(product: Product, code: string) {
  if (!/^(0|[1-9]\d*)(\.(0|[1-9]\d*)){2}$/.test(code)) {
    return '请输入三段数字，例如 2.7.0。无需填写补丁号，每段不加前导零。'
  }
  return product.lines.some(l => l.code === code) ? '这条维护线已存在，请换一个编号。' : ''
}

export function createLine(product: Product, code: string, base: Version) {
  if (checkLine(product, code) || !product.releases.some(r => r.version === base)) return
  product.lines.push({ code: code as MaintenanceLine, base })
  return product.lines.at(-1)
}
