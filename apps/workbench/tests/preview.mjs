import { resolve } from 'node:path'
import { pathToFileURL } from 'node:url'
import { after } from 'node:test'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const preview = process.env.WORKBENCH_PREVIEW ? pathToFileURL(resolve(process.env.WORKBENCH_PREVIEW)).href : new URL('../../../artifacts/design/workbench/index.html', import.meta.url).href
let startup
after(async () => (await startup)?.close())

export async function open(t, width = 1366, context) {
  // A name filter may skip every test in this file. Start only for an actual page.
  startup ??= chromium.launch({ channel: process.env.TEST_BROWSER || 'msedge', headless: true })
  const browser = await startup
  const session = context ?? await browser.newContext({ viewport: { width, height: 768 }, reducedMotion: 'reduce' })
  const page = await session.newPage()
  const errors = []
  page.setDefaultTimeout(4000)
  page.on('pageerror', error => errors.push(error.message))
  await page.route(/^https?:/, route => {
    errors.push('Unexpected network access')
    return route.abort()
  })
  t.after(async () => {
    await page.close()
    if (!context) await session.close()
    assert.deepEqual(errors, [])
  })
  await page.goto(preview)
  const button = name => page.getByRole('button', { name, exact: true })
  const box = name => page.getByRole('textbox', { name, exact: true })
  const row = name => page.getByRole('listitem').filter({ has: button('查看详情，' + name) })
  return { page, button, box, row }
}
