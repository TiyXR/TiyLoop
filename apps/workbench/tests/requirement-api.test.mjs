import { test, after } from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { chromium } from 'playwright-core'

const origin = 'https://workbench.invalid'
const productsRoute = '/api/catalog/v1/products'
const visibleProduct = { id: 'sample', name: 'Catalog 核准产品' }
const catalog = '/api/catalog/v1/products/sample/development-context'
const submit = '/api/task/v1/products/sample/requirements'
const task = '/api/task/v1/tasks/original-task'
const storageKey = 'tiyloop.requirement.' + JSON.stringify(['live', 'sample', '2.6.1'])
const savedSubmission = page => page.evaluate(key => JSON.parse(sessionStorage.getItem(key)), storageKey)
const taskRequests = traffic => traffic.filter(([, path]) => path === submit || path === task)
const scope = 'data-product-id="sample" data-product-name="验证产品" data-maintenance-line="2.6.1"'
const settings = {
  source: 'live', productId: 'sample', canDevelop: true, defaultMachineId: 'local-runner',
  developmentProject: { id: 'private-project', name: '研发项目' },
  repository: { id: 'private-repo', name: '研发仓库' },
  machines: [
    { id: 'local-runner', name: '开发主机', state: 'selectable' },
    { id: 'test-runner', name: '测试机', state: 'selectable' },
    { id: 'offline-runner', name: '离线机', state: 'blocked', reason: 'offline' },
  ],
}
const record = {
  id: 'original-task', url: task, productId: 'sample', maintenanceLine: '2.6.1',
  description: '检查示例配置', acceptanceCriteria: ['读取配置', '核对结果'],
  status: 'accepted',
}
let browser
after(async () => (await browser)?.close())

async function open(t, { mode = 'live', width = 1200, stored, attributes = scope, list, reply } = {}) {
  browser ??= chromium.launch({ channel: process.env.TEST_BROWSER || 'msedge', headless: true })
  const session = await (await browser).newContext({ viewport: { width, height: 768 }, reducedMotion: 'reduce' })
  const page = await session.newPage()
  page.setDefaultTimeout(4000)
  if (stored) {
    await page.addInitScript(({ key, stored }) => {
      if (sessionStorage.getItem(key) === null) sessionStorage.setItem(key, JSON.stringify(stored))
    }, { key: storageKey, stored })
  }
  const source = await readFile(process.env.WORKBENCH_PREVIEW ??
    new URL('../../../artifacts/design/workbench/index.html', import.meta.url), 'utf8')
  const html = source.replace('id="app"', `id="app" data-workbench-mode="${mode}" ${attributes}`)
  const traffic = []
  const unexpected = []
  page.on('pageerror', error => unexpected.push(error.message))
  await page.route('**/*', async route => {
    const request = route.request()
    const url = new URL(request.url())
    if (url.origin === origin && url.pathname === '/') {
      return route.fulfill({ contentType: 'text/html; charset=utf-8', body: html })
    }
    if (url.origin === origin && url.pathname === productsRoute) {
      traffic.push([request.method(), url.pathname])
      return list ? list(route, request) : route.fulfill({ json: { products: [visibleProduct] } })
    }
    if (url.origin === origin && [catalog, submit, task].includes(url.pathname)) {
      traffic.push([request.method(), url.pathname])
      return reply(route, request, url.pathname)
    }
    unexpected.push(request.url())
    await route.abort()
  })
  t.after(async () => {
    await session.close()
    assert.deepEqual(unexpected, [])
  })
  await page.goto(origin)
  return {
    page, traffic, button: name => page.getByRole('button', { name, exact: true }),
    input: page.getByRole('textbox', { name: '描述需求' }),
  }
}

