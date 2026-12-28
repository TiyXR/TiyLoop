import { test, after } from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { chromium } from 'playwright-core'

const origin = 'https://workbench.invalid'
const loginRoute = '/api/auth/password'
const logoutRoute = '/api/auth/logout'
const productsRoute = '/api/catalog/v1/products'
const visibleProduct = { id: 'sample', name: 'Catalog 核准产品' }
const catalog = '/api/catalog/v1/products/sample/development-context'
const enrollment = '/api/catalog/v1/products/sample/enrollment'
const submit = '/api/task/v1/products/sample/requirements'
const task = '/api/task/v1/tasks/original-task'
const actorA = '9007199254740993'
const actorB = '9007199254740992'
const legacyStorageKey = 'tiyloop.requirement.' + JSON.stringify(['live', 'sample', '2.6.1'])
const actorStorageKey = actorId => 'tiyloop.requirement.v2.' + JSON.stringify(['live', actorId, 'sample', '2.6.1'])
const savedSubmission = (page, actorId = actorA) =>
  page.evaluate(key => JSON.parse(sessionStorage.getItem(key)), actorStorageKey(actorId))
const visible = (products = [visibleProduct], actorId = actorA) => ({ actorId, products })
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

async function open(t, { mode = 'live', width = 1200, stored, legacyRaw, attributes = scope, list, reply, auth, enroll, cookies = [] } = {}) {
  browser ??= chromium.launch({ channel: process.env.TEST_BROWSER || 'msedge', headless: true })
  const session = await (await browser).newContext({ viewport: { width, height: 768 }, reducedMotion: 'reduce' })
  session.setDefaultTimeout(4000)
  if (cookies.length) await session.addCookies(cookies)
  const page = await session.newPage()
  if (stored || legacyRaw !== undefined) {
    await page.addInitScript(({ key, stored, legacyKey, legacyRaw }) => {
      if (stored && sessionStorage.getItem(key) === null) sessionStorage.setItem(key, JSON.stringify(stored))
      if (legacyRaw !== undefined && sessionStorage.getItem(legacyKey) === null) sessionStorage.setItem(legacyKey, legacyRaw)
    }, { key: actorStorageKey(actorA), stored, legacyKey: legacyStorageKey, legacyRaw })
  }
  const source = await readFile(process.env.WORKBENCH_PREVIEW ??
    new URL('../../../artifacts/design/workbench/index.html', import.meta.url), 'utf8')
  const html = source.replace('id="app"', `id="app" data-workbench-mode="${mode}" ${attributes}`)
  const traffic = []
  const unexpected = []
  const observe = tab => tab.on('pageerror', error => unexpected.push(error.message))
  observe(page)
  session.on('page', observe)
  await session.route('**/*', async route => {
    const request = route.request()
    const url = new URL(request.url())
    if (url.origin === origin && url.pathname === '/') {
      return route.fulfill({ contentType: 'text/html; charset=utf-8', body: html })
    }
    if (url.origin === origin && auth && [loginRoute, logoutRoute].includes(url.pathname)) {
      traffic.push([request.method(), url.pathname])
      return auth(route, request, url.pathname)
    }
    if (url.origin === origin && url.pathname === productsRoute) {
      traffic.push([request.method(), url.pathname])
      return list ? list(route, request) : route.fulfill({ json: visible() })
    }
    if (url.origin === origin && url.pathname === enrollment) {
      traffic.push([request.method(), url.pathname])
      return enroll ? enroll(route, request) : route.fulfill({ status: 404, json: { code: 'product_not_found' } })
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
    page, session, traffic, button: name => page.getByRole('button', { name, exact: true }),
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
      assert.equal(request.headers()['x-tiyloop-expected-actor'], actorA)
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
      assert.equal(request.headers()['x-tiyloop-expected-actor'], actorA)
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
  await button('登录').waitFor()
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
      return route.fulfill({ json: visible([{ id: 'Sample', name: '另一产品' }, visibleProduct]) })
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
  ['目标缺失', { json: visible([{ id: 'Sample', name: '不可回退项' }]) }, '当前账号暂不能确认此项登记'],
  ['目标重复', { json: visible([visibleProduct, { ...visibleProduct, name: '重复名称' }]) }, '暂无法核对当前产品'],
  ['产品名空白', { json: visible([{ ...visibleProduct, name: '  ' }]) }, '暂无法核对当前产品'],
  ['会话失效', { status: 401, json: { code: 'authentication_required' } }, '会话已失效'],
  ['目录不可用', { status: 503, json: { code: 'catalog_unavailable' } }, '暂无法核对当前产品'],
]) {
  test('产品列表' + label + '时不挂载旧产品与任务', async t => {
    const stored = { key: 'original-key', id: record.id }
    const { page, button, traffic } = await open(t, {
      stored, list: route => route.fulfill(response),
      reply: route => route.abort(),
    })
    await page.getByText(new RegExp(message)).waitFor()
    if (label === '会话失效') await button('登录').waitFor()
    assert.doesNotMatch(await page.locator('body').innerText(), /验证产品|Catalog 核准产品|检查示例配置/)
    assert.equal(await button('提交验证').count(), 0)
    assert.deepEqual(traffic, label === '目标缺失' ? [['GET', productsRoute], ['GET', enrollment]] : [['GET', productsRoute]])
    assert.deepEqual(await savedSubmission(page), stored)
  })
}

test('历史恢复撤下已显示的产品与原单，重新按当前会话核准', async t => {
  const stored = { key: 'original-key', id: record.id }
  let returned = false
  const { page, button, traffic } = await open(t, {
    stored,
    list: route => route.fulfill({ json: visible(returned ? [] : [visibleProduct]) }),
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
  await page.getByText('当前账号暂不能确认此项登记', { exact: false }).waitFor()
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
        finishedOld = delayed.promise.then(() => route.fulfill({ json: visible() })).catch(() => {})
        return finishedOld
      }
      return route.fulfill({ json: visible([]) })
    },
    reply: route => route.abort(),
  })
  await started.promise
  await page.evaluate(() => {
    window.dispatchEvent(new PageTransitionEvent('pagehide', { persisted: true }))
    window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true }))
  })
  await page.getByText('当前账号暂不能确认此项登记', { exact: false }).waitFor()
  delayed.resolve()
  await finishedOld
  assert.equal(await page.getByText(visibleProduct.name, { exact: true }).count(), 0)
  assert.deepEqual(traffic, [['GET', productsRoute], ['GET', productsRoute], ['GET', enrollment]])
})


