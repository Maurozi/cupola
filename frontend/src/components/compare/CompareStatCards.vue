<template>
  <section class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
    <div
      v-for="m in metrics"
      :key="m.label"
      class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-4 space-y-3"
    >
      <div class="text-xs font-medium text-garage-muted">{{ m.label }}</div>
      <div class="flex items-center justify-between gap-3">
        <div class="min-w-0">
          <div class="text-[11px] text-red-400 truncate">{{ a.nickname }}</div>
          <div class="text-xl font-semibold" :class="m.valA > m.valB ? 'text-white' : 'text-zinc-400'">
            {{ m.fmt(m.valA) }}
          </div>
        </div>
        <div class="text-right min-w-0">
          <div class="text-[11px] text-blue-400 truncate">{{ b.nickname }}</div>
          <div class="text-xl font-semibold" :class="m.valB > m.valA ? 'text-white' : 'text-zinc-400'">
            {{ m.fmt(m.valB) }}
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  a: { type: Object, required: true },
  b: { type: Object, required: true },
  timeframe: { type: String, default: 'all' }
})

const metrics = computed(() => {
  const is30 = props.timeframe === '30d'
  return [
    {
      label: is30 ? '30-Day Rating (WTR)' : 'Personal Rating (WTR)',
      valA: props.a.globalRating,
      valB: props.b.globalRating,
      fmt: (v) => Number(v || 0).toLocaleString()
    },
    {
      label: is30 ? '30-Day Win Rate' : 'Win Rate',
      valA: props.a.winRate,
      valB: props.b.winRate,
      fmt: (v) => `${Number(v || 0).toFixed(2)}%`
    },
    {
      label: is30 ? '30-Day Avg Damage' : 'Average Damage',
      valA: props.a.avgDamage,
      valB: props.b.avgDamage,
      fmt: (v) => Number(v || 0).toLocaleString()
    },
    {
      label: is30 ? 'Battles (Last 30d)' : 'Total Battles',
      valA: props.a.battles,
      valB: props.b.battles,
      fmt: (v) => Number(v || 0).toLocaleString()
    },
    {
      label: is30 ? '30-Day Avg XP' : 'Average XP',
      valA: props.a.avgXp,
      valB: props.b.avgXp,
      fmt: (v) => Number(v || 0).toLocaleString()
    },
    {
      label: is30 ? '30-Day Survival' : 'Survival Rate',
      valA: props.a.survivalRate,
      valB: props.b.survivalRate,
      fmt: (v) => `${Number(v || 0).toFixed(2)}%`
    }
  ]
})
</script>
