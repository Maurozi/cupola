<template>
  <div
    v-if="isHoliday && snowfallEnabled"
    class="fixed inset-0 z-20 pointer-events-none overflow-hidden select-none"
    aria-hidden="true"
  >
    <span
      v-for="flake in flakes"
      :key="flake.id"
      class="snowflake-particle absolute top-[-12px] rounded-full bg-slate-50"
      :style="flake.style"
    />
  </div>
</template>

<script setup>
import { useSnowfall } from '@/composables/useSnowfall'
import { useTheme } from '@/composables/useTheme'

const { snowfallEnabled } = useSnowfall()
const { isHoliday } = useTheme()

// Deterministic, lightweight particle distribution (GPU-composited via translate3d)
const flakes = Array.from({ length: 34 }, (_, i) => {
  const left = ((i * 29 + 7) % 100) + ((i % 3) * 0.35)
  const size = 2 + (i % 3) * 1.25
  const duration = 11 + (i % 7) * 2.1
  const delay = -((i * 1.7) % duration)
  const opacity = 0.22 + (i % 5) * 0.1
  const drift = (i % 2 === 0 ? 1 : -1) * (14 + (i % 4) * 8)

  return {
    id: i,
    style: {
      left: `${left.toFixed(2)}%`,
      width: `${size}px`,
      height: `${size}px`,
      opacity: opacity.toFixed(2),
      '--snow-drift': `${drift}px`,
      animationDuration: `${duration.toFixed(1)}s`,
      animationDelay: `${delay.toFixed(1)}s`
    }
  }
})
</script>

<style scoped>
@keyframes snowfall-fall {
  0% {
    transform: translate3d(0, -16px, 0);
  }
  50% {
    transform: translate3d(var(--snow-drift, 18px), 52vh, 0);
  }
  100% {
    transform: translate3d(calc(var(--snow-drift, 18px) * -0.5), 104vh, 0);
  }
}

.snowflake-particle {
  will-change: transform;
  animation-name: snowfall-fall;
  animation-timing-function: linear;
  animation-iteration-count: infinite;
  box-shadow: 0 0 6px rgba(248, 250, 252, 0.45);
}

@media (prefers-reduced-motion: reduce) {
  .snowflake-particle {
    animation: none;
    display: none;
  }
}
</style>
