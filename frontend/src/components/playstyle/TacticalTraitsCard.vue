<template>
  <div class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-5 space-y-4">
    <h4 class="text-sm font-semibold text-white">Tactical traits</h4>
    <div class="space-y-3">
      <div v-for="tr in traits" :key="tr.label" class="space-y-1">
        <div class="flex items-center justify-between text-xs">
          <span class="text-zinc-300">{{ tr.label }}</span>
          <span class="text-zinc-400 font-medium">{{ tr.value }}%</span>
        </div>
        <div class="h-2 rounded-full bg-zinc-800 overflow-hidden">
          <div
            class="h-full rounded-full bg-zinc-200 transition-all duration-300"
            :style="{ width: `${tr.value}%` }"
          ></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  traits: { type: Array, default: () => [] }
})
</script>