const fixtureCookie = 'agentflow_user=login-fixture; Path=/; Secure; HttpOnly; SameSite=Lax'
const clearedCookie = 'agentflow_user=; Path=/; Max-Age=0; Secure; HttpOnly; SameSite=Lax'
const sessionRequired = { status: 401, json: { code: 'authentication_required' } }

async function visibleAfterLogin(route, request) {
  const cookie = await request.headerValue('cookie')
  return cookie?.includes('agentflow_user=login-fixture')
    ? route.fulfill({ json: visible() })
    : route.fulfill(sessionRequired)
}

async function fillLogin(page, login = 'sample-user') {
  await page.getByLabel('登录名', { exact: true }).fill(login)
  await page.getByLabel('密码', { exact: true }).fill('fixture-password')
}

test('本站登录核准 Cookie 后仅回查原单，退出需再次核对会话', async t => {
  const stored = { key: 'original-key', id: record.id }
  const { page, button, traffic } = await open(t, {
    stored, list: visibleAfterLogin, width: 320,
    reply: (route, request, path) => route.fulfill(path === task
      ? { json: record }
      : { status: 409, json: { code: 'repository_unconfigured' } }),
    auth: async (route, request, path) => {
      assert.equal(request.method(), 'POST')
      assert.equal(await request.headerValue('origin'), origin)
      if (path === loginRoute) {
        assert.deepEqual(request.postDataJSON(), { login: 'sample-user', password: 'fixture-password' })
        return route.fulfill({ json: { user: { internal: '内部会话正文' } }, headers: { 'set-cookie': fixtureCookie } })
      }
      assert.equal(request.postData(), null)
      return route.fulfill({ status: 204, headers: { 'set-cookie': clearedCookie } })
    },
  })
  await fillLogin(page)
  assert.equal(await page.locator('main').evaluate(el => el.scrollWidth > el.clientWidth), false)
  await button('登录').evaluate(element => { element.click(); element.click() })
  await button('查看详情，检查示例配置').waitFor()
  await page.getByText(visibleProduct.name, { exact: true }).waitFor()
  assert.equal(await page.getByText('内部会话正文').count(), 0)
  assert.deepEqual(await savedSubmission(page), stored)
  assert.equal(await page.evaluate(() => document.cookie.includes('agentflow_user')), false)
  await button('退出登录').click()
  await page.getByText('已退出登录。', { exact: true }).waitFor()
  assert.equal(await button('查看详情，检查示例配置').count(), 0)
  assert.deepEqual(await savedSubmission(page), stored)
  const storedValues = await page.evaluate(() => JSON.stringify([Object.entries(sessionStorage), Object.entries(localStorage)]))
  assert.doesNotMatch(storedValues, /fixture-password|sample-user|login-fixture/)
  assert.deepEqual(taskRequests(traffic), [['GET', task]])
  assert.deepEqual(traffic.filter(([method]) => method === 'POST'), [['POST', loginRoute], ['POST', logoutRoute]])
  assert.equal(traffic.filter(([, path]) => path === productsRoute).length, 3)
})

test('登录错误和原生成功但 Catalog 仍拒绝时都留在本站', async t => {
  let attempts = 0
  const { page, button, traffic } = await open(t, {
    list: visibleAfterLogin,
    reply: route => route.abort(),
    auth: (route, request, path) => {
      assert.equal(path, loginRoute)
      attempts++
      const status = [401, 429, 302, 200][attempts - 1]
      return route.fulfill({
        status, body: 'https://internal.invalid',
        ...(status === 302 ? { headers: { location: 'https://internal.invalid' } } : {}),
      })
    },
  })
  for (const message of [/登录名或密码不正确/, /尝试次数过多/, /登录暂不可用/, /会话已失效/]) {
    await fillLogin(page)
    await button('登录').click()
    await page.getByText(message).waitFor()
    assert.equal(await page.getByLabel('密码', { exact: true }).inputValue(), '')
    assert.equal(await button('提交验证').count(), 0)
  }
  assert.doesNotMatch(await page.locator('body').innerText(), /internal.invalid/)
  assert.deepEqual(taskRequests(traffic), [])
  assert.equal(attempts, 4)
})

