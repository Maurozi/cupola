<template>
  <main class="w-full px-4 sm:px-6 lg:px-8 py-3.5">
    <div class="mb-3.5 flex flex-wrap items-center justify-between gap-2">
      <div>
        <div class="flex items-center gap-2 flex-wrap">
          <h1
            class="font-large-header text-lg sm:text-xl font-semibold tracking-tight"
            :class="isHoliday ? 'text-slate-50' : 'text-white'"
          >
            {{ isHoliday ? 'Holiday Ops, Events & Twitch Drops' : 'Events, sales and Twitch drops' }}
          </h1>
          <span
            v-if="isHoliday"
            class="px-2 py-0.5 rounded-full text-[10px] font-semibold uppercase tracking-wider bg-amber-400/15 text-amber-300"
          >
            Advent Schedule
          </span>
        </div>
        <p class="text-xs mt-0.5" :class="isHoliday ? 'text-slate-400' : 'text-zinc-400'">
          {{
            isHoliday
              ? 'Upcoming World of Tanks events, Armory & Tankmass windows, and Twitch drop campaigns in your local time.'
              : 'Upcoming World of Tanks events, Armory and Black Market windows, and Twitch drop campaigns in your local time.'
          }}
        </p>
      </div>
    </div>

    <CalendarToolbar
      :month-label="monthLabel"
      :selected-type="selectedType"
      :zoom-level="zoomLevel"
      @prev="prevMonth"
      @next="nextMonth"
      @today="onReset"
      @update:selected-type="onFilterChange($event)"
      @zoom-in="zoomIn"
      @zoom-out="zoomOut"
      @reset-zoom="resetZoom"
    />

    <div v-if="isLoading" class="py-16 flex justify-center">
      <LoadingSpinner />
    </div>

    <div
      v-else-if="errorMessage"
      class="rounded-xl bg-rose-500/10 p-4 text-xs text-rose-300 flex items-center justify-between gap-3"
    >
      <span>{{ errorMessage }}</span>
      <button
        type="button"
        class="h-7 px-2.5 rounded-lg text-[11px] font-semibold bg-rose-500/20 hover:bg-rose-500/30 text-rose-200 transition inline-flex items-center shrink-0"
        @click="fetchEntries"
      >
        Retry
      </button>
    </div>

    <div v-else class="space-y-2.5">
      <div class="flex items-center flex-wrap gap-4 text-[11px] text-zinc-400">
        <span class="inline-flex items-center gap-1.5">
          <span class="w-2 h-2 rounded-full bg-sky-500"></span>
          <span>Event</span>
        </span>
        <span class="inline-flex items-center gap-1.5">
          <span class="w-2 h-2 rounded-full bg-emerald-500"></span>
          <span>Sale</span>
        </span>
        <span class="inline-flex items-center gap-1.5">
          <span class="w-2 h-2 rounded-full bg-purple-500"></span>
          <span>Twitch drop</span>
        </span>
        <span class="inline-flex items-center gap-1.5">
          <span class="w-2 h-2 rounded-full bg-yellow-400"></span>
          <span>Tankmass</span>
        </span>
      </div>

      <div class="overflow-x-auto">
        <MonthGrid
          class="min-w-[720px]"
          :current-month="currentMonth"
          :entries="entries"
          :zoom="zoomLevel"
          @select="selectedEntry = $event"
        />
      </div>
    </div>

    <footer class="mt-5 pt-3 text-[10px] text-zinc-400 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
      <span>Cupola is an independent fan site and is not affiliated with Wargaming.net.</span>
      <span>All dates are shown in your browser's local timezone.</span>
    </footer>

    <EntryDetailDrawer :entry="selectedEntry" @close="selectedEntry = null" />
  </main>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import CalendarToolbar from '@/components/calendar/CalendarToolbar.vue'
import EntryDetailDrawer from '@/components/calendar/EntryDetailDrawer.vue'
import MonthGrid from '@/components/calendar/MonthGrid.vue'
import LoadingSpinner from '@/components/layout/LoadingSpinner.vue'
import { persistCalendarType, useCalendar } from '@/composables/useCalendar'
import { useTheme } from '@/composables/useTheme'

const { isHoliday } = useTheme()

const route = useRoute()
const router = useRouter()

const {
  entries,
  isLoading,
  errorMessage,
  selectedType,
  zoomLevel,
  currentMonth,
  monthLabel,
  selectedEntry,
  fetchEntries,
  prevMonth,
  nextMonth,
  goToday,
  zoomIn,
  zoomOut,
  resetZoom
} = useCalendar()

function syncQueryParams() {
  const query = {}
  if (selectedType.value !== 'all') query.type = selectedType.value
  router.replace({ query })
}

function onFilterChange(val) {
  selectedType.value = val
  persistCalendarType(val)
  syncQueryParams()
  fetchEntries()
}

function onReset() {
  selectedType.value = 'all'
  persistCalendarType('all')
  syncQueryParams()
  goToday()
}

onMounted(() => {
  if (typeof route.query.type === 'string') {
    selectedType.value = route.query.type
    persistCalendarType(route.query.type)
  }

  fetchEntries()
})
</script>
