import { test } from 'node:test'
import assert from 'node:assert/strict'
import { open } from './preview.mjs'

async function windows(t) {
  const first = await open(t)
  await first.page.clock.install()
  const second = await open(t, 1366, first.page.context())
  return { first, second, tick: ms => first.page.clock.fastForward(ms) }
}

const pick = (ui, code) => ui.page.getByRole('combobox', { name: '目标维护线' }).selectOption(code)
const status = ui => ui.page.locator('.line-busy')
const action = (ui, title, name) => ui.row(title).getByRole('button', { name, exact: true })
const crash = '批量导出盘点表时软件闪退'
const submit = async (ui, text) => {
  await ui.box('描述需求').fill(text)
  await ui.button('开始开发').click()
  await ui.row(text).waitFor()
}

test('两个窗口同线互斥，保留草稿和发布选择，其他线可以同时开发', async t => {
  const { first, second, tick } = await windows(t)
  await first.button('需求开发').click()
  await second.button('需求开发').click()
  await second.box('描述需求').fill('暂存的草稿')
  await submit(first, '支持拣货提醒')
  await status(second).getByText(/另一窗口正在开发/).waitFor()
  assert.equal(await second.button('开始开发').isDisabled(), true)
  await second.box('描述需求').press('Control+Enter')
  assert.equal(await second.row('暂存的草稿').count(), 0)
  await second.button('版本管理').click()
  const check = second.page.getByRole('checkbox', { name: '库存不足时提醒采购' })
  await check.check()
  assert.equal(await second.button('发布 2.6.2.0').isDisabled(), true)
  await second.button('需求开发').click()
  await pick(second, '2.6.1')
  await submit(second, '核对条码')
  await pick(second, '2.6.2')
  assert.equal(await second.box('描述需求').inputValue(), '暂存的草稿')
  await tick(7200)
  await status(second).waitFor({ state: 'hidden' })
  assert.equal(await second.button('开始开发').isEnabled(), true)
  assert.equal(await second.row('暂存的草稿').count(), 0)
  await second.button('版本管理').click()
  assert.equal(await check.isChecked(), true)
  assert.equal(await second.button('发布 2.6.2.0').isEnabled(), true)
})

test('跨项目现场修复也要取得锁，锁定时允许报障、安装现成补丁和原机复测', async t => {
  const { first, second, tick } = await windows(t)
  await first.button('需求开发').click()
  await pick(first, '2.6.1')
  await submit(first, '提速')
  await action(second, crash, '维护线已锁定').waitFor()
  await second.button('查看详情，' + crash).click()
  const dialog = second.page.getByRole('dialog')
  assert.equal(await dialog.getByRole('button', { name: '维护线已锁定' }).isDisabled(), true)
  await second.button('关闭详情').click()
  await second.button('宁波配送仓').click()
  await second.button('更新并复测').click()
  await tick(1700)
  await tick(1500)
  await second.row('库存明细看不到批次号').getByText('已解决').waitFor()
  const title = '导出失败'
  await second.box('描述问题').fill(title)
  await second.button('开始处理').click()
  await tick(2100)
  await action(second, title, '维护线已锁定').waitFor()
  await tick(2300)
  await action(second, title, '继续修复').click()
  await second.row(title).getByText('正在修复').waitFor()
  await status(first).getByText(/另一窗口正在修复/).waitFor()
  await first.button('版本管理').click()
  assert.equal(await first.button('给 2.6.1.1 打补丁').isDisabled(), true)
  await tick(5100)
  await status(first).waitFor({ state: 'hidden' })
  await action(second, title, '发布补丁 2.6.1.2').click()
  await status(first).getByText(/另一窗口正在发布/).waitFor()
  assert.equal(await first.button('给 2.6.1.1 打补丁').isDisabled(), true)
  await tick(1600)
  await status(first).waitFor({ state: 'hidden' })
  assert.equal(await first.button('给 2.6.1.1 打补丁').isEnabled(), true)
})

test('新窗口能识别占用，原窗口退出后恢复，不能通过切换页面解锁', async t => {
  const first = await open(t)
  await first.page.clock.install()
  await first.button('需求开发').click()
  await submit(first, '数量核验')
  await first.button('杭州中心仓').click()
  const second = await open(t, 1366, first.page.context())
  await second.button('需求开发').click()
  await status(second).getByText(/另一窗口正在开发/).waitFor()
  await first.page.close()
  await status(second).waitFor({ state: 'hidden' })
  await submit(second, '自动统计')
})

test('两个窗口同时提交只能接收一份，另一份原样保留', async t => {
  const { first, second } = await windows(t)
  const both = [first, second]
  await Promise.all(both.map(async ui => {
    await ui.button('需求开发').click()
    await ui.box('描述需求').fill('并发提交')
  }))
  await Promise.all(both.map(ui => ui.box('描述需求').press('Control+Enter')))
  await Promise.all(both.map(ui => status(ui).waitFor()))
  await Promise.race(both.map(ui => ui.row('并发提交').waitFor()))
  assert.deepEqual((await Promise.all(both.map(ui => ui.row('并发提交').count()))).sort(), [0, 1])
  assert.deepEqual((await Promise.all(both.map(ui => ui.box('描述需求').inputValue()))).sort(), ['', '并发提交'])
})

test('不同产品的同号维护线各自独立', async t => {
  const { first, second } = await windows(t)
  await first.button('需求开发').click()
  await submit(first, '支持领料单')
  await second.button('门店助手').click()
  await second.button('新建维护线').click()
  await second.box('维护线编号').fill('2.6.2')
  await second.button('创建并切换').click()
  await second.page.getByRole('dialog').waitFor({ state: 'hidden' })
  await submit(second, '支持交班提醒')
  for (const ui of [first, second]) {
    assert.equal(await ui.page.getByRole('combobox', { name: '目标维护线' }).inputValue(), '2.6.2')
    await status(ui).getByText(/本窗口正在开发/).waitFor()
  }
})