test('重新登录保留无 ID 的待核原键，恢复须由用户发起', async t => {
  const stored = { key: 'original-key' }
  const { page, button, traffic } = await open(t, {
    stored, list: visibleAfterLogin,
    auth: route => route.fulfill({ status: 200, headers: { 'set-cookie': fixtureCookie } }),
    reply: (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: settings })
      assert.equal(path, submit)
      assert.equal(request.headers()['idempotency-key'], stored.key)
      assert.deepEqual(request.postDataJSON(), { mode: 'recover' })
      return route.fulfill({ json: record })
    },
  })
  await fillLogin(page)
  await button('登录').click()
  await button('核对原单').waitFor()
  assert.deepEqual(taskRequests(traffic), [])
  assert.equal(await button('提交验证').isDisabled(), true)
  await button('核对原单').click()
  await button('查看详情，检查示例配置').waitFor()
  assert.deepEqual(taskRequests(traffic), [['POST', submit]])
})

test('退出响应成功但会话仍有效时不显示已退出，须显式重试', async t => {
  let exits = 0
  const { page, button, traffic } = await open(t, {
    list: visibleAfterLogin,
    reply: route => route.fulfill({ json: settings }),
    auth: (route, request, path) => {
      if (path === loginRoute) return route.fulfill({ status: 200, headers: { 'set-cookie': fixtureCookie } })
      exits++
      return route.fulfill({ status: 200, ...(exits === 2 ? { headers: { 'set-cookie': clearedCookie } } : {}) })
    },
  })
  await fillLogin(page)
  await button('登录').click()
  await button('退出登录').click()
  await page.getByText('暂无法确认退出，请重试。').waitFor()
  assert.equal(await page.getByText(visibleProduct.name, { exact: true }).count(), 0)
  assert.equal(await button('登录').count(), 0)
  assert.equal(exits, 1)
  await returnFromHistory(page)
  await page.getByText('暂无法确认退出，请重试。').waitFor()
  await page.reload()
  await page.getByText('暂无法确认退出，请重试。').waitFor()
  assert.equal(await page.getByText(visibleProduct.name, { exact: true }).count(), 0)
  assert.equal(exits, 1)
  await button('重试退出').click()
  await page.getByText('已退出登录。', { exact: true }).waitFor()
  assert.equal(exits, 2)
  assert.deepEqual(taskRequests(traffic), [])
})


test('退出期间迟到的提交回执不覆盖重新登录后的待核原键', async t => {
  const writing = Promise.withResolvers()
  const finish = Promise.withResolvers()
  t.after(finish.resolve)
  const { page, button, input, traffic } = await open(t, {
    list: visibleAfterLogin,
    auth: (route, request, path) => route.fulfill({
      status: 200, headers: { 'set-cookie': path === loginRoute ? fixtureCookie : clearedCookie },
    }),
    reply: async (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: settings })
      assert.equal(path, submit)
      writing.resolve(request.headers()['idempotency-key'])
      await finish.promise
      return route.fulfill({ status: 201, json: record })
    },
  })
  await fillLogin(page)
  await button('登录').click()
  await input.fill(record.description)
  await button('提交验证').click()
  const key = await writing.promise
  await button('退出登录').click()
  await page.getByText('已退出登录。', { exact: true }).waitFor()
  await fillLogin(page)
  await button('登录').click()
  await button('核对原单').waitFor()
  const receipt = page.waitForResponse(response => response.url() === origin + submit)
  finish.resolve()
  await receipt
  await page.evaluate(() => new Promise(requestAnimationFrame))
  assert.deepEqual(await savedSubmission(page), { key })
  assert.deepEqual(taskRequests(traffic), [['POST', submit]])
  assert.equal(await button('查看详情，检查示例配置').count(), 0)
})

function returnFromHistory(page) {
  return page.evaluate(() => {
    window.dispatchEvent(new PageTransitionEvent('pagehide', { persisted: true }))
    window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true }))
  })
}

for (const [label, actorId] of [['缺失', undefined], ['数值', 42], ['空白', ' 42'], ['零', '0'], ['前导零', '042']]) {
  test('产品列表 actorId ' + label + '时保持工作台撤下', async t => {
    const { page, traffic } = await open(t, {
      stored: { key: 'original-key', id: record.id },
      list: route => route.fulfill({ json: { products: [visibleProduct], actorId } }),
      reply: route => route.abort(),
    })
    await page.getByRole('alert').filter({ hasText: '暂无法核对当前账号' }).waitFor()
    assert.equal(await page.getByText(visibleProduct.name, { exact: true }).count(), 0)
    assert.deepEqual(traffic, [['GET', productsRoute]])
  })
}

