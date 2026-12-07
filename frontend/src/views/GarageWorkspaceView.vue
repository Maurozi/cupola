<template>
  <main class="relative z-10 flex-1 w-full px-4 sm:px-6 lg:px-8 py-4 space-y-3.5">
    <CommanderBanner />
    <FilterToolbar />

    <LoadingSpinner v-if="isLoading" :text="loadingText" />

    <template v-else-if="filteredTanks.length > 0">
      <template v-if="mode === 'grid'">
        <section
          class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 2xl:grid-cols-6 gap-2.5"
        >
          <TankCard
            v-for="tank in paginatedTanks"
            :key="tank.id"
            :tank="tank"
            @open="openTank"
          />
        </section>

        <nav
          v-if="filteredTanks.length > 24"
          aria-label="Grid pagination"
          class="pt-2 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2.5"
        >
          <div class="flex items-center gap-2 text-[11px] text-zinc-400">
            <span class="tabular-nums">
              Showing {{ pageRangeStart }}–{{ pageRangeEnd }} of {{ filteredTanks.length }}
            </span>
            <select
              v-model.number="pageSize"
              aria-label="Tanks per page"
              class="h-7 bg-[#141417] rounded-lg px-2.5 text-[11px] text-zinc-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-white/40"
            >
              <option :value="24">24 per page</option>
              <option :value="48">48 per page</option>
              <option :value="96">96 per page</option>
            </select>
          </div>

          <div v-if="totalPages > 1" class="h-7 inline-flex items-center rounded-lg bg-[#141417] p-0.5 self-start sm:self-auto">
            <button
              type="button"
              class="w-6 h-6 rounded-md text-zinc-200 hover:text-white hover:bg-[#1c1c21] transition inline-flex items-center justify-center disabled:opacity-40"
              :disabled="currentPage <= 1"
              aria-label="Previous page"
              @click="goToPage(currentPage - 1)"
            >
              <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
              </svg>
            </button>

            <template v-for="item in visiblePages" :key="item.key">
              <span
                v-if="item.ellipsis"
                class="px-1.5 text-[11px] text-zinc-400 select-none"
              >
                …
              </span>
              <button
                v-else
                type="button"
                :class="
                  item.page === currentPage
                    ? 'h-6 px-2.5 rounded-md text-[11px] font-semibold bg-white text-[#0b0b0c] tabular-nums inline-flex items-center justify-center'
                    : 'h-6 px-2.5 rounded-md text-[11px] font-medium text-zinc-200 hover:text-white hover:bg-[#1c1c21] tabular-nums transition inline-flex items-center justify-center'
                "
                @click="goToPage(item.page)"
              >
                {{ item.page }}
              </button>
            </template>

            <button
              type="button"
              class="w-6 h-6 rounded-md text-zinc-200 hover:text-white hover:bg-[#1c1c21] transition inline-flex items-center justify-center disabled:opacity-40"
              :disabled="currentPage >= totalPages"
              aria-label="Next page"
              @click="goToPage(currentPage + 1)"
            >
              <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
              </svg>
            </button>
          </div>
        </nav>
      </template>

      <template v-else>
        <div
          v-if="!isAuthenticated"
          class="bg-garage-panel rounded-xl p-10 text-center space-y-3"
        >
          <h3 class="font-medium-header text-base font-semibold text-white">Log in to use the tier board</h3>
          <p class="text-xs text-zinc-400 max-w-md mx-auto">
            The tier board only shows vehicles where you have played at least 1 battle.
          </p>
          <button
            type="button"
            class="h-7 px-3 rounded-lg text-[11px] font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition inline-flex items-center"
            @click="loginWithWargaming('eu')"
          >
            Log in with Wargaming
          </button>
        </div>

        <EmptyFilterState v-else-if="boardTanks.length === 0" @reset="resetAllFilters" />

        <section v-else class="space-y-2.5">
          <TierBoardRow
            v-for="gradeKey in boardRows"
            :key="gradeKey || 'NONE'"
            :grade-key="gradeKey"
            :tanks="tanksByGrade[gradeKey] || []"
            @drag-start="handleDragStart"
            @drop-grade="handleDropGrade"
            @open="handleBoardOpen"
          />
        </section>
      </template>
    </template>

    <EmptyFilterState v-else @reset="resetAllFilters" />
  </main>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import CommanderBanner from '@/components/garage/CommanderBanner.vue'
