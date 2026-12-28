import { createApp } from 'vue'
import 'element-plus/theme-chalk/base.css'
import 'element-plus/theme-chalk/el-overlay.css'
import 'element-plus/theme-chalk/el-drawer.css'
import 'element-plus/theme-chalk/el-dialog.css'
import './style.css'
import App from './App.vue'
import RequirementWorkbench from './RequirementWorkbench.vue'
import { scopeFrom } from './requirement-api'

const root = document.querySelector<HTMLElement>('#app')!
try {
  const scope = scopeFrom(root)
  if (scope) {
    document.title = 'TiyLoop · ' + (scope.source === 'demo' ? '合成接口验证' : '需求开发')
    createApp(RequirementWorkbench, { scope }).mount(root)
  } else createApp(App).mount(root)
} catch {
  const notice = document.createElement('p')
  notice.setAttribute('role', 'alert')
  notice.textContent = '工作台入口尚未配置，请返回 TiyLoop 重新进入。'
  root.replaceChildren(notice)
}