test('只提交一次并回查同一任务，状态和起始版本以 Task 返回为准', async t => {
  let result = record
  let key
  const { page, traffic, button, input } = await open(t, {
    width: 320,
    reply: async (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: settings })
      if (path === task) return route.fulfill({ json: result })
      assert.equal(request.method(), 'POST')
      key = request.headers()['idempotency-key']
      assert.match(key, /^[a-z0-9-]+$/)
      assert.deepEqual(request.postDataJSON(), {
        description: record.description, acceptanceCriteria: record.acceptanceCriteria,
        maintenanceLine: '2.6.1', executionBindingId: 'test-runner',
      })
      await route.fulfill({ status: 201, json: record })
    },
  })
  await button('深色模式').click()
  await page.getByText('真实接口', { exact: true }).waitFor()
  const machines = page.getByRole('combobox', { name: '本地执行机' })
  await machines.waitFor()
  assert.equal(await machines.inputValue(), 'local-runner')
  await machines.selectOption({ label: '测试机' })
  await input.fill(record.description)
  await button('完成条件').click()
  await page.getByRole('textbox', { name: '完成条件 1' }).fill('读取配置')
  await page.getByRole('textbox', { name: '完成条件 1' }).press('Enter')
  await page.getByRole('textbox', { name: '完成条件 2' }).fill('核对结果')
  assert.equal(await page.locator('main').evaluate(el => el.scrollWidth > el.clientWidth), false)
  await page.evaluate(() => {
    const submit = document.querySelector('.composer button[type=submit]')
    submit.click()
    submit.click()
  })
  await page.getByText('已受理', { exact: true }).waitFor()
  assert.deepEqual(await savedSubmission(page), { key, id: record.id })
  assert.equal(await page.getByRole('dialog').count(), 0)
  const details = button('查看详情，检查示例配置')
  await details.press('Enter')
  const dialog = page.getByRole('dialog', { name: '任务详情' })
  await dialog.getByText('核对结果').waitFor()
  assert.equal(await dialog.getByText(/验证起点/).count(), 0)
  await page.keyboard.press('Escape')
  await dialog.waitFor({ state: 'hidden' })
  result = { ...record, status: 'unknown', blocker: 'execution_unconfirmed', startVersion: '2.6.1.0' }
  await page.reload()
  await page.getByText(/正在核对结果/).waitFor()
  assert.equal(await page.getByRole('dialog').count(), 0)
  result = { ...record, status: 'blocked', blocker: 'submission_not_dispatched', startVersion: '2.6.1.0' }
  await button('刷新状态').click()
  await page.getByText(/尚未派发/).waitFor()
  await button('继续提交').waitFor()
  result = { ...record, status: 'passed', startVersion: '2.6.1.0', result: { summary: '检查符合要求' } }
  await button('刷新状态').click()
  await page.getByText('验证通过', { exact: true }).waitFor()
  await details.click()
  await dialog.getByText('验证起点 2.6.1.0').waitFor()
  await dialog.getByText('检查符合要求').waitFor()
  assert.doesNotMatch(await page.locator('body').innerText(), /original-task|test-runner|private-repo|private-project/)
  assert.deepEqual(taskRequests(traffic), [
    ['POST', submit], ['GET', task], ['GET', task], ['GET', task],
  ])
})

for (const scenario of ['合成接口', '选机未就绪', '来源不一致', '提交前选机撤销']) {
  test(scenario + '时不提交', async t => {
    let reads = 0
    const { page, traffic, button, input } = await open(t, {
      mode: scenario === '合成接口' ? 'demo' : 'live',
      reply: async (route, request, path) => {
        assert.equal(path, catalog)
        assert.equal(request.method(), 'GET')
        reads++
        const blocked = scenario === '选机未就绪' || (scenario === '提交前选机撤销' && reads > 1)
        return route.fulfill({ json: {
          ...settings,
          source: ['合成接口', '来源不一致'].includes(scenario) ? 'demo' : 'live',
          defaultMachineId: blocked ? 'offline-runner' : 'local-runner',
          machines: blocked ? settings.machines.slice(1) : settings.machines,
        } })
      },
    })
    await input.fill('保留的验证草稿')
    const message = {
      合成接口: '当前使用合成接口', 选机未就绪: '执行机离线',
      来源不一致: '研发范围与当前入口不一致', 提交前选机撤销: '执行条件已变化',
    }
    if (scenario === '提交前选机撤销') await button('提交验证').click()
    await page.getByText(new RegExp(message[scenario])).filter({ visible: true }).first().waitFor()
    await input.press('Control+Enter')
    assert.equal(await input.inputValue(), '保留的验证草稿')
    assert(!traffic.some(([method]) => method === 'POST'))
    if (scenario === '合成接口') assert(!traffic.some(([, path]) => path === productsRoute))
    assert.doesNotMatch(await page.locator('body').innerText(), /秘密地址/)
  })
}

