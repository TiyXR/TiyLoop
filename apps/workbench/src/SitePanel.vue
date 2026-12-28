<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElDialog } from 'element-plus'
import { ChevronRight, Monitor, PackageCheck, X } from '@lucide/vue'
import type { Product, Project, Version } from './demo'
import { currentRelease, lineFor } from './maintenance'
import { previewUpdate, updateBlock } from './release-preview'
import { recover, register, siteOf, summary, type Scenario } from './site-machines'

const props = defineProps<{ product: Product; project: Project; machines: boolean }>()
const site = computed(() => siteOf(props.project))
const modal = ref<'register' | 'update'>()
const name = ref('')
const scenario = ref<Scenario>('正常')
const version = ref<Version>()
const available = computed(() => props.product.releases.filter(({ version }) => {
  const line = lineFor(props.product, version)
  return !line.publishing && (version.endsWith('.0') || currentRelease(props.product, line)?.version === version)
    && !updateBlock(props.project, version)
}))
const duplicate = computed(() => props.project.machines.includes(name.value.trim()))
const busy = computed(() => !!props.product.updating || site.value.devices.some(d => d.changing))
const title = computed(() => modal.value === 'register' ? '登记现场执行器' : '更新项目')
const records = computed(() => site.value.versions.map(version => ({
  version, devices: site.value.devices.filter(d => d.installed === version),
  changes: props.product.releases.find(r => r.version === version)?.changes,
})).sort((a, b) => Number(!!b.devices.length) - Number(!!a.devices.length)))

function open() {
  if (props.machines || !site.value.devices.length) {
    name.value = ''
    scenario.value = '正常'
    version.value = site.value.target
    modal.value = 'register'
  } else {
    version.value = available.value[0]?.version
    modal.value = 'update'
  }
}

function confirm() {
  if (!version.value || busy.value) return
  const started = modal.value === 'register'
    ? register(props.project, name.value, version.value, scenario.value)
    : previewUpdate(props.product, version.value, [props.project.name])
  if (started) modal.value = undefined
}
</script>

<template>
  <div class="site-head">
    <div role="status">
      <template v-if="machines">现场执行器 · {{ site.devices.length }} 台</template>
      <template v-else>
        目标 {{ site.target }}
        <small v-if="summary(project) !== site.target"> · {{ summary(project) }}</small>
      </template>
    </div>
    <button v-if="machines || !site.devices.length" class="primary" :disabled="busy" @click="open">登记现场执行器</button>
    <button v-else-if="available.length" class="primary" :disabled="busy" @click="open">更新项目</button>
  </div>
  <ul class="business-list site-list">
    <li v-for="d in site.devices" :key="d.name">
      <details>
        <summary>
          <Monitor />{{ d.name }}
          <span :class="{ trouble: d.fault }">{{ d.changing ? '核对中' :
            d.fault?.kind === 'offline' ? '离线，待回查' : d.fault ? '复测失败' : machines ? '在线' : d.installed }}</span>
          <ChevronRight />
        </summary>
        <p v-if="machines">现场执行器 · {{ d.fault?.kind === 'offline' ? '离线' : '后台可用 · 桌面可用' }}</p>
        <p>{{ d.fault?.kind === 'offline' ? '上次核实' : '当前版本' }} {{ d.installed }} · {{ d.deployment }} · {{ d.check }}</p>
        <p v-if="d.scenario !== '正常'">下次演示 · {{ d.scenario }}</p>
        <div v-if="!machines && d.fault && !d.changing" class="site-actions">
          <button class="soft-btn" :disabled="busy" @click="recover(project, d)">
            {{ d.fault.kind === 'offline' ? '恢复连接并重试' : '重试复测' }}
          </button>
          <button v-if="d.fault.kind === 'failed'" class="text-link" :disabled="busy"
            @click="recover(project, d, true)">回退到 {{ d.fault.before }}</button>
        </div>
        <template v-if="!machines">
          <p v-for="(event, index) in d.history" :key="index">{{ event }}</p>
        </template>
      </details>
    </li>
    <template v-if="!machines">
      <li v-for="entry in records" :key="entry.version">
        <details>
          <summary>
            <PackageCheck />{{ entry.version }}
            <span>{{ !entry.devices.length ? '历史版本' : entry.devices.some(d => !d.fault) ? '当前使用' : '待核实' }}</span>
            <ChevronRight />
          </summary>
          <p v-for="d in entry.devices" :key="d.name">{{ d.name }} · {{ d.fault ? d.deployment + ' · ' + d.check : '已完成安装' }}</p>
          <p v-for="(change, i) in entry.changes" :key="i">{{ change.title }}</p>
        </details>
      </li>
    </template>
  </ul>
  <ElDialog :model-value="!!modal" class="selection" width="min(420px, 92%)" :title="title"
    align-center destroy-on-close :show-close="false" @update:model-value="modal = undefined">
    <template #header="{ titleId }">
      <strong :id="titleId">{{ title }}</strong>
      <button class="icon-btn" aria-label="关闭选择" @click="modal = undefined"><X /></button>
    </template>
    <form id="site-form" class="site-form" @submit.prevent="confirm">
      <p>{{ project.name }} · 仅模拟{{ modal === 'register' ? '登记' : '更新未到目标版本的机器' }}</p>
      <template v-if="modal === 'register'">
        <label>机器名称<input v-model="name" required maxlength="36" placeholder="例如，现场机 1"></label>
        <small v-if="duplicate" role="alert">已登记此名称，请换一个名称</small>
        <label>实装版本<select v-model="version"><option v-for="r in product.releases" :key="r.version">{{ r.version }}</option></select></label>
        <details>
          <summary>演示设置</summary>
          <label>下次更新<select v-model="scenario"><option>正常</option><option>更新时断线</option><option>更新后复测失败</option></select></label>
        </details>
      </template>
      <label v-else>目标版本<select v-model="version"><option v-for="r in available" :key="r.version">{{ r.version }}</option></select></label>
    </form>
    <template #footer>
      <button class="soft-btn" @click="modal = undefined">取消</button>
      <button class="primary" form="site-form" type="submit"
        :disabled="busy || !version || (modal === 'register' && (!name.trim() || duplicate))">
        {{ modal === 'register' ? '登记' : '开始更新' }}
      </button>
    </template>
  </ElDialog>
</template>

<style scoped>
.site-head, .site-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; }
.site-head { justify-content: space-between; padding: 12px 0; }
.site-actions { margin: 0 0 16px 36px; }
.site-list { overflow-wrap: anywhere; }
.site-list span { flex: none; }
.site-list .trouble, .site-form small, .site-head small { color: var(--warning); }
.site-form, .site-form label { display: grid; gap: 12px; }
.site-form label { gap: 6px; margin-top: 6px; }
.site-form input, .site-form select {
  width: 100%; min-width: 0; font: inherit; color: var(--ink); background: var(--surface);
  padding: 8px 10px; border: 1px solid var(--line); border-radius: 8px;
}
.site-form p, .site-form summary { font-size: 13px; color: var(--muted); }
</style>
