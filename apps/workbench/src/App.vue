<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue'
import { ElDialog, ElDrawer } from 'element-plus'
import { Check, ChevronRight, House, Inbox, Laptop, Menu, Monitor, Moon, PanelLeftOpen, Search, Sun, X } from '@lucide/vue'
import CatalogDialog from './CatalogDialog.vue'
import DemoSession from './DemoSession.vue'
import { repositories, type Panel } from './catalog'
import Sidebar from './Sidebar.vue'
import Composer from './Composer.vue'
import Tasks from './Tasks.vue'
import TaskDetail from './TaskDetail.vue'
import Resources from './Resources.vue'
import BusinessList from './BusinessList.vue'
import LinePicker from './LinePicker.vue'
import Versions from './Versions.vue'
import { canChooseRunner, draftKey, isDelivery, needsAction, needsRunner, products, ready, subject, usePreview, type Draft, type Line, type Page, type Product, type Project, type Task } from './demo'
import { inspect, selectedMachine } from './resources'
import { currentRelease } from './maintenance'
import { performSiteAction } from './site-preview'
import { lineActivity, supportsLineLock } from './line-lock'

const { tasks, drafts, submit, resume } = usePreview()
const product = shallowRef<Product | null>(products[0])
const project = shallowRef<Project | null>(products[0].projects[0])
const page = ref<Page>('tasks')
const panel = ref<Panel>()
const session = ref(false)
const pendingPanel = ref<Panel>()
function openPanel(target: Panel) {
  if (!mobileMenu.value) {
    panel.value = target
    return
  }
  pendingPanel.value = target
  mobileMenu.value = false
}
function afterMenu() {
  if (pendingPanel.value) panel.value = pendingPanel.value
  pendingPanel.value = undefined
}
const selectedLines = ref<Record<string, Line>>(Object.create(null))
const line = computed(() => product.value && (selectedLines.value[product.value.name] ?? product.value.lines[0]))
const missingRepository = computed(() => !!product.value && !repositories.has(product.value))
const busy = computed(() => product.value && line.value && lineActivity(product.value, line.value))
const scopeKey = computed(() => product.value ? draftKey(product.value, project.value, line.value ?? undefined) : '')
const releasePicks = ref<Record<string, number[]>>({})
const query = ref('')
const searchBox = ref<HTMLInputElement>()
const searchOpen = ref(false)
const content = ref<HTMLElement>()
const list = ref<InstanceType<typeof Tasks>>()
const detail = ref<Task | null>(null)
const chooseFor = ref<Task | null>(null)
const machine = ref('')
const returnToTask = shallowRef<() => void>()
const notice = ref<Task | null>(null)
const mobileMenu = ref(false)
const folded = ref(false)
const smallScreen = window.matchMedia('(max-width: 900px)')
const small = ref(smallScreen.matches)
const dark = ref(false)
const width = ref(304)
try {
  dark.value = localStorage.getItem('tiyloop.theme') === 'dark'
  width.value = clampWidth(Number(localStorage.getItem('tiyloop.sidebar')) || 304)
  const recent = localStorage.getItem('tiyloop.lastProject')
  const owner = products.find(p => p.projects.some(site => draftKey(p, site) === recent))
  if (owner) {
    product.value = owner
    project.value = owner.projects.find(site => draftKey(owner, site) === recent)!
  }
} catch { /* File previews can run with storage disabled. */ }

function clampWidth(value: number) {
  return Math.min(380, Math.max(238, value))
}
function resizeSide(e: PointerEvent) {
  if (e.buttons === 1 && (e.currentTarget as HTMLElement).hasPointerCapture(e.pointerId)) {
    width.value = clampWidth(e.clientX - 56)
  }
}
function screenChange() {
  if (!smallScreen.matches) afterMenu()
  small.value = smallScreen.matches
  mobileMenu.value = false
}
watch(dark, enabled => document.documentElement.classList.toggle('dark', enabled), { immediate: true })
watch([dark, width], () => {
  try {
    localStorage.setItem('tiyloop.theme', dark.value ? 'dark' : 'light')
    localStorage.setItem('tiyloop.sidebar', String(width.value))
  } catch { /* Appearance changes remain available in memory. */ }
})

