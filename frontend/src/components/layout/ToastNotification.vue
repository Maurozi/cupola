<template>
  <div
    v-if="visible"
    class="fixed bottom-5 right-5 z-50 bg-[#18181c] text-white text-xs font-medium px-4 py-2.5 rounded-xl shadow-xl"
  >
    {{ message }}
  </div>
</template>

<script setup>
import { useToast } from '@/composables/useToast'

const { message, visible } = useToast()
</script>
