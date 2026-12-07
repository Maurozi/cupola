<template>
  <div class="bg-garage-panel rounded-xl p-12 text-center space-y-3">
    <h3 class="font-medium-header text-xl font-bold text-white">No vehicles match your filters</h3>
    <p class="text-sm text-zinc-400 max-w-md mx-auto">
      No vehicles match your active filter criteria. Reset your filters to view all loaded vehicles.
    </p>
    <button
      type="button"
      class="mt-2 h-7 px-3 rounded-lg text-[11px] font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition inline-flex items-center"
      @click="$emit('reset')"
    >
      Reset all filters
    </button>
  </div>
</template>

<script setup>
defineEmits(['reset'])
</script>
