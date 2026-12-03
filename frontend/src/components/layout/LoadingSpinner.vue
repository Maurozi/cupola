<template>
  <div class="flex flex-col items-center justify-center gap-3" :class="paddingClass">
    <div class="w-7 h-7 rounded-full border-2 border-zinc-700 border-t-white animate-spin"></div>
    <span class="text-xs text-zinc-400">{{ text }}</span>
  </div>
</template>

<script setup>
defineProps({
  text: { type: String, default: 'Loading...' },
  paddingClass: { type: String, default: 'py-8' }
})
</script>