test('Runner 不可用也能核对原键，另一会话查无后仍锁定，原会话找回同一单', async t => {
  let key
  let actor = 'A'
  let posts = 0
  const { page, button, input, traffic } = await open(t, {
    reply: (route, request, path) => {
      if (path === catalog) return posts
        ? route.fulfill({ status: 503, json: { code: 'catalog_unavailable' } })
        : route.fulfill({ json: settings })
      if (path === task) return route.fulfill({ json: record })
      posts++
      if (posts === 1) {
        key = request.headers()['idempotency-key']
        return route.abort('failed')
      }
      assert.equal(request.headers()['idempotency-key'], key)
      assert.deepEqual(request.postDataJSON(), { mode: 'recover' })
      return actor === 'A' ? route.fulfill({ json: record }) :
        route.fulfill({ status: 404, json: { code: 'task_not_found' } })
    },
  })
  await input.fill(record.description)
  await button('提交验证').click()
  await page.getByText(/^提交结果待核对，暂无任务编号/).waitFor()
  assert.equal(await input.inputValue(), record.description)
  actor = 'B'
  await page.reload()
  await page.getByText(/^上次提交结果待核对，暂无任务编号/).waitFor()
  assert.deepEqual(await savedSubmission(page), { key })
  assert.equal(posts, 1)
  await button('核对原单').click()
  await page.getByText(/当前会话查不到原单/).waitFor()
  assert.deepEqual(await savedSubmission(page), { key })
  assert(await button('提交验证').isDisabled())
  actor = 'A'
  await button('核对原单').click()
  await page.getByText('已受理', { exact: true }).waitFor()
  assert.deepEqual(await savedSubmission(page), { key, id: record.id })
  await page.reload()
  await page.getByText('已受理', { exact: true }).waitFor()
  assert.deepEqual(taskRequests(traffic), [
    ['POST', submit], ['POST', submit], ['POST', submit], ['GET', task],
  ])
})


test('回查遇到过期会话，清除页面上的上次结果并保持写入次数', async t => {
  const { page, button, input, traffic } = await open(t, {
    reply: (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: settings })
      if (path === submit) return route.fulfill({ status: 201, json: { ...record, status: 'running' } })
      return route.fulfill({ status: 401, json: { code: 'authentication_required', url: 'https://internal.invalid' } })
    },
  })
  await input.fill(record.description)
  await button('提交验证').click()
  await page.getByText('处理中', { exact: true }).waitFor()
  await button('刷新状态').click()
  await page.getByText(/会话已失效/).waitFor()
  assert.equal(await button('查看详情，检查示例配置').count(), 0)
  assert.doesNotMatch(await page.locator('body').innerText(), /internal.invalid/)
  assert.deepEqual(taskRequests(traffic), [['POST', submit], ['GET', task]])
})


test('Task 明确拒绝失效的研发上下文时保留草稿并允许改选', async t => {
  let submissions = 0
  const { page, button, input } = await open(t, {
    reply: async (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: submissions ? {
        ...settings, machines: settings.machines.filter(machine => machine.id !== 'local-runner'),
      } : settings })
      submissions++
      if (submissions === 1) {
        return route.fulfill({ status: 409, json: { code: 'development_context_blocked' } })
      }
      assert.equal(request.postDataJSON().executionBindingId, 'test-runner')
      return route.fulfill({ status: 201, json: record })
    },
  })
  await input.fill(record.description)
  await button('提交验证').click()
  await page.getByText('执行条件已变化，请重新核对本地执行机').waitFor()
  assert.equal(await input.inputValue(), record.description)
  await page.getByRole('combobox', { name: '本地执行机' }).selectOption({ label: '测试机' })
  await button('提交验证').click()
  await page.getByText('已受理', { exact: true }).waitFor()
  assert.equal(submissions, 2)
})


