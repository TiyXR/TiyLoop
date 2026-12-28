import { createApp } from 'vue'
import 'element-plus/theme-chalk/base.css'
import 'element-plus/theme-chalk/el-overlay.css'
import 'element-plus/theme-chalk/el-drawer.css'
import 'element-plus/theme-chalk/el-dialog.css'
import './style.css'
import App from './App.vue'
import RequirementWorkbench from './RequirementWorkbench.vue'
import { ApiError, getProductName, scopeFrom } from './requirement-api'

const root = document.querySelector<HTMLElement>('#app')!

function showNotice(message: string, loading = false) {
  const notice = document.createElement('p')
  notice.setAttribute('role', loading ? 'status' : 'alert')
  notice.textContent = message
  root.replaceChildren(notice)
}

function mountLive(target: { productId: string; maintenanceLine: string }) {
  let opening: AbortController | undefined
  let app: ReturnType<typeof createApp> | undefined

  function clear() {
    opening?.abort()
    opening = undefined
    app?.unmount()
    app = undefined
    root.replaceChildren()
  }

  async function open() {
    if (opening || app) return
    const pending = new AbortController()
    opening = pending
    showNotice('正在核对当前产品', true)
    try {
      const name = await getProductName(target.productId, pending.signal)
      if (opening !== pending) return
      app = createApp(RequirementWorkbench, {
        scope: { ...target, source: 'live', name },
        onScopeDenied(message: string) {
          clear()
          showNotice(message)
        },
      })
      app.mount(root)
    } catch (error) {
      if (opening !== pending) return
      showNotice(error instanceof ApiError && [401, 404].includes(error.status)
        ? error.message : '暂无法核对当前产品，请刷新后重试。')
    } finally {
      if (opening === pending) opening = undefined
    }
  }

  window.addEventListener('pagehide', clear)
  window.addEventListener('pageshow', event => {
    if (event.persisted) void open()
  })
  void open()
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
