import { createApp, reactive } from 'vue'
import 'element-plus/theme-chalk/base.css'
import 'element-plus/theme-chalk/el-overlay.css'
import 'element-plus/theme-chalk/el-drawer.css'
import 'element-plus/theme-chalk/el-dialog.css'
import './style.css'
import App from './App.vue'
import EnrollmentPanel from './EnrollmentPanel.vue'
import { readPendingEnrollment, type EnrollmentTicket } from './enrollment-api'
import LiveLogin from './LiveLogin.vue'
import { signIn, signOut } from './session-api'
import RequirementWorkbench from './RequirementWorkbench.vue'
import { ApiError, getProductSelection, scopeFrom, type DevelopmentContext } from './requirement-api'

const root = document.querySelector<HTMLElement>('#app')!

function showNotice(message: string, loading = false, action?: { label: string; run: () => void }) {
  const notice = document.createElement('p')
  notice.setAttribute('role', loading ? 'status' : 'alert')
  notice.textContent = message
  root.replaceChildren(notice)
  if (action) {
    const button = document.createElement('button')
    button.type = 'button'
    button.className = 'text-link'
    button.textContent = action.label
    button.addEventListener('click', action.run)
    root.append(button)
  }
}

function mountLive(target: { productId: string; maintenanceLine: string }) {
  let pending: AbortController | undefined
  let app: ReturnType<typeof createApp> | undefined
  const exitKey = 'tiyloop.exit-pending'
  let exitPending = false
  const enrollmentPending = reactive(new Map<string, EnrollmentTicket>())

  function rememberExit(value: boolean) {
    exitPending = value
    try {
      if (value) sessionStorage.setItem(exitKey, '1')
      else sessionStorage.removeItem(exitKey)
    } catch { /* This document still keeps the intent on history restore. */ }
  }

  function needsExitConfirmation() {
    try {
      return exitPending || sessionStorage.getItem(exitKey) === '1'
    } catch {
      return exitPending
    }
  }

  function unmount() {
    app?.unmount()
    app = undefined
  }

  function clear() {
    pending?.abort()
    pending = undefined
    unmount()
    root.replaceChildren()
  }

  async function run(operation: (request: AbortController) => Promise<void>) {
    if (pending) return
    const request = new AbortController()
    pending = request
    try {
      await operation(request)
    } finally {
      if (pending === request) pending = undefined
    }
  }

  function showLogin(message: string) {
    unmount()
    const state = reactive({ busy: false, message })
    app = createApp(LiveLogin, {
      state,
      onSignIn(login: string, password: string) {
        void run(async request => {
          state.busy = true
          state.message = ''
          try {
            const status = await signIn(login, password, request.signal)
            if (pending !== request) return
            if (status === 200 || status === 204) await openProduct(request)
            else if (status === 401) state.message = '登录名或密码不正确，请重试。'
            else if (status === 429) state.message = '尝试次数过多，请稍后重试。'
            else if (status === 400 || status === 403) state.message = '登录请求未通过，请核对账号或联系管理员。'
            else state.message = '登录暂不可用，请稍后重试。'
          } catch {
            if (pending === request) state.message = '登录暂不可用，请稍后重试。'
          } finally {
            state.busy = false
          }
        })
      },
    })
    app.mount(root)
  }

  function actorChanged() {
    clear()
    open(true)
  }

  function scopeDenied(status: number, message: string) {
    clear()
    if (status === 401) showLogin(message)
    else showNotice(message, false, { label: '退出登录', run: exit })
  }

  function showWorkbench(actorId: string, name: string, deferTaskRead: boolean, initialContext?: DevelopmentContext) {
    unmount()
    app = createApp(RequirementWorkbench, {
      scope: { ...target, source: 'live', name, actorId },
      deferTaskRead, initialContext, enrollmentPending,
      onSignOut: exit,
      onActorChanged: actorChanged,
      onScopeDenied: scopeDenied,
    })
    app.mount(root)
  }

  async function openProduct(request: AbortController, deferTaskRead = false) {
    try {
      const product = await getProductSelection(target.productId, request.signal)
      if (pending !== request) return
      if (!enrollmentPending.has(product.actorId)) {
        const restored = readPendingEnrollment(target.productId, product.actorId)
        if (restored) enrollmentPending.set(product.actorId, restored)
      }
      if (product.name && enrollmentPending.get(product.actorId)?.mode !== 'first') {
        showWorkbench(product.actorId, product.name, deferTaskRead)
      } else {
        unmount()
        app = createApp(EnrollmentPanel, {
          mode: 'first', productId: target.productId, actorId: product.actorId, pending: enrollmentPending,
          onSignOut: exit,
          onActorChanged: actorChanged,
          onExpired: (message: string) => scopeDenied(401, message),
          onSaved: (name: string, context: DevelopmentContext) => showWorkbench(product.actorId, name, deferTaskRead, context),
        })
        app.mount(root)
      }
    } catch (error) {
      if (pending !== request) return
      if (error instanceof ApiError && error.status === 401) {
        showLogin(error.message)
      } else {
        unmount()
        if (error instanceof ApiError && error.code === 'product_not_found') {
          showNotice(error.message, false, { label: '退出登录', run: exit })
        } else {
          showNotice(error instanceof ApiError && error.code === 'actor_unverified'
            ? error.message : '暂无法核对当前产品，请刷新后重试。')
        }
      }
    }
  }

  function open(deferTaskRead = false) {
    if (app) return
    void run(async request => {
      if (needsExitConfirmation()) {
        showNotice('正在核对退出状态', true)
        await confirmExit(request)
      } else {
        showNotice(deferTaskRead ? '当前账号已变化，正在核对会话' : '正在核对当前产品', true)
        await openProduct(request, deferTaskRead)
      }
    })
  }

  function exit() {
    void run(async request => {
      rememberExit(true)
      unmount()
      showNotice('正在退出登录', true)
      try {
        await signOut(request.signal)
      } catch { /* Confirm separately even if the response was lost. */ }
      if (pending === request) await confirmExit(request)
    })
  }

  async function confirmExit(request: AbortController) {
    try {
      await getProductSelection(target.productId, request.signal)
    } catch (error) {
      if (pending !== request) return
      if (error instanceof ApiError && error.status === 401) {
        rememberExit(false)
        showLogin('已退出登录。')
        return
      }
    }
    if (pending === request) showNotice('暂无法确认退出，请重试。', false, { label: '重试退出', run: exit })
  }

  window.addEventListener('pagehide', clear)
  window.addEventListener('pageshow', event => {
    if (event.persisted) open()
  })
  open()
}

try {
  const scope = scopeFrom(root)
  if (!scope) createApp(App).mount(root)
  else if (scope.source === 'live') {
    document.title = 'TiyLoop · 需求开发'
    mountLive(scope)
  } else {
    document.title = 'TiyLoop · 合成接口验证'
    createApp(RequirementWorkbench, { scope }).mount(root)
  }
} catch {
  showNotice('工作台入口尚未配置，请返回 TiyLoop 重新进入。')
}