test('文本 404 不能解除待核对或发出第二单', async t => {
  let key
  const { page, button, input, traffic } = await open(t, {
    reply: (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: settings })
      key = request.headers()['idempotency-key']
      return route.fulfill({ status: 404, contentType: 'text/plain', body: 'route unavailable' })
    },
  })
  await input.fill(record.description)
  await button('提交验证').click()
  await page.getByText(/^提交结果待核对，暂无任务编号/).waitFor()
  assert.equal(await input.inputValue(), record.description)
  assert(await button('提交验证').isDisabled())
  await input.press('Control+Enter')
  await page.reload()
  await page.getByText(/^上次提交结果待核对，暂无任务编号/).waitFor()
  assert(await button('提交验证').isDisabled())
  assert.deepEqual(taskRequests(traffic), [['POST', submit]])
})

test('通过回执缺摘要或有效基线时留在待核对，补齐后才显示通过', async t => {
  let result = { ...record, status: 'passed' }
  const { page, button, input, traffic } = await open(t, {
    reply: (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: settings })
      if (path === submit) return route.fulfill({ status: 201, json: record })
      return route.fulfill({ json: result })
    },
  })
  await input.fill(record.description)
  await button('提交验证').click()
  await page.getByText('已受理', { exact: true }).waitFor()
  for (const fields of [
    {}, { startVersion: '2.6.1.0' }, { startVersion: '2.6.1.0', result: { summary: '   ' } },
    { startVersion: '2.6.2.0', result: { summary: '符合要求' } },
  ]) {
    result = { ...record, status: 'passed', ...fields }
    const response = page.waitForResponse(r => new URL(r.url()).pathname === task)
    await button('刷新状态').click()
    await response
    await page.getByText(/结果待核对/).waitFor()
    assert.equal(await page.getByText('验证通过', { exact: true }).count(), 0)
  }
  result = { ...record, status: 'passed', startVersion: '2.6.1.0', result: { summary: '符合要求' } }
  await button('刷新状态').click()
  await page.getByText('验证通过', { exact: true }).waitFor()
  assert.equal(traffic.filter(([method]) => method === 'POST').length, 1)
})


test('只有明确继续才提交恢复动作，保持原键并拒收其他业务单', async t => {
  let key
  let continued = 0
  let result = { ...record, status: 'blocked', blocker: 'submission_not_dispatched' }
  const { page, button, input, traffic } = await open(t, {
    reply: (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: settings })
      if (path === task) return route.fulfill({ json: result })
      if (!key) {
        key = request.headers()['idempotency-key']
        return route.fulfill({ status: 201, json: record })
      }
      assert.equal(request.headers()['idempotency-key'], key)
      assert.deepEqual(request.postDataJSON(), { mode: 'recover', continueIfUnsent: true })
      continued++
      if (continued === 1) {
        return route.fulfill({ json: { ...result, id: 'other-task', url: '/api/task/v1/tasks/other-task' } })
      }
      result = { ...record, status: 'queued' }
      return route.fulfill({ json: result })
    },
  })
  await input.fill(record.description)
  await button('提交验证').click()
  await page.getByText('已受理', { exact: true }).waitFor()
  await button('刷新状态').click()
  await page.getByText(/尚未派发/).waitFor()
  assert.equal(continued, 0)
  await button('继续提交').click()
  await page.getByText('暂无法核对原单，请稍后再查。', { exact: true }).waitFor()
  assert.deepEqual(await savedSubmission(page), { key, id: record.id })
  assert.equal(await button('继续提交').count(), 0)
  await button('刷新状态').click()
  await button('继续提交').click()
  await page.getByText('排队中', { exact: true }).waitFor()
  assert.equal(await button('继续提交').count(), 0)
  assert.deepEqual(await savedSubmission(page), { key, id: record.id })
  assert.deepEqual(taskRequests(traffic), [
    ['POST', submit], ['GET', task], ['POST', submit], ['GET', task], ['POST', submit],
  ])
})


