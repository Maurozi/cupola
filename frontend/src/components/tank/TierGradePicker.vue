<template>
  <div class="flex items-center gap-3 flex-wrap">
    <button
      v-for="g in TIER_GRADES"
      :key="g"
      type="button"
      :title="`${g} Tier — ${TIER_META[g].word}`"
      class="tier-btn w-8 h-8 rounded-md text-xs font-bold flex items-center justify-center"
      :class="
        grade === g
          ? TIER_META[g].activeBtnClass
          : 'bg-[#0b0b0c] hover:bg-[#1c1c21] text-zinc-400 hover:text-white'
      "
      @click="setTankGrade(tankId, g, true)"
    >
      {{ g }}
    </button>
    <span class="text-sm font-semibold" :class="tierMeta.textClass">{{ tierMeta.word }}</span>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { TIER_GRADES, TIER_META } from '@/constants/wot'
import { useRatings } from '@/composables/useRatings'

const props = defineProps({
  tankId: { type: String, required: true }
})

const { getTankGrade, setTankGrade } = useRatings()

const grade = computed(() => getTankGrade(props.tankId))
const tierMeta = computed(() => (grade.value ? TIER_META[grade.value] : TIER_META.NONE))
</script>