test('同一标签页 A→B→A 时只恢复各自分区，B 无 A 的待核锁', async t => {
  let actor = actorA
  const stored = { key: 'a-only-key' }
  const { page, button, traffic } = await open(t, {
    stored,
    list: route => route.fulfill(actor ? { json: visible([visibleProduct], actor) } : sessionRequired),
    auth: (route, request, path) => {
      actor = path === logoutRoute ? null : request.postDataJSON().login === 'account-b' ? actorB : actorA
      return route.fulfill({ status: 204 })
    },
    reply: (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: settings })
      assert.equal(actor, actorA)
      assert.equal(path, submit)
      assert.equal(request.headers()['idempotency-key'], stored.key)
      assert.deepEqual(request.postDataJSON(), { mode: 'recover' })
      return route.fulfill({ json: record })
    },
  })
  await button('核对原单').waitFor()
  await button('退出登录').click()
  await fillLogin(page, 'account-b')
  await button('登录').click()
  await button('提交验证').and(page.locator('button:not([disabled])')).waitFor()
  assert.equal(await button('核对原单').count(), 0)
  assert.deepEqual(await savedSubmission(page), stored)
  assert.equal(await savedSubmission(page, actorB), null)
  await button('退出登录').click()
  await fillLogin(page, 'account-a')
  await button('登录').click()
  await button('核对原单').waitFor()
  assert.deepEqual(taskRequests(traffic), [])
  await button('核对原单').click()
  await button('查看详情，检查示例配置').waitFor()
  assert.deepEqual(await savedSubmission(page), { ...stored, id: record.id })
  assert.deepEqual(taskRequests(traffic), [['POST', submit]])
})

test('旧槽既不自动查询也不锁定，只有原账号按旧键和原编号命中才迁移', async t => {
  let actor = actorB
  let wrongId = true
  const legacy = { key: 'old-key', id: record.id }
  const legacyRaw = JSON.stringify(legacy)
  const { page, button, traffic } = await open(t, {
    legacyRaw,
    list: route => route.fulfill(actor ? { json: visible([visibleProduct], actor) } : sessionRequired),
    auth: (route, request, path) => {
      actor = path === logoutRoute ? null : actorA
      return route.fulfill({ status: 204 })
    },
    reply: (route, request, path) => {
      if (path === catalog) return route.fulfill({ json: settings })
      assert.equal(path, submit)
      assert.equal(request.headers()['idempotency-key'], legacy.key)
      assert.deepEqual(request.postDataJSON(), { mode: 'recover' })
      if (actor === actorB) return route.fulfill({ status: 404, json: { code: 'task_not_found' } })
      return route.fulfill({ json: wrongId ? { ...record, id: 'wrong-id', url: '/api/task/v1/tasks/wrong-id' } : record })
    },
  })
  const oldSlot = () => page.evaluate(key => sessionStorage.getItem(key), legacyStorageKey)
  await button('提交验证').and(page.locator('button:not([disabled])')).waitFor()
  assert.deepEqual(taskRequests(traffic), [])
  await button('核对旧提交').click()
  await page.getByText(/当前账号查不到这笔旧提交/).waitFor()
  assert.equal(await oldSlot(), legacyRaw)
  assert.equal(await savedSubmission(page, actorB), null)
  assert.equal(await button('提交验证').isDisabled(), false)
  await button('退出登录').click()
  await fillLogin(page)
  await button('登录').click()
  await button('核对旧提交').click()
  await page.getByText(/暂无法核对这笔旧提交/).waitFor()
  assert.equal(await oldSlot(), legacyRaw)
  assert.equal(await savedSubmission(page), null)
  wrongId = false
  await button('核对旧提交').click()
  await button('查看详情，检查示例配置').waitFor()
  assert.equal(await oldSlot(), null)
  assert.deepEqual(await savedSubmission(page), legacy)
  assert.deepEqual(taskRequests(traffic), [['POST', submit], ['POST', submit], ['POST', submit]])
})

for (const legacyRaw of [record.id, 'pending:', '{"key":"invalid key"}']) {
  test('缺少有效归属凭据的旧记录保持原样 ' + legacyRaw, async t => {
    const { page, button, traffic } = await open(t, {
      legacyRaw,
      reply: route => route.fulfill({ json: settings }),
    })
    await page.getByText(/联系 TiyLoop 管理员核对原单/).waitFor()
    await button('提交验证').and(page.locator('button:not([disabled])')).waitFor()
    assert.equal(await button('核对旧提交').count(), 0)
    assert.deepEqual(taskRequests(traffic), [])
    assert.equal(await page.evaluate(key => sessionStorage.getItem(key), legacyStorageKey), legacyRaw)
  })
}

test('退出请求在途时历史恢复只查会话，401 才结束待确认', async t => {
  const started = Promise.withResolvers()
  const release = Promise.withResolvers()
  t.after(release.resolve)
  let signedOut = false
  let exits = 0
  const { page, button, traffic } = await open(t, {
    stored: { key: 'original-key', id: record.id },
    list: route => route.fulfill(signedOut ? sessionRequired : { json: visible() }),
    reply: (route, request, path) => route.fulfill({ json: path === task ? record : settings }),
    auth: async (route, request, path) => {
      assert.equal(path, logoutRoute)
      exits++
      started.resolve()
      await release.promise
      try { await route.fulfill({ status: 204 }) } catch { /* Pagehide can cancel the request. */ }
    },
  })
  await button('查看详情，检查示例配置').waitFor()
  await button('退出登录').click()
  await started.promise
  await returnFromHistory(page)
  await page.getByText('暂无法确认退出，请重试。').waitFor()
  assert.equal(await page.getByText(visibleProduct.name, { exact: true }).count(), 0)
  assert.deepEqual(taskRequests(traffic), [['GET', task]])
  assert.equal(exits, 1)
  release.resolve()
  signedOut = true
  await returnFromHistory(page)
  await page.getByText('已退出登录。', { exact: true }).waitFor()
  assert.equal(await page.evaluate(() => sessionStorage.getItem('tiyloop.exit-pending')), null)
  assert.equal(exits, 1)
  assert.deepEqual(taskRequests(traffic), [['GET', task]])
})

