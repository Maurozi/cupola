import { computed, ref } from 'vue'
import { useApi } from './useApi'

export const CALENDAR_TYPES = [
  { value: 'all', label: 'All' },
  { value: 'event', label: 'Events' },
  { value: 'market', label: 'Sales' },
  { value: 'drop', label: 'Twitch drops' }
]

export const TYPE_STYLES = {
  event: {
    label: 'Event',
    badgeClass: 'bg-sky-500/15 text-sky-300',
    pillClass: 'bg-sky-500/20 text-sky-200 hover:bg-sky-500/30',
    dotClass: 'bg-sky-400'
  },
  market: {
    label: 'Sale',
    badgeClass: 'bg-emerald-500/15 text-emerald-300',
    pillClass: 'bg-emerald-500/20 text-emerald-200 hover:bg-emerald-500/30',
    dotClass: 'bg-emerald-400'
  },
  drop: {
    label: 'Twitch drop',
    badgeClass: 'bg-purple-500/15 text-purple-300',
    pillClass: 'bg-purple-500/20 text-purple-200 hover:bg-purple-500/30',
    dotClass: 'bg-purple-400'
  }
}

export function formatCountdown(targetIso, nowMs = Date.now()) {
  const diff = new Date(targetIso).getTime() - nowMs
  if (diff <= 0) return '0m'
  const totalMins = Math.floor(diff / 60000)
  const days = Math.floor(totalMins / (60 * 24))
  const hours = Math.floor((totalMins % (60 * 24)) / 60)
  const mins = totalMins % 60
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${mins}m`
  return `${mins}m`
}

export function formatLocalDateTime(iso) {
  if (!iso) return ''
  return new Intl.DateTimeFormat(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  }).format(new Date(iso))
}

export function formatLocalDate(iso) {
  if (!iso) return ''
  return new Intl.DateTimeFormat(undefined, {
    weekday: 'short',
    month: 'short',
    day: 'numeric'
  }).format(new Date(iso))
}

const ZOOM_STORAGE_KEY = 'cupola_calendar_zoom_v1'
const TYPE_STORAGE_KEY = 'cupola_calendar_type_v1'

function loadSavedType() {
  try {
    const raw = localStorage.getItem(TYPE_STORAGE_KEY)
    if (raw === 'all' || raw === 'event' || raw === 'market' || raw === 'drop') {
      return raw
    }
  } catch {
    // Ignore storage error
  }
  return 'all'
}

export function persistCalendarType(val) {
  try {
    localStorage.setItem(TYPE_STORAGE_KEY, val)
  } catch {
    // Ignore storage error
  }
}

function loadSavedZoom() {
  try {
    const raw = Number(localStorage.getItem(ZOOM_STORAGE_KEY))
    if (Number.isFinite(raw) && raw >= 60 && raw <= 150) {
      return raw
    }
  } catch {
    // Ignore storage error
  }
  return 100
}

function persistZoom(val) {
  try {
    localStorage.setItem(ZOOM_STORAGE_KEY, String(val))
  } catch {
    // Ignore storage error
  }
}

export function useCalendar() {
  const api = useApi()

  const entries = ref([])
  const isLoading = ref(false)
  const errorMessage = ref('')
  const selectedType = ref(loadSavedType())
  const zoomLevel = ref(loadSavedZoom())
  const currentMonth = ref(new Date(new Date().getFullYear(), new Date().getMonth(), 1))
  const selectedEntry = ref(null)

  const monthLabel = computed(() =>
    new Intl.DateTimeFormat(undefined, { month: 'long', year: 'numeric' }).format(currentMonth.value)
  )

  const liveEntries = computed(() => {
    const now = Date.now()
    return entries.value
      .filter((e) => {
        const start = new Date(e.startsAt).getTime()
        const end = new Date(e.endsAt).getTime()
        return start <= now && end > now
      })
      .sort((a, b) => new Date(a.endsAt) - new Date(b.endsAt))
  })

  const endingSoonEntries = computed(() => {
    const now = Date.now()
    const windowMs = 72 * 60 * 60 * 1000
    return liveEntries.value.filter((e) => new Date(e.endsAt).getTime() - now <= windowMs)
  })

  async function fetchEntries() {
    isLoading.value = true
    errorMessage.value = ''
    try {
      const y = currentMonth.value.getFullYear()
      const m = currentMonth.value.getMonth()
      // Fetch a padded window (+/- 14 days) so multi-day events crossing month boundaries show up
      const from = new Date(y, m, -14, 0, 0, 0).toISOString()
      const to = new Date(y, m + 1, 21, 23, 59, 59).toISOString()
      const data = await api.getCalendarEntries({
        from,
        to,
        type: selectedType.value,
        realm: 'eu'
      })
      entries.value = Array.isArray(data.entries) ? data.entries : []
    } catch (err) {
      errorMessage.value = err.message || 'Failed to load calendar entries'
      entries.value = []
    } finally {
      isLoading.value = false
    }
  }

  function prevMonth() {
    const d = currentMonth.value
    currentMonth.value = new Date(d.getFullYear(), d.getMonth() - 1, 1)
    fetchEntries()
  }

  function nextMonth() {
    const d = currentMonth.value
    currentMonth.value = new Date(d.getFullYear(), d.getMonth() + 1, 1)
    fetchEntries()
  }

  function goToday() {
    const now = new Date()
    currentMonth.value = new Date(now.getFullYear(), now.getMonth(), 1)
    fetchEntries()
  }

  function zoomIn() {
    zoomLevel.value = Math.min(150, zoomLevel.value + 10)
    persistZoom(zoomLevel.value)
  }

  function zoomOut() {
    zoomLevel.value = Math.max(60, zoomLevel.value - 10)
    persistZoom(zoomLevel.value)
  }

  function resetZoom() {
    zoomLevel.value = 100
    persistZoom(100)
  }

  return {
    entries,
    isLoading,
    errorMessage,
    selectedType,
    zoomLevel,
    currentMonth,
    monthLabel,
    selectedEntry,
    liveEntries,
    endingSoonEntries,
    fetchEntries,
    prevMonth,
    nextMonth,
    goToday,
    zoomIn,
    zoomOut,
    resetZoom
  }
}
