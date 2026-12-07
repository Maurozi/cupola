<template>
  <main class="relative z-10 flex-1 w-full px-4 sm:px-6 lg:px-8 py-7 space-y-6">
    <div class="flex items-center justify-between gap-3 flex-wrap">
      <button
        type="button"
        class="px-3 py-1.5 rounded-lg text-xs font-medium bg-[#141417] hover:bg-[#1c1c21] text-zinc-200 transition inline-flex items-center gap-1.5"
        @click="goBack"
      >
        <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
        </svg>
        <span>Back to garage</span>
      </button>
      <span v-if="activeTank" class="text-[11px] text-zinc-500 font-mono">
        #{{ activeTank.tankId || activeTank.id }}
      </span>
    </div>

    <LoadingSpinner v-if="isLoading && !activeTank" text="Loading Tankopedia specifications..." />

    <template v-else-if="activeTank">
      <TankDetailHero
        :tank="activeTank"
        :encyclopedia="encyclopedia"
        :realm="wgRealm"
      />

      <TankSpecPanel v-if="encyclopedia?.default_profile" :profile="encyclopedia.default_profile" />

      <section
        v-else-if="isLoading"
        class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-8 flex flex-col items-center gap-3"
      >
        <div class="w-6 h-6 rounded-full border-2 border-zinc-700 border-t-white animate-spin"></div>
        <span class="text-xs text-zinc-400">Loading Tankopedia specifications...</span>
      </section>
    </template>

    <div v-else class="bg-garage-panel rounded-xl p-10 text-center space-y-2">
      <h3 class="font-medium-header text-lg font-semibold text-white">Vehicle not found</h3>
      <p class="text-xs text-garage-muted">Unable to locate this vehicle in Tankopedia.</p>
    </div>
  </main>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import TankDetailHero from '@/components/tank/TankDetailHero.vue'
import TankSpecPanel from '@/components/tank/TankSpecPanel.vue'
import LoadingSpinner from '@/components/layout/LoadingSpinner.vue'
import { useGarage } from '@/composables/useGarage'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const router = useRouter()
const { wgRealm, findTankById, fetchTankDetailByNumericId } = useGarage()
const { showToast } = useToast()

const isLoading = ref(false)
const fetchedTank = ref(null)
const encyclopedia = ref(null)

const activeTank = computed(() => {
  const fromRoster = findTankById(route.params.tankId)
  return fromRoster ? { ...fromRoster, ...(fetchedTank.value || {}) } : fetchedTank.value
})

function extractNumericId(raw) {
  const str = String(raw || '')
  const cleaned = str.startsWith('wg_') ? str.slice(3) : str
  const num = Number(cleaned)
  return Number.isInteger(num) && num > 0 ? num : null
}

async function loadDetail() {
  const numericId = extractNumericId(route.params.tankId)
  if (!numericId) return
  isLoading.value = true
  try {
    const res = await fetchTankDetailByNumericId(numericId)
    if (res) {
      fetchedTank.value = res.tank || null
      encyclopedia.value = res.encyclopedia || null
    }
  } catch (err) {
    showToast(err.message || 'Tank detail fetch failed')
  } finally {
    isLoading.value = false
  }
}

function goBack() {
  const from = route.query.from
  if (from === 'board') {
    router.push('/tier-board')
  } else {
    router.push('/garage')
  }
}

watch(() => route.params.tankId, loadDetail, { immediate: true })
</script>