test('当前账号已有原单时保留其索引及旧槽', async t => {
  const stored = { key: 'existing-key', id: record.id }
  const legacyRaw = JSON.stringify({ key: 'old-key' })
  const { page, button, traffic } = await open(t, {
    stored, legacyRaw,
    reply: (route, request, path) => route.fulfill({ json: path === task ? record : settings }),
  })
  await button('查看详情，检查示例配置').waitFor()
  assert.equal(await button('核对旧提交').isDisabled(), true)
  assert.deepEqual(await savedSubmission(page), stored)
  assert.equal(await page.evaluate(key => sessionStorage.getItem(key), legacyStorageKey), legacyRaw)
  assert.deepEqual(taskRequests(traffic), [['GET', task]])
})

const expectedActorHeader = 'x-tiyloop-expected-actor'
const namesByActor = {
  [actorA]: '账号 A 获准产品',
  [actorB]: '账号 B 获准产品',
}
const cookieFor = actor => 'agentflow_user=actor-' + actor + '; Path=/; Secure; HttpOnly; SameSite=Lax'

async function crossTab(t, { stored, legacyRaw } = {}) {
  const requests = []
  const accepted = []
  const ui = await open(t, {
    stored, legacyRaw,
    cookies: [{ name: 'agentflow_user', value: 'actor-' + actorA, url: origin, httpOnly: true, secure: true }],
    list: async (route, request) => {
      assert.equal(await request.headerValue(expectedActorHeader), null)
      const actor = (await request.headerValue('cookie'))?.match(/agentflow_user=actor-([0-9]+)/)?.[1]
      return route.fulfill(actor ? { json: visible([{ ...visibleProduct, name: namesByActor[actor] }], actor) } : sessionRequired)
    },
    auth: (route, request, path) => route.fulfill({
      status: 204,
      headers: { 'set-cookie': path === logoutRoute ? clearedCookie : cookieFor(actorB) },
    }),
    reply: async (route, request, path) => {
      if (path === catalog) {
        assert.equal(await request.headerValue(expectedActorHeader), null)
        return route.fulfill({ json: settings })
      }
      const actor = (await request.headerValue('cookie'))?.match(/agentflow_user=actor-([0-9]+)/)?.[1]
      const expected = await request.headerValue(expectedActorHeader)
      const call = { actor, expected, path, key: await request.headerValue('idempotency-key'), body: request.postDataJSON() }
      requests.push(call)
      if (actor !== expected) {
        return route.fulfill({ status: 409, json: { code: 'actor_changed' }, headers: { 'cache-control': 'no-store' } })
      }
      accepted.push(call)
      return route.fulfill({ json: record })
    },
  })

  async function switchActor() {
    const other = await ui.session.newPage()
    await other.goto(origin)
    await other.getByRole('button', { name: '退出登录', exact: true }).click()
    await fillLogin(other, 'account-b')
    await other.getByRole('button', { name: '登录', exact: true }).click()
    await other.getByText(namesByActor[actorB], { exact: true }).waitFor()
    await ui.page.getByText(namesByActor[actorA], { exact: true }).waitFor()
    return other
  }

  async function rebased() {
    await ui.page.getByText(namesByActor[actorB], { exact: true }).waitFor()
    assert.equal(await ui.page.getByText(namesByActor[actorA], { exact: true }).count(), 0)
  }

  return { ...ui, switchActor, rebased, requests, accepted }
}

test('跨标签页换号后核对旧槽先被拒，重新核准后只能由 B 主动迁移', async t => {
  const legacy = { key: 'legacy-owned-by-b', id: record.id }
  const legacyRaw = JSON.stringify(legacy)
  const { page, button, switchActor, rebased, requests, accepted } = await crossTab(t, { legacyRaw })
  await switchActor()
  await button('核对旧提交').click()
  await rebased()
  assert.deepEqual(requests, [{
    actor: actorB, expected: actorA, path: submit, key: legacy.key, body: { mode: 'recover' },
  }])
  assert.deepEqual(accepted, [])
  assert.equal(await savedSubmission(page, actorA), null)
  assert.equal(await savedSubmission(page, actorB), null)
  assert.equal(await page.evaluate(key => sessionStorage.getItem(key), legacyStorageKey), legacyRaw)

  await button('核对旧提交').click()
  await button('查看详情，检查示例配置').waitFor()
  assert.deepEqual(accepted, [{
    actor: actorB, expected: actorB, path: submit, key: legacy.key, body: { mode: 'recover' },
  }])
  assert.equal(await savedSubmission(page, actorA), null)
  assert.deepEqual(await savedSubmission(page, actorB), legacy)
  assert.equal(await page.evaluate(key => sessionStorage.getItem(key), legacyStorageKey), null)
})

