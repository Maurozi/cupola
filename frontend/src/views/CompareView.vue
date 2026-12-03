<template>
  <main class="relative z-10 flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-7 space-y-6">
    <!-- Dual Commander Input Bar -->
    <section class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-5 space-y-4">
      <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
        <div>
          <h2 class="font-large-header text-xl font-semibold text-white tracking-tight">
            Commander head-to-head comparison
          </h2>
          <p class="text-xs text-garage-muted mt-0.5">
            Compare service records, combat efficiency, and tier distribution between two commanders
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <div class="inline-flex rounded-lg bg-[#0b0b0c] p-0.5">
            <button
              type="button"
              :class="
                timeframe === 'all'
                  ? 'px-2.5 py-1 rounded-md text-xs font-semibold bg-white text-[#0b0b0c] transition'
                  : 'px-2.5 py-1 rounded-md text-xs font-medium text-zinc-400 hover:text-white transition'
              "
              @click="timeframe = 'all'"
            >
              Career Overall
            </button>
            <button
              type="button"
              :class="
                timeframe === '30d'
                  ? 'px-2.5 py-1 rounded-md text-xs font-semibold bg-white text-[#0b0b0c] transition'
                  : 'px-2.5 py-1 rounded-md text-xs font-medium text-zinc-400 hover:text-white transition'
              "
              @click="timeframe = '30d'"
            >
              Last 30 Days
            </button>
          </div>

          <button
            type="button"
            class="px-3 py-1.5 rounded-lg text-xs font-medium bg-[#0b0b0c] hover:bg-[#17171b] text-zinc-300 transition"
            @click="swapCommanders"
          >
            ⇄ Swap
          </button>

          <button
            type="button"
            title="Pick two random commanders and compare"
            class="px-3 py-1.5 rounded-lg text-xs font-medium bg-[#0b0b0c] hover:bg-[#17171b] text-zinc-200 transition"
            @click="randomMatchup"
          >
            🎲 Random Matchup
          </button>

          <button
            type="button"
            class="px-4 py-1.5 rounded-lg text-xs font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition"
            @click="runComparison"
          >
            Compare Commanders →
          </button>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <CommanderSlotInput
          v-model:realm="realmA"
          v-model:nickname="nickA"
          label="Commander 1"
          accent-class="text-red-400"
          :tag="tagA"
          @random="pickRandomSlot('a')"
          @submit="runComparison"
        />
        <CommanderSlotInput
          v-model:realm="realmB"
          v-model:nickname="nickB"
          label="Commander 2"
          accent-class="text-blue-400"
          :tag="tagB"
          @random="pickRandomSlot('b')"
          @submit="runComparison"
        />
      </div>
    </section>

    <LoadingSpinner
      v-if="isLoading"
      padding-class="py-10"
      text="Loading commander comparison telemetry..."
    />

    <div
      v-else-if="!snapshotA || !snapshotB"
      class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-10 text-center space-y-2"
    >
      <h3 class="font-medium-header text-lg font-semibold text-white">Enter two commanders to compare</h3>
      <p class="text-xs text-garage-muted max-w-md mx-auto">
        Search any two World of Tanks commanders or click
        <strong class="text-zinc-200">Random Matchup</strong> to compare ratings, win rates, damage, tier
        distribution, and composite scores.
      </p>
    </div>

    <div v-else class="space-y-6">
      <CompareSummaryBanner
        :a="snapshotA"
        :b="snapshotB"
        :score-a="activeScoreA"
        :score-b="activeScoreB"
      />
      <CompareStatCards :a="snapshotA" :b="snapshotB" :timeframe="timeframe" />
      <CompareChartsGrid :a="snapshotA" :b="snapshotB" />
    </div>
  </main>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import CommanderSlotInput from '@/components/compare/CommanderSlotInput.vue'
