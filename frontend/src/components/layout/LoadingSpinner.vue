<template>
  <div class="flex flex-col items-center justify-center gap-3" :class="paddingClass">
    <span class="loader" aria-hidden="true"></span>
    <span class="text-xs text-zinc-400">{{ text }}</span>
  </div>
</template>

<script setup>
defineProps({
  text: { type: String, default: 'Loading...' },
  paddingClass: { type: String, default: 'py-8' }
})
</script>
