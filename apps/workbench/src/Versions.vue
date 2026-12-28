<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElDialog } from 'element-plus'
import { ArrowRight, ChevronRight, CircleCheck, CircleDashed, Package, Rocket, X } from '@lucide/vue'
import { ready, subject, type Product, type Task } from './demo'
import { edition, nextVersion, previewRelease, previewUpdate } from './release-preview'

const props = defineProps<{ product: Product; tasks: Task[] }>()
defineEmits<{ develop: [] }>()
const picked = defineModel<number[]>({ default: () => [] })
const latest = computed(() => props.product.releases[0])
const candidate = computed(() => nextVersion(props.product))
const available = computed(() => props.tasks.filter(ready))
const justPublished = ref(false)
const selectSites = ref(false)
const sites = ref<string[]>([])
const updated = ref<string[]>([])
const canUpdate = computed(() => props.product.projects.some(p => p.installations[0] !== latest.value.version))
const busy = computed(() => !!props.product.publishing || !!props.product.updating)
const history = computed(() => props.product.releases.map(release => ({
  ...release,
  using: props.product.projects.filter(site => site.installations[0] === release.version).map(site => site.name),
})))

watch(latest, () => {
  justPublished.value = true
  updated.value = []
})
watch(() => props.product.updating, (current, previous) => {
  if (!current && previous) updated.value = previous
})

function publish() {
  if (previewRelease(props.product, props.tasks, picked.value)) picked.value = []
}

function openProjects() {
  sites.value = []
  selectSites.value = true
}

function update() {
  previewUpdate(props.product, sites.value)
  selectSites.value = false
}
</script>

<template>
  <section class="release-panel" aria-label="发布版本">
    <template v-if="product.publishing">
      <div class="release-summary" role="status"><CircleDashed />正在发布 {{ product.publishing.version }}</div>
    </template>
    <template v-else-if="justPublished">
      <div class="release-summary" role="status"><CircleCheck />{{ latest.version }} 已发布</div>
      <button v-if="available.length" class="text-link" @click="justPublished = false">
        还有 {{ available.length }} 项待发布<ArrowRight />
      </button>
    </template>
    <template v-else-if="available.length">
      <div class="release-summary"><Package />新版本 {{ candidate }}<small>{{ edition(candidate) }}</small></div>
      <fieldset class="changes">
        <legend class="sr-only">选择本次发布的功能</legend>
        <div v-for="task in available" :key="task.id" class="release-item">
          <label>
            <input v-model="picked" type="checkbox" :value="task.id">
            <span>{{ subject(task) }}</span>
          </label>
          <details v-if="task.text !== subject(task)" class="original">
            <summary>查看原文</summary>
            <p>{{ task.text }}</p>
          </details>
        </div>
      </fieldset>
      <div class="release-footer">
        <span>{{ picked.length ? '已选 ' + picked.length + ' 项，发布不会自动更新项目' : '请勾选要发布的功能' }}</span>
        <button class="primary" :disabled="busy || !picked.length" @click="publish">
          <Rocket />发布 {{ candidate }}
        </button>
      </div>
    </template>
    <template v-else>
      <div class="release-summary"><CircleCheck />暂无待发布的功能</div>
      <button class="text-link" @click="$emit('develop')">查看需求<ArrowRight /></button>
    </template>
  </section>

  <div class="history-heading">
    <h2>已发布版本</h2>
    <button v-if="canUpdate" :class="justPublished ? 'primary' : 'text-link'"
      :disabled="busy" @click="openProjects">更新项目<ArrowRight /></button>
  </div>
  <p v-if="product.updating" class="update-status" role="status">正在更新 {{ product.updating.join('、') }}</p>
  <p v-else-if="updated.length" class="update-status" role="status">
    {{ updated.join('、') }} 已更新到 {{ latest.version }}
  </p>
  <ul class="business-list versions">
    <li v-for="(entry, i) in history" :key="entry.version">
      <details>
        <summary>
          <Package /><bdi>{{ entry.version }}</bdi><small v-if="i === 0">最新</small>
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
        </div>
      </details>
    </li>
  </ul>

  <ElDialog v-model="selectSites" class="selection" width="min(420px, 92%)" title="更新项目"
    align-center destroy-on-close :show-close="false">
    <template #header="{ titleId }">
      <strong :id="titleId">更新到 {{ latest.version }}</strong>
      <button class="icon-btn" aria-label="关闭选择" @click="selectSites = false"><X /></button>
    </template>
    <p class="selection-title">{{ product.name }} · 仅更新勾选的项目</p>
    <label v-for="site in product.projects" :key="site.name" class="site-option">
      <input v-model="sites" :value="site.name" type="checkbox" :aria-label="site.name"
        :disabled="site.installations[0] === latest.version">
      {{ site.name }}
      <span>{{ site.installations[0] === latest.version ? '已是最新' : site.installations[0] }}</span>
    </label>
    <template #footer>
      <button class="soft-btn" @click="selectSites = false">取消</button>
      <button class="primary" :disabled="busy || !sites.length" @click="update">
        {{ sites.length ? '更新 ' + sites.length + ' 个项目' : '开始更新' }}
      </button>
    </template>
  </ElDialog>
</template>