test('跨标签页换号后的首次提交只保留 A 原键，B 不会收到重发', async t => {
  const { page, button, input, switchActor, rebased, requests, accepted } = await crossTab(t)
  await switchActor()
  await input.fill('A 的验证申请')
  await button('提交验证').click()
  await rebased()
  assert.equal(requests.length, 1)
  const [call] = requests
  assert.equal(call.path, submit)
  assert.equal(call.actor, actorB)
  assert.equal(call.expected, actorA)
  assert.equal(call.body.description, 'A 的验证申请')
  assert.match(call.key, /^[a-z0-9-]+$/)
  assert.deepEqual(accepted, [])
  assert.deepEqual(await savedSubmission(page, actorA), { key: call.key })
  assert.equal(await savedSubmission(page, actorB), null)
})

test('跨标签页换号后的已知 ID 读回拒绝过时归属，重核后等待手动刷新', async t => {
  const aTask = { key: 'a-key', id: record.id }
  const bTask = { key: 'b-key', id: 'b-private-task' }
  const { page, button, switchActor, rebased, requests, accepted } = await crossTab(t, { stored: aTask })
  await button('查看详情，检查示例配置').waitFor()
  assert.equal(accepted.length, 1)
  assert.equal(accepted[0].expected, actorA)
  await page.evaluate(({ key, bTask }) => sessionStorage.setItem(key, JSON.stringify(bTask)), {
    key: actorStorageKey(actorB), bTask,
  })
  await switchActor()
  await button('刷新状态').click()
  await rebased()
  await button('刷新状态').waitFor()
  assert.equal(await button('查看详情，检查示例配置').count(), 0)
  assert.deepEqual(requests.map(({ actor, expected, path }) => [actor, expected, path]), [
    [actorA, actorA, task], [actorB, actorA, task],
  ])
  assert.equal(accepted.length, 1)
  assert.deepEqual(await savedSubmission(page, actorA), aTask)
  assert.deepEqual(await savedSubmission(page, actorB), bTask)
})

const approval = {
  product: { id: 'sample', name: '示例交付产品' },
  developmentProject: { id: 'check-project', name: '研发协作项目' },
  repository: { id: 'check-repository', name: '用来确认登记流程的示例代码仓库' },
  machine: { id: 'local-runner', name: '本人的研发工作站' },
}
const enrollmentReceipt = { productId: approval.product.id, defaultMachineId: approval.machine.id }
const emptyBinding = { ...settings, defaultMachineId: null, machines: [] }
const bindingReady = { ...settings, machines: [{ id: approval.machine.id, name: approval.machine.name, state: 'selectable' }] }
const bindingWaiting = { ...settings, machines: [{ id: approval.machine.id, name: approval.machine.name, state: 'blocked', reason: 'offline' }] }
const enrollmentWrites = traffic => traffic.filter(([method, endpoint]) => method === 'POST' && endpoint === enrollment)
const confirmLabel = '确认登记并进入需求页'
const pendingEnrollment = (page, actorId = actorA) => page.evaluate(
  key => JSON.parse(sessionStorage.getItem(key)), 'tiyloop.enrollment.' + JSON.stringify([actorId, 'sample']),
)

function confirmBody(request) {
  assert.equal(request.method(), 'POST')
  assert.deepEqual(request.postDataJSON(), {
    confirmed: true, projectId: approval.developmentProject.id, repositoryId: approval.repository.id,
    runnerId: approval.machine.id,
  })
}

test('研发登记首次缺产品，先预览和聚焦，确认只写一次再读产品及机器', async t => {
  let imported = false
  const { page, button, traffic } = await open(t, {
    width: 320,
    list: route => route.fulfill({ json: visible(imported ? [approval.product] : [{ id: 'other', name: '其他产品' }]) }),
    reply: (route, request, path) => {
      assert.equal(path, catalog)
      assert.equal(imported, true)
      return route.fulfill({ json: bindingWaiting })
    },
    enroll: (route, request) => {
      if (request.method() === 'GET') return route.fulfill({ json: approval })
      confirmBody(request)
      imported = true
      return route.fulfill({ json: enrollmentReceipt })
    },
  })
  await button(confirmLabel).waitFor()
  assert.equal(await page.evaluate(() => document.activeElement.textContent), '确认研发登记')
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false)
  assert.doesNotMatch(await page.locator('main').innerText(), /check-project|check-repository|local-runner|其他产品/)
  assert.equal(enrollmentWrites(traffic).length, 0)
  if (process.env.ENROLL_PREVIEW) await page.screenshot({ path: process.env.ENROLL_PREVIEW })
  await button(confirmLabel).evaluate(button => { button.click(); button.click() })
  await page.getByText('研发登记已确认。', { exact: true }).waitFor()
  assert.equal(await pendingEnrollment(page), null)
  await page.getByText(/执行机离线/).filter({ visible: true }).last().waitFor()
  assert.equal(enrollmentWrites(traffic).length, 1)
  assert.deepEqual(taskRequests(traffic), [])
  assert(traffic.findIndex(([method, path]) => method === 'POST' && path === enrollment) <
    traffic.findIndex(([, path]) => path === catalog))
})

