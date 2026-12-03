<template>
  <section v-if="hasRows" class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-5 lg:p-6 space-y-4">
    <div class="flex flex-col sm:flex-row sm:items-end sm:justify-between gap-2">
      <div>
        <h3 class="text-sm font-semibold text-white">Vehicle specifications</h3>
        <p class="text-[11px] text-garage-muted mt-1 max-w-2xl">
          Stock configuration from the official Wargaming <code class="text-zinc-400">encyclopedia</code> API.
          Values match in-game stock/base for the default module layout. Sites like tanks.gg also show derived lines (reload with crew skills, pen at 500&nbsp;m, module HP, terrain resistance) that are <span class="text-zinc-300">not</span> exposed in this API.
        </p>
      </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-8 lg:gap-10">
      <SpecColumn title="Firepower" :rows="cols.firepower" />
      <SpecColumn title="Mobility" :rows="cols.mobility" />
      <SpecColumn title="Survivability" :rows="cols.survivability" />
    </div>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import SpecColumn from './SpecColumn.vue'
import { buildTankStatSpecColumns } from '@/utils/tankSpecs'

const props = defineProps({
  profile: { type: Object, required: true }
})

const cols = computed(() => buildTankStatSpecColumns(props.profile))
const hasRows = computed(
  () => cols.value.firepower.length + cols.value.mobility.length + cols.value.survivability.length > 0
)
</script>
