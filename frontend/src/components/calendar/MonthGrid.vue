<template>
  <div
    class="rounded-xl overflow-hidden"
    :class="
      isHoliday
        ? 'backdrop-blur-md bg-slate-900/75 shadow-[0_10px_30px_rgba(0,0,0,0.3)]'
        : 'bg-[#111113]'
    "
  >
    <!-- Weekday header -->
    <div
      class="grid grid-cols-7"
      :class="isHoliday ? 'bg-[#121C24]/95' : 'bg-[#141417]'"
    >
      <div
        v-for="day in weekdayLabels"
        :key="day"
        class="py-1.5 px-2 text-center text-[11px] font-semibold"
        :class="isHoliday ? 'text-slate-300' : 'text-zinc-400'"
      >
        {{ day }}
      </div>
    </div>

    <!-- 6 week rows -->
    <div class="divide-y" :class="isHoliday ? 'divide-sky-200/10' : 'divide-[#18181c]'">
      <div
        v-for="week in weeks"
        :key="week.key"
        class="relative"
        :style="{ minHeight: `${weekMinHeight}px` }"
      >
        <!-- Background 7-column day cells -->
        <div
          class="absolute inset-0 grid grid-cols-7 gap-px pointer-events-none"
          :class="isHoliday ? 'bg-sky-200/10' : 'bg-[#18181c]'"
        >
          <div
            v-for="day in week.days"
            :key="day.key"
            :class="[
              day.inCurrentMonth
                ? isHoliday
                  ? 'bg-[#121C24]/75'
                  : 'bg-[#111113]'
                : isHoliday
                  ? 'bg-[#0B111A]/85'
                  : 'bg-[#0d0d0f]',
              day.isToday
                ? isHoliday
                  ? 'bg-amber-400/[0.06] border-t-2 border-amber-400'
                  : 'bg-[#16161c] border-t-2 border-red-500'
                : ''
            ]"
          />
        </div>

        <!-- Foreground day numbers + sub-day proportional timetable lanes -->
        <div class="relative z-10 flex flex-col">
          <div class="grid grid-cols-7 pt-1 pb-1">
            <div
              v-for="day in week.days"
              :key="day.key"
              class="text-center"
            >
              <span
                class="inline-flex items-center justify-center w-5 h-5 rounded-full text-[11px] font-semibold tabular-nums"
                :class="
                  day.isToday
                    ? isHoliday
                      ? 'bg-red-600 text-white shadow-[0_0_8px_rgba(220,38,38,0.5)]'
                      : 'bg-red-500 text-white'
                    : day.inCurrentMonth
                      ? isHoliday
                        ? 'text-slate-200'
                        : 'text-zinc-200'
                      : isHoliday
                        ? 'text-slate-600'
                        : 'text-zinc-600'
                "
              >
                {{ day.dayNumber }}
              </span>
            </div>
          </div>

          <div
            v-if="week.lanes.length > 0"
            class="space-y-0.5 pb-1.5"
          >
            <div
              v-for="(laneBars, laneIdx) in week.lanes"
              :key="`${week.key}-lane-${laneIdx}`"
              class="relative w-full"
              :style="{ height: `${barHeight}px` }"
            >
              <button
                v-for="bar in laneBars"
                :key="`${week.key}-${bar.entry.id}`"
                type="button"
                :style="{
                  left: `calc(${bar.leftPct}% + ${bar.continuesFromPrev ? 0 : 1}px)`,
                  width: `calc(${bar.widthPct}% - ${(bar.continuesFromPrev ? 0 : 1) + (bar.continuesToNext ? 0 : 1)}px)`,
                  fontSize: `${barFontSize}px`
                }"
                :class="[
                  'absolute top-0 bottom-0 px-1.5 font-medium truncate text-left transition flex items-center gap-1 focus:outline-none focus-visible:ring-2 focus-visible:ring-white/60',
                  bar.continuesFromPrev ? 'rounded-l-none' : 'rounded-l-md',
                  bar.continuesToNext ? 'rounded-r-none' : 'rounded-r-md',
                  barColorClass(bar.entry)
                ]"
                :title="`${bar.entry.title} · ${formatLocalDateTime(bar.entry.startsAt)} – ${formatLocalDateTime(bar.entry.endsAt)}`"
                @click="$emit('select', bar.entry)"
              >
                <span v-if="bar.timeLabel" class="opacity-85 tabular-nums shrink-0">{{ bar.timeLabel }}</span>
                <span class="truncate font-semibold">{{ bar.entry.title }}</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { formatLocalDateTime } from '@/composables/useCalendar'
import { useTheme } from '@/composables/useTheme'

const { isHoliday } = useTheme()

const props = defineProps({
  currentMonth: { type: Date, required: true },
  entries: { type: Array, default: () => [] },
  zoom: { type: Number, default: 100 }
})

