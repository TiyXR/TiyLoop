import { test } from 'node:test'
import assert from 'node:assert/strict'
import { open } from './preview.mjs'

const detail = '小票逐项显示折扣'
const download = '导出小票折扣明细'
const compact = '小票仅显示折扣合计'
const round = '小票金额取整'

async function shop(t) {
  const ui = await open(t)
  const { page, button } = ui
  await page.clock.install()
  await button('门店助手').click()
  await button('版本管理').click()
  await page.getByLabel('目标维护线').selectOption('1.8.2')
  const check = name => page.getByRole('checkbox', { name, exact: true })
  async function publish(version) {
    await button('发布 ' + version).press('Enter')
    await page.getByText('正在发布 ' + version, { exact: true }).waitFor()
    await page.clock.fastForward(1600)
    const entry = page.locator('.version-row').filter({ has: page.getByText(version, { exact: true }) })
    await entry.locator('summary').press('Enter')
    return entry
  }
  return { ...ui, check, publish }
}

test('去发布只选当前项，三种阻塞保留勾选和编号，改选后按依赖顺序发布同一组合', async t => {
  const { page, button, row, check, publish } = await shop(t)
  await check(round).check()
  await button('需求开发').click()
  await row(download).getByRole('button', { name: '去发布' }).click()
  await button('深色模式').click()
  await page.setViewportSize({ width: 320, height: 720 })
  await page.getByText('基线 1.8.2.0', { exact: true }).waitFor()
  const blocked = async (reason, count) => {
    await button('发布 1.8.2.1').press('Enter')
    await page.getByRole('alert').filter({ hasText: reason }).waitFor()
    assert.equal(await page.getByRole('checkbox', { checked: true }).count(), count)
    assert.equal(await page.locator('.versions bdi', { hasText: '1.8.2.1' }).count(), 0)
  }
  await blocked('需要先选', 1)
  assert.equal(await check(download).isChecked(), true)
  await check(detail).press('Space')
  await check(compact).check()
  await blocked('冲突', 3)
  await check(compact).uncheck()
  await check(round).check()
  await blocked('组合检查未通过', 3)
  await check(round).uncheck()
  await page.getByText(/已选 2 项 · 未选 2 项/).waitFor()
  const entry = await publish('1.8.2.1')
  assert.deepEqual(await entry.locator('li').allTextContents(), [detail, download])
  const proof = await entry.locator('.release-check').innerText()
  assert.match(proof, /演示.*task\/15 · 验收稿 15.*task\/16 · 验收稿 16.*基线 1\.8\.2\.0 → 组合稿 \d+ · 组合检查通过/s)
  assert.doesNotMatch(proof, /验收稿 1[78]/)
  await button('还有 2 项待发布').click()
  for (const name of [compact, round]) assert.equal(await check(name).isChecked(), false)
  assert.equal(await page.locator('main').evaluate(el => el.scrollWidth > el.clientWidth), false)
})

test('最新正式基线已含依赖时只发布增量，不能绕开基线冲突', async t => {
  const { button, check, publish, page } = await shop(t)
  await check(detail).check()
  await publish('1.8.2.1')
  await button('还有 3 项待发布').click()
  await check(download).check()
  const next = await publish('1.8.2.2')
  assert.deepEqual(await next.locator('li').allTextContents(), [download])
  assert.match(await next.innerText(), /基线 1\.8\.2\.1 → 组合稿/)
  await button('还有 2 项待发布').click()
  await check(compact).check()
  await button('发布 1.8.2.3').click()
  await page.getByRole('alert').filter({ hasText: '冲突' }).waitFor()
})

test('原机补丁排除同线待发需求，唯一实装机器复测失败时区别于无人使用', async t => {
  const { page, button, row, box } = await open(t)
  await page.clock.install()
  await button('展开门店助手').click()
  await button('新城店').click()
  await button('现场机器').click()
  await button('登记现场执行器').click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('机器名称').fill('备用收银机')
  await dialog.getByLabel('实装版本').selectOption('1.8.2.0')
  await dialog.getByText('演示设置').click()
  await dialog.getByLabel('下次更新').selectOption('更新后复测失败')
  await button('登记').click()
  await dialog.waitFor({ state: 'hidden' })
  await button('现场问题').click()
  const title = '交班异常'
  const issue = row(title)
  await box('描述问题').fill(title)
  await button('开始处理').click()
  await issue.getByText('正在调查').waitFor()
  await page.clock.fastForward(2100)
  await issue.getByText('正在修复').waitFor()
  await page.clock.fastForward(5100)
  await issue.getByText('发布补丁 1.8.2.1').click()
  await issue.getByText('正在发布补丁').waitFor()
  await page.clock.fastForward(1600)
  await issue.getByText('更新并复测').click()
  await page.clock.fastForward(1700)
  await issue.getByText(/复测失败/).waitFor()
  await button('版本管理').click()
  await page.getByLabel('目标维护线').selectOption('1.8.2')
  assert.equal(await page.getByRole('checkbox').count(), 4)
  const patch = page.locator('.version-row').filter({ has: page.getByText('1.8.2.1', { exact: true }) })
  await patch.getByText('已安装，复测失败').click()
  assert.deepEqual(await patch.locator('li').allTextContents(), ['修复现场反馈的运行异常'])
  assert.doesNotMatch(await patch.innerText(), /验收稿 1[5-8]|暂无项目使用/)
})
