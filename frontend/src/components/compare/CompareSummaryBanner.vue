<template>
  <section class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-5">
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
      <div class="flex items-center gap-4">
        <div
          class="w-12 h-12 rounded-xl bg-red-500/15 text-red-400 flex flex-col items-center justify-center shrink-0"
        >
          <span class="text-base font-bold leading-none">{{ scoreA.score }}</span>
          <span class="text-[10px] font-semibold mt-0.5">{{ scoreA.grade }} Tier</span>
        </div>
        <div>
          <div class="text-xs font-semibold text-red-400">{{ a.nickname }}</div>
          <div class="text-sm font-semibold text-white">Composite Score: {{ scoreA.score }} / 100</div>
        </div>
      </div>

      <div class="text-center">
        <span class="text-xs font-medium px-3 py-1 rounded-full bg-[#0b0b0c] text-zinc-300">
          {{ edgeText }}
        </span>
      </div>

      <div class="flex items-center justify-end gap-4">
        <div class="text-right">
          <div class="text-xs font-semibold text-blue-400">{{ b.nickname }}</div>
          <div class="text-sm font-semibold text-white">Composite Score: {{ scoreB.score }} / 100</div>
        </div>
        <div
          class="w-12 h-12 rounded-xl bg-blue-500/15 text-blue-400 flex flex-col items-center justify-center shrink-0"
        >
          <span class="text-base font-bold leading-none">{{ scoreB.score }}</span>
          <span class="text-[10px] font-semibold mt-0.5">{{ scoreB.grade }} Tier</span>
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
  scoreA: { type: Object, required: true },
  scoreB: { type: Object, required: true }
})

const edgeText = computed(() => {
  if (props.scoreA.score === props.scoreB.score) return 'Even composite match'
  if (props.scoreA.score > props.scoreB.score) {
    return `${props.a.nickname} leads by +${props.scoreA.score - props.scoreB.score} pts`
  }
  return `${props.b.nickname} leads by +${props.scoreB.score - props.scoreA.score} pts`
})
</script>
