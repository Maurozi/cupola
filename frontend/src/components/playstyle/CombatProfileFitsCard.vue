<template>
  <div class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-5 flex flex-col justify-between gap-4">
    <div class="space-y-3">
      <h4 class="text-sm font-semibold text-white">Combat profile and Tier XI fits</h4>

      <div class="space-y-1.5">
        <div class="text-xs font-medium text-zinc-300">Strengths</div>
        <ul class="text-xs text-garage-muted space-y-1 list-disc list-inside">
          <li v-for="s in primary.strengths" :key="s">{{ s }}</li>
        </ul>
      </div>

      <div class="space-y-1.5">
        <div class="text-xs font-medium text-zinc-300">Focus areas</div>
        <ul class="text-xs text-garage-muted space-y-1 list-disc list-inside">
          <li v-for="f in primary.focusAreas" :key="f">{{ f }}</li>
        </ul>
      </div>
    </div>

    <div class="pt-2 space-y-2">
      <div class="text-xs font-medium text-zinc-300">Recommended vehicle class and Tier XI fits</div>
      <div class="flex flex-wrap gap-1.5">
        <span class="px-2.5 py-1 rounded-md text-xs font-medium bg-[#0b0b0c] text-zinc-200">
          {{ primary.roleClass }}
        </span>
        <span
          v-for="tankName in primary.tier11Fits || []"
          :key="tankName"
          class="px-2.5 py-1 rounded-md text-xs bg-[#0b0b0c] text-zinc-300"
        >
          {{ tankName }}
        </span>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  primary: { type: Object, required: true }
})
</script>
