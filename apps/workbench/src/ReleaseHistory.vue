<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElDialog } from 'element-plus'
import { ChevronRight, Package, X } from '@lucide/vue'
import type { Line, Product, Version } from './demo'
import { currentRelease, lineFor } from './maintenance'
import { edition, previewUpdate, updateBlock } from './release-preview'
import { lineActivity } from './line-lock'

const props = defineProps<{ product: Product; highlight?: Version }>()
defineEmits<{ patch: [line: Line] }>()
const target = ref<Version>()
const sites = ref<string[]>([])
const updated = ref<Product['updating']>()
const history = computed(() => props.product.releases.map(release => {
  const line = lineFor(props.product, release.version)
  const head = currentRelease(props.product, line)?.version
  return {
    ...release, line, head, busy: lineActivity(props.product, line),
    using: props.product.projects.filter(site => site.installations[0] === release.version).map(site => site.name),
    canUpdate: (head === release.version || release.version.endsWith('.0')) &&
      props.product.projects.some(site => !updateBlock(site, release.version)),
  }
}))

watch(() => props.product.updating, (current, previous) => {
  if (!current && previous) updated.value = previous
})

function openProjects(version: Version) {
  sites.value = []
  target.value = version
}

function update() {
  if (target.value) previewUpdate(props.product, target.value, sites.value)
  target.value = undefined
}
</script>

<template>
  <div class="history-heading"><h2>已发布版本</h2></div>
  <p v-if="product.updating" class="update-status" role="status">
    正在将 {{ product.updating.sites.join('、') }} 更新到 {{ product.updating.version }}
  </p>
  <p v-else-if="updated" class="update-status" role="status">
    {{ updated.sites.join('、') }} 已更新到 {{ updated.version }}
  </p>
  <ul class="business-list versions">
    <li v-for="entry in history" :key="entry.version" class="version-row">
      <details>
        <summary>
          <Package /><bdi>{{ entry.version }}</bdi>
          <small v-if="entry.version === entry.head" :class="{ busy: entry.busy }">{{ entry.busy || '本线最新' }}</small>
          <span>{{ entry.using.length ? entry.using.length + ' 个项目使用中' : '暂无项目使用' }}</span>
          <ChevronRight />
        </summary>
        <div class="version-notes">
          <strong>本次更新 · {{ edition(entry.version) }}</strong>
          <ul><li v-for="(change, index) in entry.changes" :key="index">{{ change.title }}</li></ul>
          <template v-if="entry.using.length">
            <strong>使用中的项目</strong>
            <div>{{ entry.using.join('、') }}</div>
          </template>
          <div v-if="entry.version !== entry.head" class="patch-note">请从本线最新版本 {{ entry.head }} 打补丁。</div>
        </div>
      </details>
      <div v-if="entry.version === entry.head || entry.canUpdate" class="version-actions">
        <button v-if="entry.version === entry.head" class="soft-btn" :aria-label="'给 ' + entry.version + ' 打补丁'"
          :disabled="!!entry.busy" @click="$emit('patch', entry.line)">打补丁</button>
        <button v-if="entry.canUpdate" :class="highlight === entry.version ? 'primary' : 'text-link'"
          :disabled="!!entry.line.publishing || !!product.updating" :aria-label="'更新项目到 ' + entry.version"
          @click="openProjects(entry.version)">更新项目</button>
      </div>
    </li>
  </ul>
  <ElDialog :model-value="!!target" class="selection" width="min(420px, 92%)" title="更新项目"
    align-center destroy-on-close :show-close="false" @update:model-value="target = undefined">
    <template #header="{ titleId }">
      <strong :id="titleId">更新到 {{ target }}</strong>
      <button class="icon-btn" aria-label="关闭选择" @click="target = undefined"><X /></button>
    </template>
    <template v-if="target">
      <p class="selection-title">{{ product.name }} · {{ target.endsWith('.0') ? '仅更新勾选的项目' : '补丁仅用于同一维护线' }}</p>
      <label v-for="site in product.projects" :key="site.name" class="site-option">
        <input v-model="sites" :value="site.name" type="checkbox" :aria-label="site.name"
          :disabled="!!updateBlock(site, target)">
        {{ site.name }}
        <span>{{ site.installations[0] }}<small>{{ updateBlock(site, target) }}</small></span>
      </label>
    </template>
    <template #footer>
      <button class="soft-btn" @click="target = undefined">取消</button>
      <button class="primary" :disabled="!sites.length || !!product.updating" @click="update">
        {{ sites.length ? '更新 ' + sites.length + ' 个项目' : '开始更新' }}
      </button>
    </template>
  </ElDialog>
</template>