test('研发登记已有产品的空绑定只从空态打开，Esc 和绑定成功均保留草稿', async t => {
  let bound = false
  const { page, button, input, traffic } = await open(t, {
    reply: (route, request, path) => {
      assert.equal(path, catalog)
      return route.fulfill({ json: bound ? bindingReady : emptyBinding })
    },
    enroll: (route, request) => {
      if (request.method() === 'GET') return route.fulfill({ json: approval })
      confirmBody(request)
      bound = true
      return route.fulfill({ json: enrollmentReceipt })
    },
  })
  await input.fill('必须保留的合成草稿')
  const trigger = button('核对可登记的执行机')
  await trigger.press('Enter')
  const dialog = page.getByRole('dialog', { name: '绑定研发执行机' })
  await dialog.getByText(approval.machine.name, { exact: true }).waitFor()
  await page.keyboard.press('Escape')
  await dialog.waitFor({ state: 'hidden' })
  assert.equal(await trigger.evaluate(element => element === document.activeElement), true)
  assert.equal(await input.inputValue(), '必须保留的合成草稿')
  assert.equal(enrollmentWrites(traffic).length, 0)
  await trigger.click()
  await dialog.getByRole('button', { name: '绑定为我的默认执行机' }).click()
  await page.getByText('已绑定为个人默认执行机。', { exact: true }).waitFor()
  assert.equal(await input.inputValue(), '必须保留的合成草稿')
  assert.equal(await page.getByRole('combobox', { name: '本地执行机' }).inputValue(), approval.machine.id)
  assert.equal(enrollmentWrites(traffic).length, 1)
  assert.deepEqual(taskRequests(traffic), [])
})

test('研发登记空绑定时仍可先按 ID 查看原单，普通列表 HTTP 404 不触发预览', async t => {
  const { page, button, traffic } = await open(t, {
    stored: { key: 'original-key', id: record.id },
    reply: (route, request, path) => route.fulfill({ json: path === catalog ? emptyBinding : record }),
  })
  await button('核对可登记的执行机').waitFor()
  await button('查看详情，检查示例配置').click()
  await page.getByRole('dialog').getByText('读取配置', { exact: true }).waitFor()
  assert.deepEqual(taskRequests(traffic), [['GET', task]])
  assert(!traffic.some(([, path]) => path === enrollment))

  const missing = await open(t, {
    list: route => route.fulfill({ status: 404, json: { code: 'product_not_found' } }),
    reply: route => route.abort(),
  })
  await missing.page.getByText('当前产品不可用', { exact: true }).waitFor()
  assert.deepEqual(missing.traffic, [['GET', productsRoute]])
})

test('研发登记结果未知时只核对，产品和本人默认机都确认后才进入', async t => {
  let visibleProductNow = false
  let defaultVerified = false
  const { page, button, traffic } = await open(t, {
    list: route => route.fulfill({ json: visible(visibleProductNow ? [approval.product] : []) }),
    reply: (route, request, path) => {
      assert.equal(path, catalog)
      return route.fulfill({ json: defaultVerified ? bindingReady : emptyBinding })
    },
    enroll: (route, request) => {
      if (request.method() === 'GET') return route.fulfill({ json: approval })
      confirmBody(request)
      visibleProductNow = true
      return route.fulfill({ status: 503, json: { code: 'catalog_unavailable' } })
    },
  })
  await button(confirmLabel).click()
  await page.getByText('登记结果尚未确认，请核对登记结果。').waitFor()
  assert.deepEqual(await pendingEnrollment(page), { mode: 'first', machineId: approval.machine.id })
  await page.reload()
  await page.getByText('上次登记结果尚未确认，请先核对原登记结果。').waitFor()
  assert.equal(await button(confirmLabel).count(), 0)
  assert.equal(await button('重新核对登记信息').count(), 0)
  assert.deepEqual(traffic.filter(([, path]) => path === enrollment), [['GET', enrollment], ['POST', enrollment]])
  await button('重新核对登记结果').click()
  await page.getByText(/尚未核实产品和默认执行机/).waitFor()
  assert.equal(await button(confirmLabel).count(), 0)
  assert.equal(enrollmentWrites(traffic).length, 1)
  defaultVerified = true
  await button('重新核对登记结果').click()
  await page.getByText('研发登记已确认。', { exact: true }).waitFor()
  assert.equal(await pendingEnrollment(page), null)
  assert.equal(enrollmentWrites(traffic).length, 1)
  assert.deepEqual(taskRequests(traffic), [])
})

test('研发登记明确冲突后废弃预览，重读只恢复待确认', async t => {
  let previewReads = 0
  const { page, button, traffic } = await open(t, {
    list: route => route.fulfill({ json: visible([]) }),
    reply: route => route.abort(),
    enroll: (route, request) => {
      if (request.method() === 'GET') {
        previewReads++
        return route.fulfill({ json: approval })
      }
      confirmBody(request)
      return route.fulfill({ status: 409, json: { code: 'enrollment_conflict' } })
    },
  })
  await button(confirmLabel).click()
  await page.getByText('登记目标已变化，请重新核对登记信息。').waitFor()
  assert.equal(await pendingEnrollment(page), null)
  assert.equal(await button(confirmLabel).count(), 0)
  await button('重新核对登记信息').click()
  await button(confirmLabel).waitFor()
  assert.equal(previewReads, 2)
  assert.equal(enrollmentWrites(traffic).length, 1)
})

