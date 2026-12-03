<template>
  <img
    v-if="iconUrl && !imgFailed"
    :src="iconUrl"
    alt=""
    :class="sizeClass"
    class="object-contain shrink-0"
    @error="imgFailed = true"
  />
  <svg
    v-else-if="type === 'heavyTank'"
    :class="sizeClass"
    class="text-zinc-200 shrink-0"
    viewBox="0 0 20 20"
    fill="currentColor"
    aria-hidden="true"
  >
    <path d="M4 4h12v2.4H4V4zm0 4.8h12v2.4H4V8.8zm0 4.8h12V16H4v-2.4z" />
  </svg>
  <svg
    v-else-if="type === 'mediumTank'"
    :class="sizeClass"
    class="text-zinc-200 shrink-0"
    viewBox="0 0 20 20"
    fill="currentColor"
    aria-hidden="true"
  >
    <path d="M5 5h10v2.8H5V5zm0 7.2h10V15H5v-2.8z" />
  </svg>
  <svg
    v-else-if="type === 'lightTank'"
    :class="sizeClass"
    class="text-zinc-200 shrink-0"
    viewBox="0 0 20 20"
    fill="currentColor"
    aria-hidden="true"
  >
    <path d="M10 3.5l3.5 6.5L10 16.5 6.5 10 10 3.5z" />
  </svg>
  <svg
    v-else-if="type === 'AT_SPG'"
    :class="sizeClass"
    class="text-zinc-200 shrink-0"
    viewBox="0 0 20 20"
    fill="currentColor"
    aria-hidden="true"
  >
    <path d="M10 4l7 12H3L10 4z" />
  </svg>
  <svg
    v-else-if="type === 'SPG'"
    :class="sizeClass"
    class="text-zinc-200 shrink-0"
    viewBox="0 0 20 20"
    fill="currentColor"
    aria-hidden="true"
  >
    <circle cx="10" cy="10" r="5.5" />
  </svg>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useMetaIcons } from '@/composables/useMetaIcons'

const props = defineProps({
  type: { type: String, required: true },
  sizeClass: { type: String, default: 'w-3.5 h-3.5' }
})

const { classIcons } = useMetaIcons()
const imgFailed = ref(false)
const iconUrl = computed(() => classIcons.value[props.type] || '')

watch(iconUrl, () => {
  imgFailed.value = false
})
</script>