const title = computed(() => ({
  tasks: project.value ? '现场问题' : '全部任务', features: '需求开发',
  projects: '交付项目', products: '全部产品', machines: '现场机器',
  releases: '版本管理', deployments: '部署与更新', inbox: '待我处理', resources: '我的资源',
})[page.value])
const inboxCount = computed(() => tasks.value.filter(needsAction).length)
const visible = computed(() => tasks.value.filter(t => {
  if (page.value === 'inbox' && !needsAction(t)) return false
  if ((page.value === 'features' || page.value === 'releases') && t.line !== line.value) return false
  if (product.value && t.product.name !== product.value.name) return false
  if (project.value && t.project?.name !== project.value.name) return false
  const keywords = [t.text, t.product.name, t.project?.name, t.line?.code].join(' ').toLowerCase()
  return keywords.includes(query.value.trim().toLowerCase())
}))

function visit(target: Page) {
  if (target !== 'resources') returnToTask.value = undefined
  else if (page.value === 'tasks' || page.value === 'features' || page.value === 'inbox') rememberTaskPage()
  if (target === 'products' || target === 'inbox' || target === 'resources') {
    project.value = null
    product.value = null
  } else if (target === 'features' || target === 'releases') {
    project.value = null
  }
  page.value = target
  query.value = ''
  searchOpen.value = false
  mobileMenu.value = false
  notice.value = null
  list.value?.reset()
  content.value?.scrollTo(0, 0)
}

function select(group: Product, site?: Project) {
  product.value = group
  project.value = site ?? null
  if (site) {
    try { localStorage.setItem('tiyloop.lastProject', draftKey(group, site)) } catch { /* Storage is optional. */ }
  }
  visit(site ? 'tasks' : 'features')
}

function selectLine(target: Line) {
  const group = product.value
  if (!group || !group.lines.includes(target)) return
  // Explicitly changing the composer target keeps unsent text with the form.
  if (page.value === 'features' && line.value !== target && !busy.value) {
    const key = draftKey(group, null, target)
    const draft = drafts.get(scopeKey.value)
    const other = drafts.get(key)
    if (draft && !other?.text && !other?.attachments.length && !other?.conditions.length && !other?.runnerId) {
      drafts.set(key, draft)
      drafts.delete(scopeKey.value)
    }
  }
  selectedLines.value[group.name] = target
  list.value?.reset()
  content.value?.scrollTo(0, 0)
}

function develop(target: Line) {
  selectLine(target)
  visit('features')
}

async function search() {
  product.value = null
  project.value = null
  visit('tasks')
  searchOpen.value = true
  await nextTick()
  searchBox.value?.focus()
}

function onKey(e: KeyboardEvent) {
  if (session.value || panel.value) return
  if (e.target instanceof Element && e.target.closest('[role="dialog"]')) return
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k' && !detail.value && !chooseFor.value) {
    e.preventDefault()
    search()
  }
}

onMounted(() => {
  smallScreen.addEventListener('change', screenChange)
  window.addEventListener('keydown', onKey)
})
onUnmounted(() => {
  smallScreen.removeEventListener('change', screenChange)
  window.removeEventListener('keydown', onKey)
})

function rememberTaskPage() {
  const from = {
    product: product.value, project: project.value, page: page.value, tab: list.value?.tab,
    query: query.value, search: searchOpen.value,
    top: content.value?.scrollTop ?? 0, notice: notice.value,
  }
  returnToTask.value = async () => {
    product.value = from.product
    project.value = from.project
    visit(from.page)
    searchOpen.value = from.search
    query.value = from.query
    notice.value = from.notice
    await nextTick()
    if (list.value && from.tab) list.value.tab = from.tab
    await nextTick()
    content.value?.scrollTo(0, from.top)
  }
}

function chooseRunner(task: Task, id: string) {
  if (!canChooseRunner(task)) return
  const machine = selectedMachine(id)
  const execution = machine && inspect(machine).assignment
  if (!execution || (id === task.execution.id && !needsRunner(task))) return
  task.execution = execution
  task.progress.push('下一步使用' + execution.name)
}

function create(draft: Draft, accepted: () => void) {
  if (!product.value || missingRepository.value) return
  submit(product.value, project.value, draft, () => {
    accepted()
    list.value?.reset()
    notice.value = null
  }, line.value ?? undefined)
}

