<template>
  <section class="grid grid-cols-2 md:grid-cols-4 bg-garage-panel/90 backdrop-blur-md rounded-xl overflow-hidden">
    <div class="p-4 sm:p-5">
      <h3 class="font-medium-header text-xs font-medium text-garage-muted">Vehicles loaded</h3>
      <div class="mt-1.5 flex items-baseline justify-between">
        <span class="font-large-header text-2xl sm:text-3xl font-semibold text-white">
          {{ statsSummary.totalLoaded.toLocaleString() }}
        </span>
        <span class="text-[11px] text-zinc-500">{{ statsSummary.scopeLabel }}</span>
      </div>
    </div>

    <div class="p-4 sm:p-5">
      <h3 class="font-medium-header text-xs font-medium text-garage-muted">Ranked vehicles</h3>
      <div class="mt-1.5 flex items-baseline justify-between">
        <span class="font-large-header text-2xl sm:text-3xl font-semibold text-white">
          {{ statsSummary.ratedCount.toLocaleString() }}
        </span>
        <span class="text-[11px] text-zinc-500">{{ statsSummary.ratedPercent }}%</span>
      </div>
    </div>

    <div class="p-4 sm:p-5">
      <h3 class="font-medium-header text-xs font-medium text-garage-muted">Average tier</h3>
      <div class="mt-1.5 flex items-baseline justify-between">
        <span class="font-large-header text-2xl sm:text-3xl font-semibold text-zinc-200">
          {{ statsSummary.avgRatingLabel }}
        </span>
        <span class="text-[11px] text-zinc-500">F → S scale</span>
      </div>
    </div>

    <div class="p-4 sm:p-5">
      <h3 class="font-medium-header text-xs font-medium text-garage-muted">S-tier meta picks</h3>
      <div class="mt-1.5 flex items-baseline justify-between">
        <span class="font-large-header text-2xl sm:text-3xl font-semibold text-purple-400">
          {{ statsSummary.sTierCount.toLocaleString() }}
        </span>
        <span class="text-[11px] text-zinc-400 truncate max-w-[130px]">{{ statsSummary.topPickName }}</span>
      </div>
    </div>
  </section>
</template>

<script setup>
import { useGarage } from '@/composables/useGarage'

const { statsSummary } = useGarage()
</script>