const zoomScale = computed(() => Math.max(0.6, Math.min(1.5, props.zoom / 100)))
const weekMinHeight = computed(() => Math.round(96 * zoomScale.value))
const barHeight = computed(() => Math.round(20 * zoomScale.value))
const barFontSize = computed(() => Math.max(8, Math.round(10 * zoomScale.value)))

defineEmits(['select'])

const weekdayLabels = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']
const WEEK_MS = 7 * 24 * 60 * 60 * 1000

function formatTime24(date) {
  const hh = String(date.getHours()).padStart(2, '0')
  const mm = String(date.getMinutes()).padStart(2, '0')
  return `${hh}:${mm}`
}

function isTankmas(entry) {
  return Boolean(entry?.title && entry.title.toLowerCase().includes('tankmas'))
}

function barColorClass(entry) {
  if (isTankmas(entry)) {
    return 'bg-gradient-to-r from-amber-300 via-yellow-400 to-amber-500 hover:from-amber-200 hover:to-amber-400 text-[#0b0b0c]'
  }
  switch (entry.type) {
    case 'market':
      return 'bg-emerald-600/85 hover:bg-emerald-500 text-white'
    case 'drop':
      return 'bg-purple-600/85 hover:bg-purple-500 text-white'
    default:
      return 'bg-sky-600/85 hover:bg-sky-500 text-white'
  }
}

const weeks = computed(() => {
  const year = props.currentMonth.getFullYear()
  const month = props.currentMonth.getMonth()
  const firstOfMonth = new Date(year, month, 1)
  const startOffset = (firstOfMonth.getDay() + 6) % 7
  const gridStart = new Date(year, month, 1 - startOffset, 0, 0, 0, 0)

  const today = new Date()
  const todayKey = `${today.getFullYear()}-${today.getMonth()}-${today.getDate()}`

  const result = []
  for (let w = 0; w < 6; w++) {
    const weekStart = new Date(gridStart.getFullYear(), gridStart.getMonth(), gridStart.getDate() + w * 7, 0, 0, 0, 0)
    const weekEndExclusive = new Date(weekStart.getFullYear(), weekStart.getMonth(), weekStart.getDate() + 7, 0, 0, 0, 0)
    const wStartMs = weekStart.getTime()
    const wEndMs = weekEndExclusive.getTime()

    const days = []
    for (let d = 0; d < 7; d++) {
      const dayDate = new Date(weekStart.getFullYear(), weekStart.getMonth(), weekStart.getDate() + d, 0, 0, 0, 0)
      const key = `${dayDate.getFullYear()}-${dayDate.getMonth()}-${dayDate.getDate()}`
      days.push({
        key,
        dayNumber: dayDate.getDate(),
        inCurrentMonth: dayDate.getMonth() === month,
        isToday: key === todayKey
      })
    }

    const overlapping = props.entries
      .map((entry) => {
        const sDate = new Date(entry.startsAt)
        const eDate = new Date(entry.endsAt)
        const sMs = sDate.getTime()
        const eMs = eDate.getTime()
        if (sMs >= wEndMs || eMs <= wStartMs) return null

        const clampedStart = Math.max(sMs, wStartMs)
        const clampedEnd = Math.min(eMs, wEndMs)
        const leftPct = ((clampedStart - wStartMs) / WEEK_MS) * 100
        const rightPct = ((clampedEnd - wStartMs) / WEEK_MS) * 100
        const widthPct = Math.max(rightPct - leftPct, 2)

        const continuesFromPrev = sMs < wStartMs
        const continuesToNext = eMs > wEndMs

        return {
          entry,
          clampedStart,
          clampedEnd,
          leftPct,
          widthPct,
          continuesFromPrev,
          continuesToNext,
          timeLabel: continuesFromPrev ? '' : formatTime24(sDate)
        }
      })
      .filter(Boolean)
      .sort((a, b) => {
        if (a.clampedStart !== b.clampedStart) return a.clampedStart - b.clampedStart
        const durA = a.clampedEnd - a.clampedStart
        const durB = b.clampedEnd - b.clampedStart
        return durB - durA
      })

    // Pack into lanes by exact timestamp so back-to-back events (e.g. ending 17:00 & starting 17:00) share the same row
    const laneEnds = []
    const lanes = []
    for (const bar of overlapping) {
      let laneIdx = laneEnds.findIndex((endMs) => endMs <= bar.clampedStart)
      if (laneIdx === -1) {
        laneIdx = laneEnds.length
        laneEnds.push(bar.clampedEnd)
        lanes.push([])
      } else {
        laneEnds[laneIdx] = bar.clampedEnd
      }
      lanes[laneIdx].push(bar)
    }

    result.push({
      key: `week-${w}-${weekStart.toISOString().slice(0, 10)}`,
      days,
      lanes
    })
  }

  return result
})
</script>
