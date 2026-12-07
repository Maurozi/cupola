<template>
  <div
    class="flex items-center gap-2.5 flex-wrap"
    :title="!canRate ? disabledHint : undefined"
  >
    <button
      v-for="g in TIER_GRADES"
      :key="g"
      type="button"
      :disabled="!canRate"
      :title="canRate ? `${g} Tier — ${TIER_META[g].word}` : disabledHint"
      class="tier-btn w-10 h-10 rounded-lg text-sm font-bold flex items-center justify-center focus:outline-none focus-visible:ring-2 focus-visible:ring-white/40 disabled:opacity-40 disabled:cursor-not-allowed disabled:transform-none"
      :class="
        grade === g
          ? TIER_META[g].activeBtnClass
          : 'bg-[#0b0b0c] hover:bg-[#1c1c21] text-zinc-200 hover:text-white'
      "
      @click="onSelectGrade(g)"
    >
      {{ g }}
    </button>
    <span v-if="grade" class="text-base font-semibold ml-1" :class="tierMeta.textClass">{{ tierMeta.word }}</span>
  </div>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { TIER_GRADES, TIER_META } from '@/constants/wot'
import { useAuth } from '@/composables/useAuth'
import { useGarage } from '@/composables/useGarage'
import { useRatings } from '@/composables/useRatings'

const props = defineProps({
  tankId: { type: String, required: true }
})

const { session, isAuthenticated, ownsTank, ensureOwnedTanksLoaded } = useAuth()
const { wgNickname, findTankById } = useGarage()
const { getTankGrade, setTankGrade } = useRatings()

onMounted(ensureOwnedTanksLoaded)

const grade = computed(() => getTankGrade(props.tankId))
const tierMeta = computed(() => (grade.value ? TIER_META[grade.value] : TIER_META.NONE))
const playedInLoadedRoster = computed(() => {
  if (!isAuthenticated.value || !session.value?.nickname || !wgNickname.value) return false
  if (session.value.nickname.toLowerCase() !== wgNickname.value.toLowerCase()) return false
  const t = findTankById(props.tankId)
  return Boolean(t && typeof t.battles === 'number' && t.battles >= 1)
})
const canRate = computed(() => isAuthenticated.value && (ownsTank(props.tankId) || playedInLoadedRoster.value))
const disabledHint = computed(() =>
  isAuthenticated.value
    ? 'Play at least 1 battle in this vehicle to rate it'
    : 'Log in with Wargaming to rate vehicles you have played'
)

function onSelectGrade(g) {
  if (!canRate.value) return
  setTankGrade(props.tankId, g, true)
}
</script>