test('研发登记确认前换账号，旧预览撤下且没有确认 POST', async t => {
  let actor = actorA
  const { page, button, traffic } = await open(t, {
    list: route => route.fulfill({ json: visible(actor === actorA ? [] : [visibleProduct], actor) }),
    reply: route => route.fulfill({ json: settings }),
    enroll: (route, request) => {
      assert.equal(request.method(), 'GET')
      return route.fulfill({ json: approval })
    },
  })
  await button(confirmLabel).waitFor()
  actor = actorB
  await button(confirmLabel).click()
  await page.getByText(visibleProduct.name, { exact: true }).waitFor()
  assert.equal(await page.getByText(approval.machine.name, { exact: true }).count(), 0)
  assert.equal(enrollmentWrites(traffic).length, 0)
  assert.deepEqual(taskRequests(traffic), [])
})

test('研发登记在途历史恢复只核对晚到结果，不再次确认或挂载旧预览', async t => {
  let bound = false
  const writing = Promise.withResolvers()
  const release = Promise.withResolvers()
  t.after(release.resolve)
  const { page, button, traffic } = await open(t, {
    list: route => route.fulfill({ json: visible(bound ? [approval.product] : []) }),
    reply: (route, request, path) => {
      assert.equal(path, catalog)
      return route.fulfill({ json: bindingReady })
    },
    enroll: async (route, request) => {
      if (request.method() === 'GET') return route.fulfill({ json: approval })
      confirmBody(request)
      writing.resolve()
      await release.promise
      try { await route.fulfill({ json: enrollmentReceipt }) } catch { /* Pagehide intentionally aborts the old fetch. */ }
    },
  })
  await button(confirmLabel).click()
  await writing.promise
  assert.deepEqual(await pendingEnrollment(page), { mode: 'first', machineId: approval.machine.id })
  await returnFromHistory(page)
  await page.getByText('上次登记结果尚未确认，请先核对原登记结果。').waitFor()
  await page.reload()
  await page.getByText('上次登记结果尚未确认，请先核对原登记结果。').waitFor()
  assert.deepEqual(traffic.filter(([, path]) => path === enrollment), [['GET', enrollment], ['POST', enrollment]])
  assert.equal(await button(confirmLabel).count(), 0)
  assert.equal(await page.getByText(approval.machine.name, { exact: true }).count(), 0)
  bound = true
  release.resolve()
  await button('重新核对登记结果').click()
  await page.getByText('研发登记已确认。', { exact: true }).waitFor()
  assert.equal(await pendingEnrollment(page), null)
  assert.equal(enrollmentWrites(traffic).length, 1)
})

test('研发登记待核绑定按账号恢复，保留原单且不向另一账号显示待核入口', async t => {
  let actor = actorA
  let bound = false
  const stored = { key: 'original-key', id: record.id }
  const { page, button, traffic } = await open(t, {
    stored,
    list: route => route.fulfill({ json: visible([visibleProduct], actor) }),
    reply: (route, request, path) => route.fulfill({ json: path === task ? record : bound || actor === actorB ? bindingReady : emptyBinding }),
    enroll: (route, request) => {
      if (request.method() === 'GET') return route.fulfill({ json: approval })
      confirmBody(request)
      return route.fulfill({ status: 503, json: { code: 'catalog_unavailable' } })
    },
  })
  await button('核对可登记的执行机').click()
  await button('绑定为我的默认执行机').click()
  await page.getByText('登记结果尚未确认，请核对登记结果。').waitFor()
  assert.deepEqual(await pendingEnrollment(page), { mode: 'bind', machineId: approval.machine.id })
  actor = actorB
  await page.reload()
  await page.getByRole('combobox', { name: '本地执行机' }).waitFor()
  assert.equal(await button('重新核对登记结果').count(), 0)
  assert.equal(await pendingEnrollment(page, actorB), null)

  actor = actorA
  await page.reload()
  await button('查看详情，检查示例配置').waitFor()
  await button('重新核对登记结果').click()
  const dialog = page.getByRole('dialog', { name: '绑定研发执行机' })
  await dialog.getByText('上次登记结果尚未确认，请先核对原登记结果。').waitFor()
  assert.equal(await dialog.getByRole('button', { name: '绑定为我的默认执行机' }).count(), 0)
  bound = true
  await dialog.getByRole('button', { name: '重新核对登记结果' }).click()
  await page.getByText('已绑定为个人默认执行机。', { exact: true }).waitFor()
  assert.equal(await pendingEnrollment(page), null)
  assert.deepEqual(await savedSubmission(page), stored)
  assert.deepEqual(taskRequests(traffic), [['GET', task], ['GET', task]])
  assert.deepEqual(traffic.filter(([, path]) => path === enrollment), [['GET', enrollment], ['POST', enrollment]])
})
