<template>
  <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-3 mb-5">
    <div class="flex items-center gap-2 flex-wrap">
      <div class="inline-flex items-center rounded-lg bg-[#141417] p-0.5">
        <button
          type="button"
          class="p-1.5 rounded-md text-zinc-300 hover:text-white hover:bg-[#1c1c21] transition flex items-center justify-center"
          aria-label="Previous month"
          @click="$emit('prev')"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
          </svg>
        </button>
        <button
          type="button"
          class="px-3 py-1.5 rounded-md text-xs font-semibold text-white min-w-[140px] text-center"
          @click="$emit('today')"
        >
          {{ monthLabel }}
        </button>
        <button
          type="button"
          class="p-1.5 rounded-md text-zinc-300 hover:text-white hover:bg-[#1c1c21] transition flex items-center justify-center"
          aria-label="Next month"
          @click="$emit('next')"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>

      <button
        type="button"
        class="px-2.5 py-1.5 rounded-lg text-xs font-medium bg-[#141417] hover:bg-[#1c1c21] text-zinc-300 transition"
        @click="$emit('today')"
      >
        Today
      </button>
    </div>

    <div class="flex items-center gap-2 flex-wrap">
      <select
        :value="selectedType"
        aria-label="Filter calendar category"
        class="bg-[#141417] rounded-lg px-2.5 py-1.5 text-xs font-medium text-zinc-200 focus:outline-none"
        @change="$emit('update:selectedType', $event.target.value)"
      >
        <option v-for="t in CALENDAR_TYPES" :key="t.value" :value="t.value">
          {{ t.label }}
        </option>
      </select>

      <button
        type="button"
        class="px-3 py-1.5 rounded-lg text-xs font-semibold bg-[#141417] hover:bg-[#1c1c21] text-zinc-200 transition flex items-center gap-1.5"
        @click="$emit('subscribe')"
      >
        <svg class="w-3.5 h-3.5 text-zinc-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
          />
        </svg>
        <span>Subscribe (.ics)</span>
      </button>

      <router-link
        v-if="isAdmin"
        to="/admin/calendar"
        class="px-3 py-1.5 rounded-lg text-xs font-semibold bg-emerald-500/15 hover:bg-emerald-500/25 text-emerald-300 transition"
      >
        Manage
      </router-link>
    </div>
  </div>
</template>

<script setup>
import { CALENDAR_TYPES } from '@/composables/useCalendar'

defineProps({
  monthLabel: { type: String, required: true },
  selectedType: { type: String, required: true },
  isAdmin: { type: Boolean, default: false }
})

defineEmits(['prev', 'next', 'today', 'update:selectedType', 'subscribe'])
</script>
