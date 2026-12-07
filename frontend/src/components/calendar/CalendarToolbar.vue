<template>
  <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-2 mb-3">
    <div class="flex items-center gap-1.5 flex-wrap">
      <div
        class="h-7 inline-flex items-center rounded-lg p-0.5"
        :class="isHoliday ? 'bg-[#121C24]/90' : 'bg-[#141417]'"
      >
        <button
          type="button"
          class="w-6 h-6 rounded-md transition inline-flex items-center justify-center"
          :class="isHoliday ? 'text-slate-200 hover:text-white hover:bg-slate-800/80' : 'text-zinc-200 hover:text-white hover:bg-[#1c1c21]'"
          aria-label="Previous month"
          @click="$emit('prev')"
        >
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
          </svg>
        </button>
        <span
          class="h-6 px-2.5 text-[11px] font-semibold min-w-[116px] text-center inline-flex items-center justify-center select-none"
          :class="isHoliday ? 'text-amber-300' : 'text-white'"
        >
          {{ monthLabel }}
        </span>
        <button
          type="button"
          class="w-6 h-6 rounded-md transition inline-flex items-center justify-center"
          :class="isHoliday ? 'text-slate-200 hover:text-white hover:bg-slate-800/80' : 'text-zinc-200 hover:text-white hover:bg-[#1c1c21]'"
          aria-label="Next month"
          @click="$emit('next')"
        >
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>

      <button
        type="button"
        class="h-7 px-2.5 rounded-lg text-[11px] font-medium transition inline-flex items-center"
        :class="
          isHoliday
            ? 'bg-[#121C24]/90 hover:bg-slate-800/80 text-slate-200 hover:text-white'
            : 'bg-[#141417] hover:bg-[#1c1c21] text-zinc-200 hover:text-white'
        "
        @click="$emit('today')"
      >
        Reset
      </button>
    </div>

    <div class="flex items-center gap-1.5 flex-wrap">
      <div
        class="h-7 inline-flex items-center rounded-lg p-0.5"
        :class="isHoliday ? 'bg-[#121C24]/90' : 'bg-[#141417]'"
      >
        <button
          type="button"
          class="w-6 h-6 rounded-md transition inline-flex items-center justify-center disabled:opacity-40"
          :class="isHoliday ? 'text-slate-200 hover:text-white hover:bg-slate-800/80' : 'text-zinc-200 hover:text-white hover:bg-[#1c1c21]'"
          :disabled="zoomLevel <= 60"
          aria-label="Zoom out"
          title="Zoom out"
          @click="$emit('zoom-out')"
        >
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 12H4" />
          </svg>
        </button>
        <button
          type="button"
          class="h-6 px-2 rounded-md text-[11px] font-medium hover:text-white tabular-nums min-w-[42px] text-center inline-flex items-center justify-center"
          :class="isHoliday ? 'text-slate-200' : 'text-zinc-200'"
          title="Reset zoom"
          @click="$emit('reset-zoom')"
        >
          {{ zoomLevel }}%
        </button>
        <button
          type="button"
          class="w-6 h-6 rounded-md transition inline-flex items-center justify-center disabled:opacity-40"
          :class="isHoliday ? 'text-slate-200 hover:text-white hover:bg-slate-800/80' : 'text-zinc-200 hover:text-white hover:bg-[#1c1c21]'"
          :disabled="zoomLevel >= 150"
          aria-label="Zoom in"
          title="Zoom in"
          @click="$emit('zoom-in')"
        >
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
        </button>
      </div>

      <select
        :value="selectedType"
        aria-label="Filter calendar category"
        class="h-7 rounded-lg px-2.5 text-[11px] font-medium focus:outline-none"
        :class="
          isHoliday
            ? 'bg-[#121C24]/90 text-slate-200 focus-visible:ring-2 focus-visible:ring-amber-400/50'
            : 'bg-[#141417] text-zinc-200 focus-visible:ring-2 focus-visible:ring-white/40'
        "
        @change="$emit('update:selectedType', $event.target.value)"
      >
        <option v-for="t in CALENDAR_TYPES" :key="t.value" :value="t.value">
          {{ t.label }}
        </option>
      </select>
    </div>
  </div>
</template>

<script setup>
import { CALENDAR_TYPES } from '@/composables/useCalendar'
import { useTheme } from '@/composables/useTheme'

const { isHoliday } = useTheme()

defineProps({
  monthLabel: { type: String, required: true },
  selectedType: { type: String, required: true },
  zoomLevel: { type: Number, default: 100 }
})

defineEmits(['prev', 'next', 'today', 'update:selectedType', 'zoom-in', 'zoom-out', 'reset-zoom'])
</script>