function action(task: Task) {
  if (needsRunner(task)) return
  if (isDelivery(task)) {
    performSiteAction(task)
    if (page.value === 'inbox') notice.value = task
    return
  }
  detail.value = null
  if (ready(task) && task.line) {
    product.value = task.product
    visit('releases')
    selectLine(task.line)
    releasePicks.value[scopeKey.value] = [task.id]
  } else if (task.state === 'needsMachine') {
    machine.value = ''
    chooseFor.value = task
  } else if (task.state === 'failed' || task.missing) {
    resume(task)
    afterResume(task)
  }
}
function confirmMachine() {
  if (!chooseFor.value || !machine.value) return
  const task = chooseFor.value
  chooseFor.value = null
  resume(task, machine.value)
  afterResume(task)
}
function afterResume(task: Task) {
  list.value?.reset()
  content.value?.scrollTo(0, 0)
  if (page.value === 'inbox') notice.value = task
}
</script>

<template>
  <div class="workbench" :inert="session" :style="{ '--side': width + 'px' }">
    <nav class="rail" aria-label="全局导航">
      <button class="logo" aria-label="返回平台" @click="visit('products')">
        <svg viewBox="0 0 36 36" fill="none" aria-hidden="true">
          <path d="M12 11a7 7 0 1 0 0 14L24 11a7 7 0 1 1 0 14Z" transform="rotate(-18 18 18)"
            stroke="currentColor" stroke-width="4.8" stroke-linejoin="round" stroke-linecap="round"/>
        </svg>
      </button>
      <button class="rail-btn" aria-label="平台首页" title="平台首页" :aria-current="page === 'products' ? 'page' : undefined" @click="visit('products')"><House /></button>
      <button class="rail-btn" aria-label="待我处理" title="待我处理" :aria-current="page === 'inbox' ? 'page' : undefined" @click="visit('inbox')">
        <Inbox /><i v-if="inboxCount" class="unread"></i>
      </button>
      <button class="rail-btn" aria-label="搜索任务" title="搜索任务 (Ctrl K)" @click="search"><Search /></button>
      <button v-if="folded" class="rail-btn" aria-label="打开我的资源" title="我的资源" :aria-current="page === 'resources' ? 'page' : undefined"
        @click="visit('resources')"><Laptop /></button>
      <button class="rail-btn theme" :aria-label="dark ? '浅色模式' : '深色模式'" :title="dark ? '浅色模式' : '深色模式'" @click="dark = !dark">
        <Sun v-if="dark" /><Moon v-else />
      </button>
    </nav>
    <aside v-if="!small && !folded" class="sidebar">
      <Sidebar :page="page" :product="product" :project="project" :mobile="false"
        @panel="openPanel" @page="visit" @select="select" @close="folded = true" />
      <div class="resize" role="separator" aria-label="调整侧栏宽度" aria-orientation="vertical"
        tabindex="0" :aria-valuenow="width" :aria-valuemin="238" :aria-valuemax="380"
        @pointerdown="($event.currentTarget as HTMLElement).setPointerCapture($event.pointerId)"
        @pointermove="resizeSide" @keydown.left.prevent="width = clampWidth(width - 10)"
        @keydown.right.prevent="width = clampWidth(width + 10)" @dblclick="width = 304"></div>
    </aside>
    <div class="workspace">
      <header class="topbar">
        <button v-if="small" class="icon-btn" aria-label="打开导航" @click="mobileMenu = true"><Menu /></button>
        <button v-else-if="folded" class="icon-btn" aria-label="展开侧栏" @click="folded = false"><PanelLeftOpen /></button>
        <nav aria-label="当前位置" class="breadcrumbs">
          <button @click="visit('products')">平台</button>
          <template v-if="page === 'resources'"><ChevronRight /><span>我的资源</span></template>
          <template v-if="product">
            <ChevronRight /><button @click="select(product)">{{ product.name }}</button>
          </template>
          <template v-if="project && product">
            <ChevronRight /><button @click="select(product, project)">{{ project.name }}</button>
          </template>
        </nav>
        <button class="preview" title="首次设置与登录，刷新后恢复示例" @click="session = true">演示账号</button>
        <button v-if="small" class="icon-btn" aria-label="搜索任务" @click="search"><Search /></button>
      </header>
      <main ref="content">
        <div class="canvas">
          <div class="heading">
            <h1>{{ title }}</h1>
            <button v-if="page === 'products'" class="primary" @click="openPanel('product')">新建产品</button>
            <button v-if="page === 'projects'" class="primary" @click="openPanel('project')">新建项目</button>
            <nav v-if="product && (small || folded)" aria-label="产品快捷入口">
              <button v-if="page !== 'features'" @click="visit('features')">需求开发</button>
              <button v-if="page !== 'releases'" @click="visit('releases')">版本管理</button>
            </nav>
            <span class="sr-only" aria-live="polite">{{ title }}</span>
          </div>
          <LinePicker v-if="product && line && (page === 'features' || page === 'releases')"
            :key="product.name" :product="product" :line="line" @select="selectLine" @created="develop" />
          <p v-if="busy && (page === 'features' || page === 'releases')" class="line-busy" role="status">
            {{ busy }}<template v-if="supportsLineLock">，完成后自动解锁</template>
          </p>
          <template v-if="page === 'tasks' || page === 'inbox' || page === 'features'">
            <p v-if="missingRepository && (project || page === 'features')" class="notice">
              请先关联产品代码仓库。<button class="text-link" @click="openPanel('repository')">关联仓库</button>
            </p>
            <p v-else-if="project && !project.machines.length && !visible.length" class="notice">
              暂无现场机器，可先提交问题。<button class="text-link" @click="visit('machines')">去登记</button>
            </p>
            <Composer v-if="product && (project || page === 'features')" :key="scopeKey" :draft-id="scopeKey"
              :project="!!project" :drafts="drafts" :base="!project && line ? currentRelease(product, line)?.version : undefined"
              :locked="missingRepository || (!project && !!busy)" @manage="visit('resources')" @submit="create" />
            <div v-if="searchOpen" class="search-box">
              <Search />
              <input ref="searchBox" v-model="query" placeholder="搜索任务、产品或项目" aria-label="搜索全部任务"
                @keydown.esc="visit('tasks')">
              <button aria-label="关闭搜索" class="icon-btn" @click="visit('tasks')"><X /></button>
            </div>
            <p v-if="notice && !needsAction(notice)" class="notice" role="status">
              {{ notice.state === 'done' ? (notice.project ? '已解决' : '待发布') : notice.progress.at(-1) }}「{{ subject(notice) }}」
              <button class="text-link" @click="detail = notice">查看详情</button>
            </p>
            <Tasks ref="list" :tasks="visible" :inbox="page === 'inbox'" :platform="!product" :project="!!project"
              :features="page === 'features'" :query="query" @choose="chooseRunner" @manage="visit('resources')"
              @action="action" @detail="detail = $event" @clear="visit('tasks')" />
          </template>
          <Resources v-else-if="page === 'resources'" :tasks="tasks" :returning="!!returnToTask" @back="returnToTask?.()" />
          <Versions v-else-if="page === 'releases' && product && line" :key="scopeKey" :product="product"
            v-model="releasePicks[scopeKey]" :line="line" :tasks="visible" @develop="develop" />
          <BusinessList v-else :key="page + (project?.name ?? '')" :page="page" :product="product" :project="project" @select="select"/>
        </div>
      </main>
    </div>
    <ElDrawer v-if="small" v-model="mobileMenu" @closed="afterMenu" direction="ltr" size="min(320px, 92%)" title="导航"
      :with-header="false" class="mobile-nav">
      <Sidebar :page="page" :product="product" :project="project" mobile
        @panel="openPanel" @page="visit" @select="select" @close="mobileMenu = false" />
      <div class="mobile-actions">
        <button class="side-link" @click="visit('inbox')"><Inbox />待我处理</button>
        <button class="side-link" @click="dark = !dark"><Sun v-if="dark"/><Moon v-else />{{ dark ? '浅色模式' : '深色模式' }}</button>
      </div>
    </ElDrawer>
    <TaskDetail :task="detail" @close="detail = null" @action="action" />
    <ElDialog class="selection" :model-value="!!chooseFor" title="选择出现问题的现场机器" align-center
      width="min(410px, 92%)" destroy-on-close :show-close="false" @update:model-value="chooseFor = null">
      <template #header="{ titleId }">
        <strong :id="titleId">选择出现问题的现场机器</strong>
        <button class="icon-btn" aria-label="关闭选择" @click="chooseFor = null"><X /></button>
      </template>
      <p class="selection-title">{{ chooseFor && subject(chooseFor) }}</p>
      <label v-for="name in chooseFor?.project?.machines" :key="name" class="choice">
        <input v-model="machine" type="radio" name="machine" :value="name">
        <Monitor />{{ name }}<Check v-if="name === machine" />
      </label>
      <template #footer>
        <button class="soft-btn" @click="chooseFor = null">取消</button>
        <button class="primary" :disabled="!machine" @click="confirmMachine">继续处理</button>
      </template>
    </ElDialog>
  </div>
  <DemoSession v-if="session" @close="session = false" />
  <CatalogDialog v-if="panel" :panel="panel" :product="product" :project="project" @select="select" @close="panel = undefined" />
</template>