import FilterToolbar from '@/components/garage/FilterToolbar.vue'
import TankCard from '@/components/garage/TankCard.vue'
import TierBoardRow from '@/components/garage/TierBoardRow.vue'
import EmptyFilterState from '@/components/garage/EmptyFilterState.vue'
import LoadingSpinner from '@/components/layout/LoadingSpinner.vue'
import { TIER_GRADES } from '@/constants/wot'
import { useAuth } from '@/composables/useAuth'
import { useGarage } from '@/composables/useGarage'
import { useRatings } from '@/composables/useRatings'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  mode: { type: String, default: 'grid' }
})

const router = useRouter()
const { session, isAuthenticated, ownsTank, ensureOwnedTanksLoaded, loginWithWargaming } = useAuth()
const { filteredTanks, wgNickname, findTankById, isLoading, loadingText, resetAllFilters } = useGarage()
const { getTankGrade, setTankGrade } = useRatings()
const { showToast } = useToast()

onMounted(ensureOwnedTanksLoaded)

const boardRows = [...TIER_GRADES, '']
const draggedTankId = ref(null)
const suppressBoardClick = ref(false)
const currentPage = ref(1)
const pageSize = ref(48)

const totalPages = computed(() => Math.max(1, Math.ceil(filteredTanks.value.length / pageSize.value)))

const paginatedTanks = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredTanks.value.slice(start, start + pageSize.value)
})

const pageRangeStart = computed(() => (currentPage.value - 1) * pageSize.value + 1)
const pageRangeEnd = computed(() =>
  Math.min(currentPage.value * pageSize.value, filteredTanks.value.length)
)

const visiblePages = computed(() => {
  const total = totalPages.value
  const cur = currentPage.value
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => ({ key: `p-${i + 1}`, page: i + 1 }))
  }
  const pages = new Set([1, total, cur - 1, cur, cur + 1].filter((p) => p >= 1 && p <= total))
  const sorted = [...pages].sort((a, b) => a - b)
  const out = []
  for (let i = 0; i < sorted.length; i++) {
    if (i > 0 && sorted[i] - sorted[i - 1] > 1) {
      out.push({ key: `e-${sorted[i - 1]}`, ellipsis: true })
    }
    out.push({ key: `p-${sorted[i]}`, page: sorted[i] })
  }
  return out
})

watch([() => filteredTanks.value.length, pageSize], () => {
  currentPage.value = 1
})

function goToPage(page) {
  const next = Math.max(1, Math.min(totalPages.value, page))
  if (next === currentPage.value) return
  currentPage.value = next
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

const boardTanks = computed(() =>
  filteredTanks.value.filter((tank) => canRateTank(tank.id))
)

const tanksByGrade = computed(() => {
  const grouped = { S: [], A: [], B: [], C: [], D: [], F: [], '': [] }
  for (const tank of boardTanks.value) {
    const g = getTankGrade(tank.id)
    if (grouped[g]) grouped[g].push(tank)
    else grouped[''].push(tank)
  }
  return grouped
})

function openTank(tank) {
  const id = tank.tankId || tank.id
  router.push({ path: `/tank/${id}`, query: { from: props.mode } })
}

function handleDragStart(tankId) {
  draggedTankId.value = tankId
}

function canRateTank(tankId) {
  if (!isAuthenticated.value) return false
  if (ownsTank(tankId)) return true
  if (session.value?.nickname && wgNickname.value && session.value.nickname.toLowerCase() === wgNickname.value.toLowerCase()) {
    const t = findTankById(tankId)
    return Boolean(t && typeof t.battles === 'number' && t.battles >= 1)
  }
  return false
}

function handleDropGrade(targetGrade) {
  if (!draggedTankId.value) return
  if (!isAuthenticated.value) {
    showToast('Log in with Wargaming to rate vehicles you have played')
    draggedTankId.value = null
    return
  }
  if (!canRateTank(draggedTankId.value)) {
    showToast('Play at least 1 battle in this vehicle to rate it')
    draggedTankId.value = null
    return
  }
  setTankGrade(draggedTankId.value, targetGrade, false)
  draggedTankId.value = null
  suppressBoardClick.value = true
  setTimeout(() => {
    suppressBoardClick.value = false
  }, 120)
}

function handleBoardOpen(tank) {
  if (suppressBoardClick.value) return
  openTank(tank)
}
</script>
