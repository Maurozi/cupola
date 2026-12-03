<template>
  <section class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-5 space-y-4">
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
      <div>
        <h3 class="font-large-header text-2xl font-semibold text-white">{{ primary.title }}</h3>
        <p class="text-xs text-garage-muted mt-1 max-w-2xl">{{ primary.summary }}</p>
      </div>
      <span class="px-3 py-1 rounded-lg bg-[#0b0b0c] text-xs font-medium text-zinc-300 self-start md:self-center">
        {{ primary.roleClass }}
      </span>
    </div>

    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3 pt-1">
      <div class="bg-[#0b0b0c] rounded-lg p-3">
        <div class="text-[11px] text-garage-muted">Avg damage</div>
        <div class="text-base font-semibold text-white mt-0.5">{{ metrics.avgDamage.toLocaleString() }}</div>
      </div>
      <div class="bg-[#0b0b0c] rounded-lg p-3">
        <div class="text-[11px] text-garage-muted">Average tier played</div>
        <div class="text-base font-semibold text-white mt-0.5">
          {{ metrics.avgTierPlayed > 0 ? metrics.avgTierPlayed.toFixed(2) : '—' }}
        </div>
      </div>
      <div class="bg-[#0b0b0c] rounded-lg p-3">
        <div class="text-[11px] text-garage-muted">Win rate</div>
        <div class="text-base font-semibold text-white mt-0.5">{{ metrics.winRate.toFixed(2) }}%</div>
      </div>
      <div class="bg-[#0b0b0c] rounded-lg p-3">
        <div class="text-[11px] text-garage-muted">Hit ratio</div>
        <div class="text-base font-semibold text-white mt-0.5">{{ metrics.hitRatio.toFixed(1) }}%</div>
      </div>
      <div class="bg-[#0b0b0c] rounded-lg p-3">
        <div class="text-[11px] text-garage-muted">Survival rate</div>
        <div class="text-base font-semibold text-white mt-0.5">{{ metrics.survivalRate.toFixed(1) }}%</div>
      </div>
      <div class="bg-[#0b0b0c] rounded-lg p-3">
        <div class="text-[11px] text-garage-muted">Spotted / battle</div>
        <div class="text-base font-semibold text-white mt-0.5">{{ metrics.spottedPerBattle.toFixed(2) }}</div>
      </div>
    </div>

    <div v-if="classBreakdown.length > 0" class="pt-2 space-y-2">
      <div class="text-xs font-medium text-zinc-300">Most played vehicle classes</div>
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
        <div
          v-for="cb in classBreakdown"
          :key="cb.key"
          class="bg-[#0b0b0c] rounded-lg px-3 py-2 flex items-center justify-between gap-2"
        >
          <div class="min-w-0">
            <div class="text-xs font-medium text-zinc-200 truncate">{{ cb.label }}</div>
            <div class="text-[11px] text-garage-muted">{{ cb.battles.toLocaleString() }} battles</div>
          </div>
          <span class="text-xs font-semibold text-zinc-300 shrink-0">{{ cb.pct }}%</span>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
defineProps({
  metrics: { type: Object, required: true },
  primary: { type: Object, required: true },
  classBreakdown: { type: Array, default: () => [] }
})
</script>
