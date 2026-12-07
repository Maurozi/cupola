<template>
  <div
    v-if="entry"
    role="dialog"
    aria-modal="true"
    :aria-label="entry.title"
    class="fixed inset-0 z-50 flex justify-end bg-black/60"
    @click.self="$emit('close')"
  >
    <aside
      class="w-full max-w-md h-full overflow-y-auto p-6 flex flex-col gap-5"
      :class="isHoliday ? 'bg-[#0B111A]/95 backdrop-blur-xl' : 'bg-[#111113]'"
    >
      <div class="flex items-start justify-between gap-3">
        <div class="flex items-center gap-2 flex-wrap">
          <span
            class="px-2 py-0.5 rounded text-[11px] font-semibold"
            :class="typeStyle.badgeClass"
          >
            {{ typeStyle.label }}
          </span>
          <span
            v-if="isHoliday && (isTankmas || entry.type === 'twitch_drop')"
            class="px-2 py-0.5 rounded text-[11px] font-semibold bg-amber-400/15 text-amber-300 inline-flex items-center gap-1"
          >
            <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 12v8a2 2 0 01-2 2H6a2 2 0 01-2-2v-8m16 0H4m16 0l-1.5-4.5A2 2 0 0016.6 6H7.4a2 2 0 00-1.9 1.5L4 12m8-6v16" />
            </svg>
            <span>{{ isTankmas ? 'Holiday Ops · Tankmass' : 'Holiday Drops' }}</span>
          </span>
          <span
            v-else-if="isTankmas"
            class="px-2 py-0.5 rounded text-[11px] font-semibold bg-amber-400/20 text-amber-300"
          >
            Tankmass
          </span>
        </div>

        <button
          type="button"
          class="p-1.5 rounded-lg text-zinc-400 hover:text-white hover:bg-[#1c1c21] transition"
          aria-label="Close details"
          @click="$emit('close')"
        >
          &times;
        </button>
      </div>

      <div>
        <h2 class="text-xl font-semibold text-white leading-snug">{{ entry.title }}</h2>
        <p v-if="entry.summary" class="mt-2 text-sm text-zinc-200 leading-relaxed">{{ entry.summary }}</p>
      </div>

      <div
        class="rounded-xl p-4 space-y-2.5 text-xs"
        :class="isHoliday ? 'bg-[#121C24]/90' : 'bg-[#141417]'"
      >
        <div class="flex justify-between gap-4">
          <span class="text-zinc-400">Starts (local)</span>
          <span class="text-white font-medium tabular-nums">{{ formatLocalDateTime(entry.startsAt) }}</span>
        </div>
        <div class="flex justify-between gap-4">
          <span class="text-zinc-400">Ends (local)</span>
          <span class="text-white font-medium tabular-nums">{{ formatLocalDateTime(entry.endsAt) }}</span>
        </div>
      </div>

      <div v-if="entry.rewards && entry.rewards.length > 0" class="space-y-2">
        <h3 class="text-xs font-semibold text-zinc-400">Rewards and highlights</h3>
        <div class="flex flex-wrap gap-2">
          <template v-for="(rw, idx) in entry.rewards" :key="idx">
            <router-link
              v-if="rw.tankId"
              :to="`/tank/${rw.tankId}`"
              class="px-2.5 py-1 rounded-lg text-xs font-medium bg-sky-500/15 text-sky-300 hover:bg-sky-500/25 transition inline-flex items-center gap-1"
            >
              <span>{{ rw.label }}</span>
              <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
              </svg>
            </router-link>
            <span
              v-else
              class="px-2.5 py-1 rounded-lg text-xs font-medium"
              :class="isHoliday ? 'bg-[#121C24] text-slate-200' : 'bg-[#18181c] text-zinc-200'"
            >
              {{ rw.label }}
            </span>
          </template>
        </div>
      </div>

      <div class="mt-auto pt-4 flex flex-col gap-2">
        <a
          :href="entryIcsUrl"
          download
          class="w-full px-3 rounded-lg transition inline-flex items-center justify-center gap-1.5"
          :class="
            isHoliday
              ? 'h-9 text-xs font-semibold bg-gradient-to-r from-red-600 to-red-500 hover:from-red-500 hover:to-red-400 text-white shadow-[0_0_16px_rgba(220,38,38,0.35)]'
              : 'h-8 text-[11px] font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c]'
          "
        >
          <svg
            v-if="isHoliday"
            class="w-3.5 h-3.5 text-amber-300"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
            aria-hidden="true"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
          </svg>
          <span>{{ isHoliday ? 'Add to Holiday Schedule (.ics)' : 'Add to calendar (.ics)' }}</span>
        </a>

        <a
          v-if="entry.sourceUrl"
          :href="entry.sourceUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="w-full h-8 px-3 rounded-lg text-[11px] font-medium transition inline-flex items-center justify-center gap-1.5"
          :class="
            isHoliday
              ? 'bg-[#121C24] hover:bg-slate-800/80 text-slate-200'
              : 'bg-[#141417] hover:bg-[#1c1c21] text-zinc-200'
          "
        >
          <span>View source ({{ entry.sourceName || 'Official link' }})</span>
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14" />
          </svg>
        </a>
      </div>
    </aside>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted } from 'vue'
import { useApi } from '@/composables/useApi'
import { TYPE_STYLES, formatLocalDateTime } from '@/composables/useCalendar'
import { useTheme } from '@/composables/useTheme'

const { isHoliday } = useTheme()

const props = defineProps({
  entry: { type: Object, default: null }
})

const emit = defineEmits(['close'])

function onKeydown(e) {
  if (e.key === 'Escape' && props.entry) {
    emit('close')
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))

const api = useApi()

const typeStyle = computed(() => {
  if (!props.entry) return TYPE_STYLES.event
  return TYPE_STYLES[props.entry.type] || TYPE_STYLES.event
})

const isTankmas = computed(() =>
  Boolean(props.entry?.title && props.entry.title.toLowerCase().includes('tankmas'))
)

const entryIcsUrl = computed(() => {
  if (!props.entry) return '#'
  return api.buildCalendarEntryIcsUrl(props.entry.id)
})
</script>
