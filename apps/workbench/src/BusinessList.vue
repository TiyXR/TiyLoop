<script setup lang="ts">
import { Box, ChevronRight, Folder, Monitor, PackageCheck } from '@lucide/vue'
import { products, type Page, type Product, type Project } from './demo'

defineProps<{ page: Page; product: Product | null; project: Project | null }>()
defineEmits<{ select: [product: Product, project?: Project] }>()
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
          <Folder />{{ item.name }}<span>{{ item.installations[0] }}</span><ChevronRight />
        </button>
      </li>
    </template>
    <template v-else-if="page === 'machines' && project">
      <li v-for="name in project.machines" :key="name">
        <details>
          <summary><Monitor />{{ name }}<span class="available">在线</span><ChevronRight /></summary>
          <p>现场执行器 · 后台可用 · 桌面可用 · 当前版本 {{ project.installations[0] }}</p>
        </details>
      </li>
    </template>
    <template v-else-if="page === 'deployments' && project">
      <li v-for="(version, index) in project.installations" :key="version">
        <details>
          <summary><PackageCheck />{{ version }}
            <span>{{ index === 0 ? '当前使用' : '历史版本' }}</span>
            <ChevronRight />
          </summary>
          <p>{{ project.machines.join('、') }} · 已完成安装</p>
        </details>
      </li>
    </template>
  </ul>
</template>
