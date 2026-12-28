<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowRight, CircleCheck, CircleDashed, Package, Rocket } from '@lucide/vue'
import ReleaseHistory from './ReleaseHistory.vue'
import { ready, subject, type Line, type Product, type Task } from './demo'
import { baseline } from './release-combination'
import { currentRelease } from './maintenance'
import { lineActivity } from './line-lock'
import { edition, nextVersion, previewRelease } from './release-preview'

const props = defineProps<{ product: Product; line: Line; tasks: Task[] }>()
defineEmits<{ develop: [line: Line] }>()
const picked = defineModel<number[]>({ default: () => [] })
const latest = computed(() => currentRelease(props.product, props.line))
const candidate = computed(() => nextVersion(props.product, props.line))
const available = computed(() => props.tasks.filter(ready))
const justPublished = ref(false)
const failure = ref('')

watch(picked, () => { failure.value = '' })
watch(latest, () => {
  failure.value = ''
  justPublished.value = true
})

function publish() {
  previewRelease(props.product, props.line, props.tasks, picked.value,
    () => { picked.value = [] }, reason => { failure.value = reason })
}
</script>

<template>
  <section class="release-panel" aria-label="发布版本">
    <template v-if="line.publishing">
      <div class="release-summary" role="status"><CircleDashed />正在发布 {{ line.publishing.version }}</div>
    </template>
    <template v-else-if="justPublished && latest">
      <div class="release-summary" role="status"><CircleCheck />{{ latest.version }} 已发布</div>
      <button v-if="available.length" class="text-link" @click="justPublished = false">
        还有 {{ available.length }} 项待发布<ArrowRight />
      </button>
    </template>
    <template v-else-if="available.length">
      <div class="release-summary">
        <Package />新版本 {{ candidate }}
        <small>{{ edition(candidate) }}</small>
        <small>基线 {{ baseline(product, line) }}</small>
      </div>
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
      <p v-if="failure" class="release-error" role="alert">{{ failure }}</p>
      <div class="release-footer">
        <span>已选 {{ picked.length }} 项 · 未选 {{ available.length - picked.length }} 项 · 不自动更新项目</span>
        <button class="primary" :disabled="!picked.length || !!lineActivity(product, line)" @click="publish">
          <Rocket />发布 {{ candidate }}
        </button>
      </div>
    </template>
    <template v-else>
      <div class="release-summary"><CircleCheck />暂无待发布的功能</div>
      <button class="text-link" @click="$emit('develop', line)">去提需求<ArrowRight /></button>
    </template>
  </section>

  <ReleaseHistory :product="product" :highlight="justPublished ? latest?.version : undefined"
    @patch="$emit('develop', $event)" />
</template>
