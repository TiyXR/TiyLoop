<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Panel } from './catalog'
import { BookOpen, Settings, Building2, Check, ChevronRight, CircleDot, ClipboardList, Folder, Folders, History,
  Laptop, LayoutGrid, ListChecks, Monitor, Package, PanelLeftClose, ShoppingBag, Warehouse } from '@lucide/vue'
import { products, type Page, type Product, type Project } from './demo'

const props = defineProps<{
  page: Page
  product: Product | null
  project: Project | null
  mobile: boolean
}>()
const emit = defineEmits<{
  panel: [target: Panel]
  close: []
  page: [key: Page]
  select: [product: Product, project?: Project]
}>()
const projectMenu = [
  { key: 'tasks', icon: CircleDot, text: '现场问题' },
  { key: 'machines', icon: Monitor, text: '现场机器' },
  { key: 'deployments', icon: History, text: '部署与更新' },
] as const
const productMenu = [
  { key: 'features', icon: ListChecks, text: '需求开发' },
  { key: 'releases', icon: Package, text: '版本管理' },
  { key: 'projects', icon: Folders, text: '交付项目' },
] as const
const platformMenu = [
  { key: 'products', icon: LayoutGrid, text: '全部产品' },
  { key: 'tasks', icon: ClipboardList, text: '全部任务' },
  { key: 'resources', icon: Laptop, text: '我的资源' },
] as const
const menu = computed(() => props.product
  ? props.project ? productMenu.slice(0, 2) : [...productMenu, platformMenu[1]]
  : platformMenu)
const marks = { violet: Warehouse, teal: ShoppingBag, coral: Building2 }
const expanded = ref(new Set<string>())
watch(() => props.product, p => { if (p) expanded.value.add(p.name) }, { immediate: true })
function toggle(name: string) {
  if (expanded.value.has(name)) expanded.value.delete(name)
  else expanded.value.add(name)
}
</script>

<template>
  <div class="side-content">
    <div class="side-top">
      <button class="brand" @click="emit('page', 'products')">TiyLoop</button>
      <button class="icon-btn" :aria-label="mobile ? '关闭导航' : '收起侧栏'" @click="emit('close')">
        <PanelLeftClose />
      </button>
    </div>
    <nav v-if="project" aria-label="项目业务" class="side-section">
      <h2>项目 · {{ project.name }}</h2>
      <button v-for="link in projectMenu" :key="link.key" :aria-current="page === link.key ? 'page' : undefined"
        class="side-link" @click="emit('page', link.key)">
        <component :is="link.icon" />{{ link.text }}
      </button>
      <button class="side-link" @click="emit('panel', 'settings')"><Settings />项目设置</button>
    </nav>
    <nav :aria-label="product ? '产品业务' : '平台业务'" class="side-section">
      <h2>{{ product ? '产品 · ' + product.name : '平台' }}</h2>
      <button v-for="link in menu" :key="link.key" :aria-current="!project && page === link.key ? 'page' : undefined"
        class="side-link" @click="emit('page', link.key)">
        <component :is="link.icon" />{{ link.text }}
      </button>
      <template v-if="!project">
        <button v-if="product" class="side-link" @click="emit('panel', 'repository')"><BookOpen />代码仓库</button>
        <button class="side-link" @click="emit('panel', 'settings')"><Settings />{{ product ? '产品设置' : '全局设置' }}</button>
      </template>
    </nav>
    <nav aria-label="产品与项目" class="side-section catalog">
      <h2>产品与项目</h2>
      <div v-for="group in products" :key="group.name" class="product-group">
        <div class="product-row" :class="{ current: product?.name === group.name && !project }">
          <button class="product-btn" @click="emit('select', group)">
            <span class="product-icon" :class="group.color"><component :is="marks[group.color]" /></span>
            {{ group.name }}
          </button>
          <button class="icon-btn" :aria-expanded="expanded.has(group.name)"
            :aria-label="(expanded.has(group.name) ? '收起' : '展开') + group.name" @click="toggle(group.name)">
            <ChevronRight />
          </button>
        </div>
        <div v-if="expanded.has(group.name)" class="project-links">
          <button v-for="site in group.projects" :key="site.name" class="project-link"
            :aria-current="project === site ? 'location' : undefined" @click="emit('select', group, site)">
            <Folder /><span>{{ site.name }}</span><Check v-if="project === site" class="current-check" />
          </button>
        </div>
      </div>
    </nav>
    <nav v-if="product" aria-label="个人" class="personal-nav">
      <button class="side-link" @click="emit('page', 'resources')"><Laptop />我的资源</button>
    </nav>
  </div>
</template>
