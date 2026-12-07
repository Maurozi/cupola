<template>
  <main class="w-full px-4 sm:px-6 lg:px-8 py-6">
    <div class="mb-6">
      <h1 class="font-large-header text-2xl sm:text-3xl font-semibold text-white tracking-tight">
        Events, markets and Twitch drops
      </h1>
      <p class="text-sm text-zinc-400 mt-1">
        Upcoming World of Tanks events, Armory and Black Market windows, and Twitch drop campaigns in your local time.
      </p>
    </div>

    <CalendarToolbar
      :month-label="monthLabel"
      :selected-type="selectedType"
      :is-admin="isAdmin"
      @prev="prevMonth"
      @next="nextMonth"
      @today="goToday"
      @update:selected-type="onFilterChange($event)"
      @subscribe="subscribeOpen = true"
    />

    <div v-if="isLoading" class="py-16 flex justify-center">
      <LoadingSpinner />
    </div>

    <div
      v-else-if="errorMessage"
      class="rounded-xl bg-rose-500/10 p-4 text-sm text-rose-300"
    >
      {{ errorMessage }}
    </div>

    <div v-else class="overflow-x-auto">
      <MonthGrid
        class="min-w-[720px]"
        :current-month="currentMonth"
        :entries="entries"
        @select="selectedEntry = $event"
      />
    </div>

    <footer class="mt-10 pt-6 text-[11px] text-zinc-500 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
      <span>Cupola is an independent fan site and is not affiliated with Wargaming.net.</span>
      <span>All dates are shown in your browser's local timezone.</span>
    </footer>

    <EntryDetailDrawer :entry="selectedEntry" @close="selectedEntry = null" />
    <SubscribeModal
      :open="subscribeOpen"
      :selected-type="selectedType"
      @close="subscribeOpen = false"
    />
  </main>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import CalendarToolbar from '@/components/calendar/CalendarToolbar.vue'
import EntryDetailDrawer from '@/components/calendar/EntryDetailDrawer.vue'
import MonthGrid from '@/components/calendar/MonthGrid.vue'
import SubscribeModal from '@/components/calendar/SubscribeModal.vue'
import LoadingSpinner from '@/components/layout/LoadingSpinner.vue'
import { useApi } from '@/composables/useApi'
import { useAuth } from '@/composables/useAuth'
import { useCalendar } from '@/composables/useCalendar'

const route = useRoute()
const router = useRouter()
const api = useApi()
const { session, isAuthenticated } = useAuth()

const {
  entries,
  isLoading,
  errorMessage,
  selectedType,
  currentMonth,
  monthLabel,
  selectedEntry,
  fetchEntries,
  prevMonth,
  nextMonth,
  goToday
} = useCalendar()

const subscribeOpen = ref(false)
const isAdmin = ref(false)

function syncQueryParams() {
  const query = {}
  if (selectedType.value !== 'all') query.type = selectedType.value
  router.replace({ query })
}

function onFilterChange(val) {
  selectedType.value = val
  syncQueryParams()
  fetchEntries()
}

async function checkAdmin() {
  if (!isAuthenticated.value || !session.value) {
    isAdmin.value = false
    return
  }
  try {
    const res = await api.getAdminCalendarStatus({
      accessToken: session.value.accessToken,
      accountId: session.value.accountId,
      realm: session.value.realm
    })
    isAdmin.value = Boolean(res?.isAdmin)
  } catch {
    isAdmin.value = false
  }
}

watch(isAuthenticated, checkAdmin)

onMounted(() => {
  if (typeof route.query.type === 'string') selectedType.value = route.query.type

  fetchEntries()
  checkAdmin()
})
</script>
