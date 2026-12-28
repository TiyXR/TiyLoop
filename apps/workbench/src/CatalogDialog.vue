<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElDialog } from 'element-plus'
import { products, type Product, type Project } from './demo'
import { addProduct, addProject, effectiveTimeout, parallel, repositories, timeouts, type Panel } from './catalog'

const props = defineProps<{ panel: Panel; product: Product | null; project: Project | null }>()
const emit = defineEmits<{ close: []; select: [product: Product, project?: Project] }>()
const { panel, product, project } = props
const scope = panel === 'repository' ? product : project ?? product
const title = {
  product: '新建产品', project: '新建项目', repository: '代码仓库',
  settings: project ? '项目设置' : product ? '产品设置' : '全局设置',
}[panel]
const name = ref('')
const duplicate = computed(() => (panel === 'product' ? products : product?.projects)?.some(p => p.name === name.value))
const version = ref(product?.releases[0]?.version)
const current = product ? repositories.get(product) : undefined
const choices = [...new Set([current, 'demo/application', 'demo/client', 'demo/service'].filter(item => item !== undefined))]
const repo = ref(current || choices[0])
const effective = computed(() => effectiveTimeout(product, project))
const minutes = ref(effective.value.value)
const limit = ref(parallel.value)
const valid = (n: number) => Number.isSafeInteger(n) && n > 0
const disabled = computed(() => {
  if (panel === 'settings') {
    return !valid(minutes.value) || !valid(limit.value)
      || (minutes.value === effective.value.value && limit.value === parallel.value)
  }
  if (panel === 'repository') return !repo.value || repo.value === current
  return !name.value || duplicate.value || (panel === 'project' && !version.value)
})

function save() {
  if (disabled.value) return
  if (panel === 'product') emit('select', addProduct(name.value))
  if (panel === 'project' && product && version.value) {
    const site = addProject(product, name.value, version.value)
    if (!site) return
    emit('select', product, site)
  }
  if (panel === 'repository' && product && repo.value) repositories.set(product, repo.value)
  if (panel === 'settings') {
    if (!scope) parallel.value = limit.value
    timeouts.set(scope, minutes.value)
  }
  emit('close')
}
function inherit() {
  if (!scope) return
  timeouts.delete(scope)
  minutes.value = effective.value.value
}
</script>

<template>
  <ElDialog class="selection catalog-dialog" :model-value="true" align-center width="min(420px, 92%)"
    :title="title" :show-close="false" :close-on-click-modal="false" @update:model-value="emit('close')">
    <template #header="{ titleId }"><strong :id="titleId">{{ title }}</strong></template>
    <form id="catalog-form" class="settings" @submit.prevent="save">
      <p class="detail-path">{{ scope?.name ?? '平台' }} · 离线演示</p>
      <template v-if="panel === 'settings'">
        <label v-if="!scope" class="limit">并行任务上限<input v-model.number="limit" type="number" required min="1"></label>
        <label class="limit">任务超时（分钟）<input v-model.number="minutes" type="number" required min="1"></label>
        <p role="status">生效值 {{ effective.value }} 分钟 · 来源 {{ effective.source }}</p>
        <button v-if="scope && timeouts.has(scope)" class="text-link" type="button" @click="inherit">恢复继承</button>
      </template>
      <template v-else-if="panel === 'repository'">
        <label>示例仓库<select v-model="repo"><option v-for="item in choices" :key="item">{{ item }}</option></select></label>
        <p>{{ current ? '已关联 ' + current : '尚未关联' }} · 产品下的项目共用</p>
      </template>
      <template v-else>
        <label>{{ panel === 'product' ? '产品名称' : '项目名称' }}
          <input v-model.trim="name" type="text" required maxlength="24" autocomplete="off">
        </label>
        <p v-if="duplicate" role="alert">名称已使用，请换一个名称。</p>
        <p v-if="panel === 'product'">含示例基线 1.0.0.0 · 维护线 1.0.0</p>
        <label v-else>起始版本<select v-model="version">
          <option v-for="r in product?.releases" :key="r.version">{{ r.version }}</option>
        </select></label>
      </template>
    </form>
    <template #footer>
      <button class="soft-btn" @click="emit('close')">关闭</button>
      <button class="primary" form="catalog-form" :disabled="disabled">
        {{ panel === 'repository' ? '关联仓库' : panel === 'settings' ? '保存设置' : '创建' }}
      </button>
    </template>
  </ElDialog>
</template>

<style scoped>
.catalog-dialog form > p:not(:first-child) { margin: 12px 0 6px; color: var(--muted); font-size: 13px; }
.catalog-dialog input[type=text] {
  width: 100%; border-radius: 8px; padding: 9px; border: 1px solid var(--line);
  background: var(--surface); color: var(--ink); font: inherit;
}
.catalog-dialog form { overflow-wrap: anywhere; }
</style>
