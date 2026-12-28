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

test('Caddy 同源入口认证投影、Catalog 查询和监听回收', { timeout: 45_000 }, async () => {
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
  const calls = { native: [], catalog: [] }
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
  const adminReservation = createServer()
  const webReservation = createServer()
  let daemon, daemonResult, cmd, admin, endpoint
  try {
    const nativePort = await listen(native)
    const catalogPort = await listen(catalog)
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
    await cmd(['validate', '--config', config, '--adapter', 'caddyfile'])
    await Promise.all([close(adminReservation), close(webReservation)])
    daemon = spawn(caddy, ['run', '--config', config, '--adapter', 'caddyfile'], {
      env, cwd: temp, windowsHide: true, stdio: ['ignore', 'ignore', 'pipe'],
    })
    daemonResult = once(daemon, 'exit')
    daemonResult.catch(() => {})
    let daemonLog = ''
    daemon.stderr.setEncoding('utf8').on('data', chunk => { daemonLog += chunk })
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
    let page
    for (let attempt = 0; attempt < 40; attempt++) {
      try { page = await get('GET', '/'); break } catch (error) {
        if (!['ECONNREFUSED', 'ECONNRESET'].includes(error.code)) throw error
        await delay(50)
      }
    }
    assert.ok(page, daemonLog)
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
      ['GET', '/api/task/v1/tasks/fixture'], ['POST', '/api/task/v1/products/' + product + '/requirements'],
    ]
    for (const [method, path] of denied) {
      assert.equal((await get(method, path, { headers: origin })).status, 404, path)
    }
    assert.deepEqual(calls, { native: [], catalog: [] })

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
    await Promise.all([close(native), close(catalog)])
    await Promise.all([refused(nativePort), refused(catalogPort)])
    assertProjection(await get('POST', password, { headers: origin }), 503)
    const unavailable = await get('GET', products)
    assert.equal(unavailable.status, 503)
    assert.deepEqual(JSON.parse(unavailable.body), { code: 'catalog_unavailable' })
    assert.equal(unavailable.headers['cache-control'], 'no-store')
    await cmd(['stop', '--address', admin])
    assert.deepEqual(await daemonResult, [0, null])
    await Promise.all([refused(adminPort), refused(webPort)])
    console.log('Caddy 2.11.9，原生 POST 8 次，Catalog GET 4 次，默认拒绝 16 项，4 个监听均关闭')
  } finally {
    try {
      if (daemon && daemon.exitCode === null && daemon.signalCode === null) {
        try { await cmd(['stop', '--address', admin]) } catch { daemon.kill() }
        await daemonResult
      }
    } finally {
      await Promise.all([close(native), close(catalog), close(adminReservation), close(webReservation)])
      if (dirname(await realpath(temp)) === workspace) await rm(temp, { recursive: true })
    }
  }
})
