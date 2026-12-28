import assert from 'node:assert/strict'
import { execFile, spawn } from 'node:child_process'
import { once } from 'node:events'
import { mkdir, mkdtemp, readFile, realpath, rm, writeFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import { request } from 'node:https'
import { createConnection } from 'node:net'
import { dirname, join } from 'node:path'
import { test } from 'node:test'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { promisify } from 'node:util'

const run = promisify(execFile)
const local = '127.0.0.1'
const product = 'sample-b_2'
const products = '/api/catalog/v1/products'
const context = products + '/' + product + '/development-context'
const password = '/api/auth/password'
const logout = '/api/auth/logout'
const enrollment = products + '/' + product + '/enrollment'
const requirements = '/api/task/v1/products/' + product + '/requirements'
const originalTask = '/api/task/v1/tasks/fixture-task_1'
const expectedActor = 'X-TiyLoop-Expected-Actor'
const builtPage = `<!doctype html><title>TiyLoop</title><div id="app" data-workbench-mode="live" data-product-id="${product}" data-maintenance-line="2.6.1"></div>`
const syntheticLogin = JSON.stringify({ login: 'fixture-user', password: 'fixture-only' })
const session = 'agentflow_user=fixture-session'

async function listen(server) {
  server.listen(0, local)
  await once(server, 'listening')
  return server.address().port
}

async function close(server) {
  if (server.listening) await new Promise((resolve, reject) => {
    server.close(error => error ? reject(error) : resolve())
  })
}

async function refused(port) {
  const socket = createConnection({ port, host: local })
  try {
    await once(socket, 'connect', { signal: AbortSignal.timeout(1000) })
    assert.fail(`temporary listener still open on ${port}`)
  } catch (error) {
    assert.equal(error.code, 'ECONNREFUSED')
  } finally {
    socket.destroy()
  }
}

test('Caddy 同源入口认证、Task、Catalog 登记和监听回收', { timeout: 45_000 }, async () => {
  const caddy = process.env.TIYLOOP_ENTRY_CADDY
  assert.ok(caddy, 'TIYLOOP_ENTRY_CADDY is required')
  assert.ok(process.env.TIYLOOP_ENTRY_TEST_DIR, 'TIYLOOP_ENTRY_TEST_DIR is required')
  const workspace = await realpath(process.env.TIYLOOP_ENTRY_TEST_DIR)
  const temp = await mkdtemp(join(workspace, 'entry-test-'))
  assert.equal(dirname(await realpath(temp)), workspace)
  const config = fileURLToPath(new URL('Caddyfile', import.meta.url))
  const storage = join(temp, 'caddy')
  const root = join(temp, 'site')
  await mkdir(root)
  await writeFile(join(root, 'index.html'), builtPage, 'utf8')
  const calls = { native: [], catalog: [], task: [], enrollment: [] }
  const upstream = (side, handle) => createServer(async (req, res) => {
    const chunks = []
    for await (const chunk of req) chunks.push(chunk)
    const call = {
      method: req.method, path: req.url, headers: req.headers, body: Buffer.concat(chunks).toString(),
    }
    calls[side].push(call)
    handle(call, res)
  })

  let nativeStatus = 200
  const native = upstream('native', ({ path, headers }, res) => {
    const status = nativeStatus === 200 && headers.origin !== 'https://' + headers.host ? 403 : nativeStatus
    const cookie = path === logout
      ? 'agentflow_user=; Path=/; HttpOnly; SameSite=Lax; Secure; Max-Age=0'
      : session + '; Path=/; HttpOnly; SameSite=Lax; Secure'
    res.writeHead(status, {
      'Content-Type': 'application/json', 'Set-Cookie': cookie,
      Location: 'http://native.invalid/private', 'X-Native-Identity': 'fixture-private',
    })
    res.end('{"fixturePrivate":"native body"}')
  })
  const catalog = upstream('catalog', ({ path, headers }, res) => {
    const signedIn = headers.cookie === session
    const data = path === products
      ? { products: [{ id: product, name: '验收产品' }] }
      : { source: 'live', productId: product, canDevelop: false, machines: [], defaultMachineId: null }
    res.writeHead(signedIn ? 200 : 401, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' })
    res.end(JSON.stringify(signedIn ? data : { code: 'authentication_required' }))
  })
  const json = (res, status, data) => {
    res.writeHead(status, { 'Content-Type': 'application/json' })
    res.end(JSON.stringify(data))
  }
  const saved = { id: 'fixture-task_1', url: originalTask, productId: product, status: 'blocked' }
  const task = upstream('task', ({ method, headers }, res) => {
    if (headers.cookie !== session) return json(res, 401, { code: 'authentication_required' })
    if (headers[expectedActor.toLowerCase()] !== '11') return json(res, 409, { code: 'actor_changed' })
    json(res, method === 'POST' ? 201 : 200, saved)
  })
  const enrollmentHost = upstream('enrollment', ({ method, headers }, res) => {
    if (headers.cookie !== session) return json(res, 401, { code: 'authentication_required' })
    json(res, 200, method === 'GET' ? {
      product: { id: product, name: '验收产品' },
      developmentProject: { id: 'project', name: '验收项目' },
      repository: { id: 'repo', name: '验收仓库' },
      machine: { id: 'runner', name: '验收机器' },
    } : { productId: product, defaultMachineId: 'runner' })
  })
  const adminReservation = createServer()
  const webReservation = createServer()
  let daemon, daemonResult, cmd, admin, endpoint
  try {
    const nativePort = await listen(native)
    const catalogPort = await listen(catalog)
    const taskPort = await listen(task)
    const enrollmentPort = await listen(enrollmentHost)
    const adminPort = await listen(adminReservation)
    const webPort = await listen(webReservation)
    admin = local + ':' + adminPort
    endpoint = 'https://localhost:' + webPort
    const env = {
      ...process.env,
      TIYLOOP_ENTRY_ADMIN: admin, TIYLOOP_ENTRY_SITE: endpoint,
      TIYLOOP_ENTRY_NATIVE: 'http://' + local + ':' + nativePort,
      TIYLOOP_ENTRY_CATALOG: 'http://' + local + ':' + catalogPort,
      TIYLOOP_ENTRY_ROOT: root, TIYLOOP_ENTRY_STORAGE: storage,
      TIYLOOP_ENTRY_PRODUCT_ID: product,
      APPDATA: temp, LOCALAPPDATA: temp, XDG_DATA_HOME: temp, XDG_CONFIG_HOME: temp,
      TEMP: temp, TMP: temp,
    }
    cmd = (args) => run(caddy, args, { env, cwd: temp, windowsHide: true, timeout: 8000 })
    assert.equal((await cmd(['version'])).stdout.trim().split(' ')[0], 'v2.11.9')
    delete env.TIYLOOP_ENTRY_TASK
    delete env.TIYLOOP_ENTRY_ENROLLMENT
    await Promise.all([close(adminReservation), close(webReservation)])
    let daemonLog
    async function start() {
      await cmd(['validate', '--config', config, '--adapter', 'caddyfile'])
      daemon = spawn(caddy, ['run', '--config', config, '--adapter', 'caddyfile'], {
        env, cwd: temp, windowsHide: true, stdio: ['ignore', 'ignore', 'pipe'],
      })
      daemonResult = once(daemon, 'exit')
      daemonResult.catch(() => {})
      daemonLog = ''
      daemon.stderr.setEncoding('utf8').on('data', chunk => { daemonLog += chunk })
    }
    async function stop() {
      await cmd(['stop', '--address', admin])
      assert.deepEqual(await daemonResult, [0, null])
      await Promise.all([refused(adminPort), refused(webPort)])
    }
    await start()
    // The CA is provisioned before startup, but the leaf is issued asynchronously.
    const leaf = join(storage, 'certificates', 'local', 'localhost', 'localhost.crt')
    for (let attempt = 0; ; attempt++) {
      try { await readFile(leaf); break } catch (error) {
        if (error.code !== 'ENOENT' || attempt >= 40 || daemon.exitCode !== null) {
          throw new Error('Caddy did not provision the temporary leaf: ' + daemonLog, { cause: error })
        }
        await delay(50)
      }
    }
    const ca = await readFile(join(storage, 'pki', 'authorities', 'local', 'root.crt'))
    function get(method, path, { headers, body } = {}) {
      return new Promise((resolve, reject) => {
        const req = request({
          hostname: local, port: webPort, servername: 'localhost', method, path, ca,
          headers: { Host: 'localhost:' + webPort, ...headers }, agent: false,
          signal: AbortSignal.timeout(3500),
        }, res => {
          const chunks = []
          res.on('data', chunk => chunks.push(chunk))
          res.on('end', () => resolve({ status: res.statusCode, headers: res.headers, body: Buffer.concat(chunks).toString() }))
          res.on('error', reject)
        })
        req.on('error', reject)
        req.end(body)
      })
    }
    async function readyPage() {
      for (let attempt = 0; attempt < 40; attempt++) {
        try { return await get('GET', '/') } catch (error) {
          if (!['ECONNREFUSED', 'ECONNRESET'].includes(error.code)) throw error
          await delay(50)
        }
      }
      assert.fail(daemonLog)
    }
    assert.equal((await readyPage()).status, 200)
    const businessRoutes = [
      ['GET', originalTask], ['POST', requirements], ['GET', enrollment], ['POST', enrollment],
    ]
    for (const [method, path] of businessRoutes) {
      assert.equal((await get(method, path, { headers: { Origin: endpoint } })).status, 404, path)
    }
    assert.deepEqual(calls, { native: [], catalog: [], task: [], enrollment: [] })
    await stop()
    env.TIYLOOP_ENTRY_TASK = 'http://' + local + ':' + taskPort
    env.TIYLOOP_ENTRY_ENROLLMENT = 'http://' + local + ':' + enrollmentPort
    await start()
    const page = await readyPage()
    assert.equal(page.status, 200)
    assert.equal(page.body, builtPage)

    const origin = { Origin: endpoint }
    const otherOrigin = { Origin: 'https://elsewhere.invalid' }
    const spoofed = {
      Authorization: 'Bearer fixture-spoof', Staffname: 'fixture-spoof',
      'X-Staff-Name': 'fixture-spoof', 'X-AgentFlow-Gateway-Secret': 'fixture-spoof', 'X-User-Id': '9',
    }
    const assertProjection = (response, status) => {
      assert.equal(response.status, status)
      assert.equal(response.body, '')
      assert.equal(response.headers['cache-control'], 'no-store')
      assert.equal(response.headers.location, undefined)
      assert.equal(response.headers['x-native-identity'], undefined)
      assert.equal(response.headers['www-authenticate'], undefined)
      assert.equal(response.headers['access-control-allow-origin'], undefined)
      if (status !== 200) assert.equal(response.headers['set-cookie'], undefined)
    }
    assert.equal(page.headers['cache-control'], 'no-store')
    assertProjection(await get('POST', password), 403)
    assertProjection(await get('POST', password, { headers: otherOrigin }), 403)
    assertProjection(await get('POST', logout, { headers: otherOrigin }), 403)
    assertProjection(await get('GET', products, { headers: otherOrigin }), 403)
    const denied = [
      ['GET', '/api/auth/current'], ['GET', '/runners/health'], ['GET', '/internal/catalog/v1/products/sample/read-scope'],
      ['GET', '/index.html'], ['GET', password], ['GET', logout], ['OPTIONS', password],
      ['POST', password + '/'], ['POST', password + '?extra=1'], ['POST', '/API/auth/password'],
      ['POST', '/api//auth/password'], ['POST', '/api/auth/%70assword'],
      ['GET', products + '/other/development-context'], ['POST', products],
      ['POST', originalTask], ['GET', originalTask + '?extra=1'], ['GET', originalTask + '/extra'],
      ['GET', '/api/task/v1/tasks/%66ixture'], ['GET', '/api/task/v1/tasks/' + 'x'.repeat(129)],
      ['POST', '/api/task/v1/products/other/requirements'], ['GET', requirements],
      ['HEAD', enrollment], ['GET', products + '/other/enrollment'], ['POST', products + '/other/enrollment'],
      ['POST', enrollment + '?extra=1'],
    ]
    for (const [method, path] of denied) {
      assert.equal((await get(method, path, { headers: origin })).status, 404, path)
    }
    assert.deepEqual(calls, { native: [], catalog: [], task: [], enrollment: [] })

    const anonymous = await get('GET', products)
    assert.equal(anonymous.status, 401)
    assert.deepEqual(JSON.parse(anonymous.body), { code: 'authentication_required' })
    const login = await get('POST', password, {
      headers: { ...origin, ...spoofed, 'Content-Type': 'application/json' }, body: syntheticLogin,
    })
    assertProjection(login, 200)
    assert.deepEqual(login.headers['set-cookie'], [session + '; Path=/; HttpOnly; SameSite=Lax; Secure'])
    assert.equal(calls.native[0].body, syntheticLogin)
    assert.equal(calls.native[0].headers.host, 'localhost:' + webPort)
    assert.equal(calls.native[0].headers.origin, endpoint)
    assert.equal(calls.native[0].headers['x-forwarded-proto'], 'https')
    for (const key of Object.keys(spoofed)) assert.equal(calls.native[0].headers[key.toLowerCase()], undefined)
    const signedIn = { Cookie: login.headers['set-cookie'][0].split(';')[0] }
    const list = await get('GET', products, { headers: signedIn })
    assert.equal(list.status, 200)
    assert.equal(list.headers['cache-control'], 'no-store')
    assert.deepEqual(JSON.parse(list.body), { products: [{ id: product, name: '验收产品' }] })
    const development = await get('GET', context, { headers: { ...signedIn, ...spoofed } })
    assert.equal(development.status, 200)
    assert.equal(JSON.parse(development.body).productId, product)
    for (const key of Object.keys(spoofed)) assert.equal(calls.catalog[2].headers[key.toLowerCase()], undefined)
    const businessJson = (response, status, data) => {
      assert.equal(response.status, status)
      assert.equal(response.headers['cache-control'], 'no-store')
      const content = JSON.parse(response.body)
      if (data) assert.deepEqual(content, data)
      return content
    }
    const businessHeaders = { ...signedIn, ...spoofed, [expectedActor]: '11' }
    const write = { ...businessHeaders, ...origin, 'Sec-Fetch-Site': 'same-origin', 'Content-Type': 'application/json' }
    const submission = {
      headers: { ...write, 'Idempotency-Key': 'fixture-original-key' },
      body: JSON.stringify({ description: '检查配置', acceptanceCriteria: ['保持原单'], maintenanceLine: '2.6.1' }),
    }
    const confirmation = { headers: write, body: JSON.stringify({
      confirmed: true, projectId: 'project', repositoryId: 'repo', runnerId: 'runner',
    }) }

    businessJson(await get('POST', requirements, { headers: businessHeaders }),
      403, { code: 'cross_origin_forbidden' })
    businessJson(await get('POST', enrollment, { headers: { ...businessHeaders, ...otherOrigin } }),
      403, { code: 'origin_forbidden' })
    businessJson(await get('GET', enrollment, { headers: otherOrigin }), 403, { code: 'origin_forbidden' })
    assert.deepEqual(calls.task, [])
    assert.deepEqual(calls.enrollment, [])
    businessJson(await get('GET', originalTask, { headers: { [expectedActor]: '11' } }),
      401, { code: 'authentication_required' })
    businessJson(await get('GET', originalTask, { headers: { ...businessHeaders, [expectedActor]: '22' } }),
      409, { code: 'actor_changed' })
    businessJson(await get('POST', requirements, {
      ...submission, headers: { ...submission.headers, [expectedActor]: '22' },
    }), 409, { code: 'actor_changed' })
    assert.equal(businessJson(await get('GET', enrollment, { headers: businessHeaders }), 200).product.id, product)
    businessJson(await get('POST', enrollment, confirmation), 200, { productId: product, defaultMachineId: 'runner' })
    businessJson(await get('POST', requirements, submission), 201, saved)
    businessJson(await get('GET', originalTask, { headers: businessHeaders }), 200, saved)

    assert.deepEqual(calls.task.map(call => [call.method, call.path, call.headers[expectedActor.toLowerCase()]]), [
      ['GET', originalTask, '11'], ['GET', originalTask, '22'],
      ['POST', requirements, '22'], ['POST', requirements, '11'], ['GET', originalTask, '11'],
    ])
    assert.deepEqual(calls.enrollment.map(call => [call.method, call.path]), [['GET', enrollment], ['POST', enrollment]])
    for (const call of [...calls.task.slice(1), ...calls.enrollment]) {
      assert.equal(call.headers.cookie, session)
      assert.equal(call.headers.host, 'localhost:' + webPort)
      for (const key of Object.keys(spoofed)) assert.equal(call.headers[key.toLowerCase()], undefined)
    }
    for (const call of [calls.task[2], calls.task[3], calls.enrollment[1]]) {
      assert.equal(call.headers.origin, endpoint)
      assert.equal(call.headers['sec-fetch-site'], 'same-origin')
      assert.equal(call.headers['content-type'], 'application/json')
    }
    for (const call of calls.task.slice(2, 4)) {
      assert.equal(call.headers['idempotency-key'], 'fixture-original-key')
      assert.equal(call.body, submission.body)
    }
    for (const call of calls.enrollment) assert.equal(call.headers[expectedActor.toLowerCase()], undefined)
    assert.equal(calls.enrollment[1].body, confirmation.body)

    const cleared = await get('POST', logout, { headers: { ...origin, ...signedIn } })
    assertProjection(cleared, 200)
    assert.deepEqual(cleared.headers['set-cookie'], ['agentflow_user=; Path=/; HttpOnly; SameSite=Lax; Secure; Max-Age=0'])
    assert.equal(calls.native[1].headers.cookie, session)
    assert.equal((await get('GET', products)).status, 401)

    for (nativeStatus of [400, 401, 403, 429, 302, 500]) {
      assertProjection(await get('POST', password, { headers: origin }), nativeStatus < 400 || nativeStatus >= 500 ? 503 : nativeStatus)
    }
    assert.deepEqual(calls.native.map(({ method, path }) => [method, path]), [
      ['POST', password], ['POST', logout], ...Array.from({ length: 6 }, () => ['POST', password]),
    ])
    assert.deepEqual(calls.catalog.map(({ method, path }) => [method, path]),
      [['GET', products], ['GET', products], ['GET', context], ['GET', products]])
    await Promise.all([close(native), close(catalog), close(task), close(enrollmentHost)])
    await Promise.all([nativePort, catalogPort, taskPort, enrollmentPort].map(refused))
    assertProjection(await get('POST', password, { headers: origin }), 503)
    const unavailable = await get('GET', products)
    assert.equal(unavailable.status, 503)
    assert.deepEqual(JSON.parse(unavailable.body), { code: 'catalog_unavailable' })
    assert.equal(unavailable.headers['cache-control'], 'no-store')
    businessJson(await get('GET', originalTask, { headers: businessHeaders }), 503, { code: 'task_unavailable' })
    businessJson(await get('GET', enrollment, { headers: businessHeaders }), 503, { code: 'catalog_unavailable' })
    await stop()
    console.log(`Caddy 2.11.9，未装配拒绝 ${businessRoutes.length} 项，默认拒绝 ${denied.length} 项，Task 请求 5 次，登记请求 2 次，初版登录及只读可用，全部监听已关闭`)
  } finally {
    try {
      if (daemon && daemon.exitCode === null && daemon.signalCode === null) {
        try { await cmd(['stop', '--address', admin]) } catch { daemon.kill() }
        await daemonResult
      }
    } finally {
      await Promise.all([close(native), close(catalog), close(task), close(enrollmentHost), close(adminReservation), close(webReservation)])
      if (dirname(await realpath(temp)) === workspace) await rm(temp, { recursive: true })
    }
  }
})
