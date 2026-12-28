<script setup lang="ts">
import { Box, ChevronRight, Folder } from '@lucide/vue'
import SitePanel from './SitePanel.vue'
import { summary } from './site-machines'
import { products, type Page, type Product, type Project } from './demo'

defineProps<{ page: Page; product: Product | null; project: Project | null }>()
defineEmits<{ select: [product: Product, project?: Project] }>()
</script>

<template>
  <SitePanel v-if="project && product && (page === 'machines' || page === 'deployments')"
    :product="product" :project="project" :machines="page === 'machines'" />
  <ul v-else class="business-list">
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
          <Folder />{{ item.name }}<span>{{ summary(item) }}</span><ChevronRight />
        </button>
      </li>
    </template>
  </ul>
</template>
