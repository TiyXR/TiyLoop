import { after, before, test } from 'node:test'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const preview = new URL('../../../artifacts/design/workbench/index.html', import.meta.url).href
let browser
before(async () => {
  browser = await chromium.launch({ channel: process.env.TEST_BROWSER || 'msedge', headless: true })
})
after(async () => browser?.close())

async function open(t, width = 1366) {
  const page = await browser.newPage({ viewport: { width, height: 768 }, reducedMotion: 'reduce' })
  const errors = []
  page.setDefaultTimeout(4000)
  page.on('pageerror', error => errors.push(error.message))
  await page.route(/^https?:/, route => {
    errors.push('Unexpected network access')
    return route.abort()
  })
  t.after(async () => {
    await page.close()
    assert.deepEqual(errors, [])
  })
  await page.goto(preview)
  const button = name => page.getByRole('button', { name, exact: true })
  const box = name => page.getByRole('textbox', { name, exact: true })
  const row = name => page.getByRole('listitem').filter({ has: button('查看详情，' + name) })
  return { page, button, box, row }
}

test('单击提交，列表只出现一次，处理经过须主动打开', async t => {
  const { page, button, box, row } = await open(t)
  const title = '采购单导出后缺少数量'
  const body = '在明细页选择导出时出现'
  await button('开始处理').click()
  await page.getByRole('alert').waitFor()
  await box('描述问题').fill(title + '\n' + body)
  await button('完成条件').click()
  await box('完成条件 1').fill('显示全部行')
  await box('完成条件 1').press('Enter')
  await box('完成条件 2').fill('保留数量')
  await page.locator('input[type=file]').setInputFiles({
    name: '问题.txt', mimeType: 'text/plain', buffer: Buffer.from('sample'),
  })
  await button('开始处理').dblclick()
  assert.equal(await row(title).count(), 1)
  assert.equal(await page.getByRole('dialog').count(), 0)
  assert.equal(await page.getByText(body, { exact: false }).count(), 0)
  assert.equal(await page.getByText('问题.txt').count(), 0)
  assert.equal(await page.getByRole('alert').count(), 0)
  await button('查看详情，' + title).click()
  const details = page.getByRole('dialog')
  await details.getByText('问题.txt').waitFor()
  assert.deepEqual(await details.locator('ol li').allTextContents(), ['显示全部行', '保留数量'])
  await page.keyboard.press('Escape')
  await details.waitFor({ state: 'hidden' })
  await row(title).getByText('已解决').waitFor({ timeout: 9000 })
  assert.equal(await page.getByRole('dialog').count(), 0)
})

test('缺信息时只补机器，取消保留任务，继续后三级视图一致', async t => {
  const { page, button, row } = await open(t)
  const title = '出库单打印时出现空白页'
  await button('选择机器').click()
  assert.equal(await button('继续处理').isDisabled(), true)
  await button('取消').click()
  await button('查看详情，' + title).click()
  await page.getByRole('dialog').getByText('打印预览.png').waitFor()
  await page.getByRole('dialog').getByRole('button', { name: '选择机器' }).click()
  const options = page.locator('.choice')
  await options.last().click()
  const x = await options.locator('svg:first-of-type').evaluateAll(nodes => nodes.map(el => el.getBoundingClientRect().left))
  assert.equal(x.length, 2)
  assert.equal(x[0], x[1])
  await button('继续处理').click()
  await row(title).getByText('正在调查').waitFor()
  await page.getByRole('navigation', { name: '当前位置' }).getByText('云仓管理').click()
  await row(title).getByText('杭州中心仓').waitFor()
  await button('平台首页').click()
  await button('全部任务').click()
  await row(title).getByText('云仓管理 · 杭州中心仓').waitFor()
  assert.equal(await row(title).count(), 1)
  await button('查看详情，' + title).click()
  await page.getByRole('dialog').getByText('二号工作台', { exact: true }).waitFor()
})

test('范围切换不串草稿，失败可重试，搜索后能重新找到任务', async t => {
  const { page, box, button, row } = await open(t)
  await box('描述问题').fill('未提交的草稿')
  await button('宁波配送仓').click()
  assert.equal(await box('描述问题').inputValue(), '')
  await button('重新处理').click()
  const title = '拣货单上的库位顺序不正确'
  await row(title).getByText('正在调查').waitFor()
  await button('查看详情，' + title).click()
  const pastFailure = page.getByRole('listitem').filter({hasText: '跨区域的库位仍然排在一起'})
  await pastFailure.waitFor()
  assert.equal(await pastFailure.locator('svg').count(), 0)
  await button('关闭详情').click()
  await page.getByRole('dialog').waitFor({ state: 'hidden' })
  await button('杭州中心仓').click()
  assert.equal(await box('描述问题').inputValue(), '未提交的草稿')
  await page.keyboard.press('Control+k')
  await box('搜索全部任务').fill('拣货单')
  assert.equal(await page.locator('.task-row').count(), 1)
  await row(title).waitFor()
  await box('搜索全部任务').press('Escape')
  await button('苏州中转仓').click()
  await page.getByText('还没有现场问题').waitFor()
  await page.reload()
  await page.getByText('还没有现场问题').waitFor()
})

test('窄屏可用，键盘、主题、展开和关闭导航', async t => {
  const { page, button, box } = await open(t, 320)
  await button('打开导航').click()
  await button('深色模式').click()
  await button('展开门店助手').click()
  await button('湖滨店').click()
  await page.getByRole('dialog').waitFor({ state: 'hidden' })
  assert.equal(await page.locator('html.dark').count(), 1)
  await box('描述问题').fill('货号'.repeat(160))
  await box('描述问题').press('Control+Enter')
  await page.getByText('正在调查').waitFor()
  for (const width of [320, 390, 768, 930, 1280]) {
    await page.setViewportSize({width, height: 675})
    const overflow = await page.locator('main, .topbar, .composer, .tabs').evaluateAll(
      nodes => nodes.some(el => el.scrollWidth > el.clientWidth + 1))
    assert.equal(overflow, false, 'overflow at ' + width)
  }
  await button('收起侧栏').click()
  await button('展开侧栏').click()
  await button('现场机器').click()
  await page.getByText('前台收银机', { exact: false }).click()
  await page.getByText(/后台可用/).waitFor()
})

test('从产品提出需求、筛选、查看交付项目和部署结果', async t => {
  const { page, box, button } = await open(t)
  await button('平台首页').click()
  await page.getByRole('main').getByRole('button', { name: /协同办公/ }).click()
  await box('描述需求').fill('支持按日期导出')
  await button('开始处理').click()
  await button('已完成').click()
  await page.getByText('暂无已完成的任务').waitFor()
  await button('处理中').click()
  await page.getByText('正在分析').waitFor()
  await button('产品版本').click()
  await page.getByText('1 个项目使用中').click()
  await page.locator('main details[open]').getByText('运营中心').waitFor()
  await button('交付项目').click()
  await page.getByRole('main').getByRole('button', { name: /运营中心/ }).click()
  await button('部署记录').click()
  await page.getByText('当前使用').click()
  await page.getByText(/已完成安装/).first().waitFor()
})