test('仓库解绑时初载和手动刷新仍读原单，继续保持不可用', async t => {
  const stored = { key: 'original-key', id: record.id }
  const catalogGate = Promise.withResolvers()
  t.after(catalogGate.resolve)
  const { page, button, traffic } = await open(t, {
    stored,
    reply: async (route, request, path) => {
      if (path === catalog) {
        await catalogGate.promise
        return route.fulfill({ status: 409, json: { code: 'repository_unconfigured' } })
      }
      assert.equal(path, task)
      return route.fulfill({ json: {
        ...record, status: 'blocked', blocker: 'submission_not_dispatched',
      } })
    },
  })
  await page.getByText(/尚未派发/).waitFor()
  assert.equal(await page.getByRole('dialog').count(), 0)
  catalogGate.resolve()
  await button('重新核对研发范围').waitFor()
  assert.equal(await button('继续提交').count(), 0)
  await button('查看详情，检查示例配置').click()
  await page.getByRole('dialog').getByText('读取配置', { exact: true }).waitFor()
  await page.keyboard.press('Escape')
  const refreshed = page.waitForResponse(response => response.url() === origin + task)
  await button('刷新状态').click()
  await refreshed
  assert.deepEqual(taskRequests(traffic), [['GET', task], ['GET', task]])
  assert.deepEqual(await savedSubmission(page), stored)
})

for (const [status, code, message] of [
  [401, 'authentication_required', /会话已失效/],
  [403, 'development_forbidden', /无权/],
  [404, 'task_not_found', /原任务暂不可查看/],
  [503, 'catalog_unavailable', /暂无法确认原单读权/],
]) {
  test('原单读回 ' + status + ' 隐藏已打开的旧详情并保留索引', async t => {
    const stored = { key: 'original-key', id: record.id }
    const denial = Promise.withResolvers()
    t.after(denial.resolve)
    let reads = 0
    const { page, button, traffic } = await open(t, {
      stored,
      reply: async (route, request, path) => {
        if (path === catalog) return route.fulfill({ json: settings })
        assert.equal(path, task)
        if (++reads === 1) return route.fulfill({ json: record })
        await denial.promise
        return route.fulfill({ status, json: { code } })
      },
    })
    await button('查看详情，检查示例配置').waitFor()
    await button('刷新状态').click()
    await button('查看详情，检查示例配置').click()
    const detail = page.getByRole('dialog', { name: '任务详情' })
    await detail.getByText('读取配置', { exact: true }).waitFor()
    denial.resolve()
    await page.getByText(message).waitFor()
    await detail.waitFor({ state: 'hidden' })
    assert.equal(await page.getByText('读取配置', { exact: true }).count(), 0)
    assert.equal(await button('查看详情，检查示例配置').count(), 0)
    assert.deepEqual(await savedSubmission(page), stored)
    assert.deepEqual(taskRequests(traffic), [['GET', task], ['GET', task]])
  })
}

test('会话失效后忽略已经在途的读回成功响应', async t => {
  const stored = { key: 'original-key', id: record.id }
  const pendingRead = Promise.withResolvers()
  const readStarted = Promise.withResolvers()
  t.after(() => { readStarted.resolve(); pendingRead.resolve() })
  const { page, button, traffic } = await open(t, {
    stored,
    reply: async (route, request, path) => {
      if (path === catalog) {
        await readStarted.promise
        return route.fulfill({ status: 401, json: { code: 'authentication_required' } })
      }
      assert.equal(path, task)
      readStarted.resolve()
      await pendingRead.promise
      return route.fulfill({ json: record })
    },
  })
  await page.getByText(/会话已失效/).waitFor()
  const response = page.waitForResponse(read => read.url() === origin + task)
  pendingRead.resolve()
  await response
  await page.evaluate(() => new Promise(requestAnimationFrame))
  assert.equal(await button('刷新状态').count(), 0)
  assert.equal(await page.getByText(visibleProduct.name, { exact: true }).count(), 0)
  assert.equal(await button('查看详情，检查示例配置').count(), 0)
  assert.deepEqual(await savedSubmission(page), stored)
  assert.deepEqual(taskRequests(traffic), [['GET', task]])
})