import CompareSummaryBanner from '@/components/compare/CompareSummaryBanner.vue'
import CompareStatCards from '@/components/compare/CompareStatCards.vue'
import CompareChartsGrid from '@/components/compare/CompareChartsGrid.vue'
import LoadingSpinner from '@/components/layout/LoadingSpinner.vue'
import { DEFAULT_WG_REALM } from '@/constants/wot'
import { useApi } from '@/composables/useApi'
import { useGarage } from '@/composables/useGarage'
import { useToast } from '@/composables/useToast'

const api = useApi()
const { wgNickname, wgRealm } = useGarage()
const { showToast } = useToast()

const nickA = ref('')
const nickB = ref('')
const realmA = ref(DEFAULT_WG_REALM)
const realmB = ref(DEFAULT_WG_REALM)
const timeframe = ref('all')
const isLoading = ref(false)
const dataA = ref(null)
const dataB = ref(null)

const snapshotA = computed(() => {
  if (!dataA.value) return null
  return timeframe.value === '30d' ? dataA.value.recent30d : dataA.value.career
})
const snapshotB = computed(() => {
  if (!dataB.value) return null
  return timeframe.value === '30d' ? dataB.value.recent30d : dataB.value.career
})

const activeScoreA = computed(() => {
  if (!dataA.value) return { score: 0, grade: 'F' }
  return timeframe.value === '30d' ? dataA.value.composite30d : dataA.value.composite
})
const activeScoreB = computed(() => {
  if (!dataB.value) return { score: 0, grade: 'F' }
  return timeframe.value === '30d' ? dataB.value.composite30d : dataB.value.composite
})

const tagA = computed(() => {
  if (!snapshotA.value) return '—'
  return snapshotA.value.clanTag ? `[${snapshotA.value.clanTag}] ${snapshotA.value.realm}` : snapshotA.value.realm
})
const tagB = computed(() => {
  if (!snapshotB.value) return '—'
  return snapshotB.value.clanTag ? `[${snapshotB.value.clanTag}] ${snapshotB.value.realm}` : snapshotB.value.realm
})

onMounted(() => {
  if (wgNickname.value && !nickA.value) {
    nickA.value = wgNickname.value
    realmA.value = wgRealm.value || DEFAULT_WG_REALM
  }
})

async function runComparison() {
  const a = nickA.value.trim()
  const b = nickB.value.trim()
  if (!a || !b) {
    showToast('Enter both Commander 1 and Commander 2 nicknames')
    return
  }

  isLoading.value = true
  try {
    const [resA, resB] = await Promise.all([
      api.getCommanderTelemetry(realmA.value, a),
      api.getCommanderTelemetry(realmB.value, b)
    ])
    dataA.value = resA
    dataB.value = resB
    showToast(`Compared ${resA.career.nickname} vs ${resB.career.nickname}`)
  } catch (err) {
    showToast(err.message || 'Unable to compare commanders')
  } finally {
    isLoading.value = false
  }
}

async function pickRandomSlot(slot) {
  try {
    if (slot === 'a') {
      const { nickname } = await api.getRandomCommander(realmA.value, nickB.value.trim())
      nickA.value = nickname
      if (nickB.value.trim()) await runComparison()
      else showToast(`Picked ${nickname} for Commander 1`)
    } else {
      const { nickname } = await api.getRandomCommander(realmB.value, nickA.value.trim())
      nickB.value = nickname
      if (nickA.value.trim()) await runComparison()
      else showToast(`Picked ${nickname} for Commander 2`)
    }
  } catch (err) {
    showToast(err.message)
  }
}

async function randomMatchup() {
  isLoading.value = true
  try {
    const first = await api.getRandomCommander(realmA.value)
    const second = await api.getRandomCommander(realmB.value, first.nickname)
    nickA.value = first.nickname
    nickB.value = second.nickname
    await runComparison()
  } catch (err) {
    isLoading.value = false
    showToast(err.message)
  }
}

function swapCommanders() {
  ;[nickA.value, nickB.value] = [nickB.value, nickA.value]
  ;[realmA.value, realmB.value] = [realmB.value, realmA.value]
  ;[dataA.value, dataB.value] = [dataB.value, dataA.value]
}
</script>
