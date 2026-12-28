<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, Laptop } from '@lucide/vue'
import { boundMachines, selectedMachine } from './resources'

const props = defineProps<{ selected?: string }>()
const emit = defineEmits<{ choose: [id: string]; manage: [] }>()
const current = computed({
  get: () => selectedMachine(props.selected)?.id ?? '',
  set: id => emit('choose', id),
})
</script>

<template>
  <label v-if="boundMachines.length" class="machine-select" title="本地执行机">
    <Laptop />
    <select v-model="current" aria-label="本地执行机">
      <option v-if="!current" disabled value="">选择执行机</option>
      <option v-for="{ machine, reason } in boundMachines" :key="machine.id" :value="machine.id" :disabled="!!reason">
        {{ machine.name }}{{ reason ? ' · ' + reason : '' }}
      </option>
    </select>
    <ChevronDown />
  </label>
  <button v-else type="button" class="soft-btn bind-link" @click="emit('manage')">绑定执行机</button>
</template>
