<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, Laptop } from '@lucide/vue'
import { boundMachines, selectedMachine } from './resources'

import type { MachineOption } from './requirement-api'

const props = defineProps<{ selected?: string; options?: MachineOption[]; disabled?: boolean }>()
const emit = defineEmits<{ choose: [id: string]; manage: [] }>()
const choices = computed(() => props.options ?? boundMachines.value.map(({ machine, reason }) => ({
  id: machine.id, name: machine.name, reason,
})))
const current = computed({
  get: () => props.options ? props.selected ?? '' : selectedMachine(props.selected)?.id ?? '',
  set: id => emit('choose', id),
})
</script>

<template>
  <label v-if="choices.length" class="machine-select" title="本地执行机">
    <Laptop />
    <select v-model="current" aria-label="本地执行机" :disabled="disabled">
      <option v-if="!current" disabled value="">选择执行机</option>
      <option v-for="{ id, name, reason } in choices" :key="id" :value="id" :disabled="!!reason">
        {{ name }}{{ reason ? ' · ' + reason : '' }}
      </option>
    </select>
    <ChevronDown />
  </label>
  <button v-else-if="!options" type="button" class="soft-btn bind-link" @click="emit('manage')">绑定执行机</button>
</template>
