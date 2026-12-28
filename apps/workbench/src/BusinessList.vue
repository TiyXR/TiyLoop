<script setup lang="ts">
import { computed } from 'vue'
import { Box, ChevronRight, Folder, Monitor, PackageCheck } from '@lucide/vue'
import { products, type Page, type Product, type Project } from './demo'

const props = defineProps<{ page: Page; product: Product | null; project: Project | null }>()
defineEmits<{ select: [product: Product, project?: Project] }>()
const versions = computed(() => {
  const sites = props.project ? [props.project] : props.product?.projects ?? []
  return [...new Set(sites.flatMap(p => [p.version, p.previous]))].sort((a, b) => b.localeCompare(a, 'en', { numeric: true }))
    .map(version => ({
      version, projects: sites.filter(p => p.version === version).map(p => p.name),
    }))
})
</script>

<template>
  <ul class="business-list">
    <template v-if="page === 'products'">
      <li v-for="item in products" :key="item.name">
        <button @click="$emit('select', item)">
          <Box />{{ item.name }}<span>{{ item.projects.length }} 个项目</span><ChevronRight />
        </button>
      </li>
    </template>
    <template v-else-if="page === 'projects' && product">
      <li v-for="item in product.projects" :key="item.name">
        <button @click="$emit('select', product, item)">
          <Folder />{{ item.name }}<span>{{ item.version }}</span><ChevronRight />
        </button>
      </li>
    </template>
    <template v-else-if="page === 'machines' && project">
      <li v-for="name in project.machines" :key="name">
        <details>
          <summary><Monitor />{{ name }}<span class="available">在线</span><ChevronRight /></summary>
          <p>后台可用 · 桌面可用 · 当前版本 {{ project.version }}</p>
        </details>
      </li>
    </template>
    <template v-else>
      <li v-for="entry in versions" :key="entry.version">
        <details>
          <summary><PackageCheck />{{ entry.version }}
            <span v-if="project">{{ project.version === entry.version ? '当前使用' : '历史版本' }}</span>
            <span v-else>{{ entry.projects.length ? entry.projects.length + ' 个项目使用中' : '历史版本' }}</span>
            <ChevronRight />
          </summary>
          <p v-if="project">{{ project.machines.join('、') }} · 已完成安装</p>
          <p v-else>{{ entry.projects.join('、') || '暂无项目使用此版本' }}</p>
        </details>
      </li>
    </template>
  </ul>
</template>