test('live 挂载前只读一次产品列表，按精确 ID 展示目录名称', async t => {
  const { page, button, traffic } = await open(t, {
    attributes: 'data-product-id="sample" data-maintenance-line="2.6.1"',
    list: (route, request) => {
      assert.equal(request.method(), 'GET')
      return route.fulfill({ json: {
        products: [{ id: 'Sample', name: '另一产品' }, visibleProduct],
      } })
    },
    reply: (route, request, path) => {
      assert.equal(path, catalog)
      return route.fulfill({ json: settings })
    },
  })
  await page.getByText(visibleProduct.name, { exact: true }).waitFor()
  await button('提交验证').and(page.locator('button:not([disabled])')).waitFor()
  await page.getByText('维护线 2.6.1', { exact: true }).waitFor()
  assert.equal(await page.getByText('另一产品', { exact: true }).count(), 0)
  assert.deepEqual(traffic, [['GET', productsRoute], ['GET', catalog]])
})

for (const [label, response, message] of [
  ['目标缺失', { json: { products: [{ id: 'Sample', name: '不可回退项' }] } }, '当前产品不可用'],
  ['目标重复', { json: { products: [visibleProduct, { ...visibleProduct, name: '重复名称' }] } }, '暂无法核对当前产品'],
  ['产品名空白', { json: { products: [{ ...visibleProduct, name: '  ' }] } }, '暂无法核对当前产品'],
  ['会话失效', { status: 401, json: { code: 'authentication_required' } }, '会话已失效'],
  ['目录不可用', { status: 503, json: { code: 'catalog_unavailable' } }, '暂无法核对当前产品'],
]) {
  test('产品列表' + label + '时不挂载旧产品与任务', async t => {
    const stored = { key: 'original-key', id: record.id }
    const { page, button, traffic } = await open(t, {
      stored, list: route => route.fulfill(response),
      reply: route => route.abort(),
    })
    await page.getByRole('alert').filter({ hasText: message }).waitFor()
    assert.doesNotMatch(await page.locator('body').innerText(), /验证产品|Catalog 核准产品|检查示例配置/)
    assert.equal(await button('提交验证').count(), 0)
    assert.deepEqual(traffic, [['GET', productsRoute]])
    assert.deepEqual(await savedSubmission(page), stored)
  })
}

test('历史恢复撤下已显示的产品与原单，重新按当前会话核准', async t => {
  const stored = { key: 'original-key', id: record.id }
  let returned = false
  const { page, button, traffic } = await open(t, {
    stored,
    list: route => route.fulfill({ json: { products: returned ? [] : [visibleProduct] } }),
    reply: (route, request, path) => route.fulfill({ json: path === task ? record : settings }),
  })
  await button('查看详情，检查示例配置').click()
  const detail = page.getByRole('dialog', { name: '任务详情' })
  await detail.getByText('读取配置', { exact: true }).waitFor()
  returned = true
  await page.evaluate(() => {
    window.dispatchEvent(new PageTransitionEvent('pagehide', { persisted: true }))
    window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true }))
  })
  await page.getByRole('alert').filter({ hasText: '当前产品不可用' }).waitFor()
  assert.equal(await detail.count(), 0)
  assert.equal(await page.getByText(visibleProduct.name, { exact: true }).count(), 0)
  assert.equal(await button('提交验证').count(), 0)
  assert.equal(traffic.filter(([, path]) => path === productsRoute).length, 2)
  assert.deepEqual(taskRequests(traffic), [['GET', task]])
  assert.deepEqual(await savedSubmission(page), stored)
})

test('旧会话迟到的列表响应不可覆盖恢复后新会话的结果', async t => {
  const delayed = Promise.withResolvers()
  const started = Promise.withResolvers()
  t.after(delayed.resolve)
  let requests = 0
  let finishedOld = Promise.resolve()
  const { page, traffic } = await open(t, {
    list: route => {
      if (++requests === 1) {
        started.resolve()
        finishedOld = delayed.promise.then(() => route.fulfill({ json: { products: [visibleProduct] } })).catch(() => {})
        return finishedOld
      }
      return route.fulfill({ json: { products: [] } })
    },
    reply: route => route.abort(),
  })
  await started.promise
  await page.evaluate(() => {
    window.dispatchEvent(new PageTransitionEvent('pagehide', { persisted: true }))
    window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true }))
  })
  await page.getByRole('alert').filter({ hasText: '当前产品不可用' }).waitFor()
  delayed.resolve()
  await finishedOld
  assert.equal(await page.getByText(visibleProduct.name, { exact: true }).count(), 0)
  assert.deepEqual(traffic, [['GET', productsRoute], ['GET', productsRoute]])
})
