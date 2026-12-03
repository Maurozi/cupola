<template>
  <main class="relative z-10 flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-7 space-y-6">
    <CommanderSelector />
    <CommanderBanner />
    <GarageStatsStrip />
    <FilterToolbar />

    <LoadingSpinner v-if="isLoading" :text="loadingText" />

    <template v-else-if="filteredTanks.length > 0">
      <section
        v-if="mode === 'grid'"
        class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4"
      >
        <TankCard
          v-for="tank in filteredTanks"
          :key="tank.id"
          :tank="tank"
          @open="openTank"
        />
      </section>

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

    <EmptyFilterState v-else @reset="resetAllFilters" />
  </main>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import CommanderSelector from '@/components/garage/CommanderSelector.vue'
import CommanderBanner from '@/components/garage/CommanderBanner.vue'
import GarageStatsStrip from '@/components/garage/GarageStatsStrip.vue'
import FilterToolbar from '@/components/garage/FilterToolbar.vue'
import TankCard from '@/components/garage/TankCard.vue'
import TierBoardRow from '@/components/garage/TierBoardRow.vue'
import EmptyFilterState from '@/components/garage/EmptyFilterState.vue'
import LoadingSpinner from '@/components/layout/LoadingSpinner.vue'
import { TIER_GRADES } from '@/constants/wot'
import { useGarage } from '@/composables/useGarage'
import { useRatings } from '@/composables/useRatings'

const props = defineProps({
  mode: { type: String, default: 'grid' }
})

const router = useRouter()
const { filteredTanks, isLoading, loadingText, resetAllFilters } = useGarage()
const { getTankGrade, setTankGrade } = useRatings()

const boardRows = [...TIER_GRADES, '']
const draggedTankId = ref(null)
const suppressBoardClick = ref(false)

const tanksByGrade = computed(() => {
  const grouped = { S: [], A: [], B: [], C: [], D: [], F: [], '': [] }
  for (const tank of filteredTanks.value) {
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

function handleDropGrade(targetGrade) {
  if (!draggedTankId.value) return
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
