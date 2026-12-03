<template>
  <svg
    v-if="type === 'heavyTank'"
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 15 18"
    :class="[sizeClass, colorClass]"
    class="shrink-0"
    aria-hidden="true"
  >
    <path fill="currentColor" d="M13.2 6.8l-7.5 9.1L7.5 18 15 9z" />
    <path fill="currentColor" d="M10.3 3.4l-7.4 9.1 1.8 2.1 7.4-9z" />
    <path fill="currentColor" d="M7.5 0L0 9l1.9 2.2 7.4-9z" />
  </svg>

  <svg
    v-else-if="type === 'mediumTank'"
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 12 15"
    :class="[sizeClass, colorClass]"
    class="shrink-0"
    aria-hidden="true"
  >
    <path fill="currentColor" fill-rule="evenodd" d="M12 7.5L9.7 4.7l-6 7.5L6 15zM6 0L0 7.5l2.3 2.8 6-7.5z" />
  </svg>

  <svg
    v-else-if="type === 'lightTank'"
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 11 13"
    :class="[sizeClass, colorClass]"
    class="shrink-0"
    aria-hidden="true"
  >
    <path fill="currentColor" fill-rule="evenodd" d="M5.5 0L0 6.5 5.5 13 11 6.5z" />
  </svg>

  <svg
    v-else-if="type === 'AT_SPG'"
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 14 14"
    :class="[sizeClass, colorClass]"
    class="shrink-0"
    aria-hidden="true"
  >
    <polygon fill="currentColor" points="1,2 13,2 7,13" />
  </svg>

  <svg
    v-else-if="type === 'SPG'"
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 14 14"
    :class="[sizeClass, colorClass]"
    class="shrink-0"
    aria-hidden="true"
  >
    <rect fill="currentColor" x="2" y="2" width="10" height="10" />
  </svg>
</template>

<script setup>
defineProps({
  type: { type: String, required: true },
  sizeClass: { type: String, default: 'w-3.5 h-3.5' },
  colorClass: { type: String, default: 'text-[#DFD9B7]' }
})
</script>
