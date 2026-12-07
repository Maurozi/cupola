<template>
  <button
    type="button"
    class="tank-card w-full text-left relative overflow-hidden p-4 flex flex-col justify-between gap-3 cursor-pointer transition duration-150 hover:scale-[1.02] focus:outline-none focus-visible:ring-2 focus-visible:ring-white/40"
    :title="`View ${tank.name} details`"
    @click="$emit('open', tank)"
  >
    <div v-if="bgFlagUrl" class="absolute inset-0 pointer-events-none select-none overflow-hidden" aria-hidden="true">
      <img
        :src="bgFlagUrl"
        alt=""
        loading="lazy"
        class="w-full h-full object-cover opacity-[0.14] blur-sm scale-105"
      />
      <div class="absolute inset-0 bg-gradient-to-t from-[#111113] via-[#111113]/70 to-[#111113]/45"></div>
    </div>

    <div class="relative z-10 flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5 min-w-0">
        <ClassIcon :type="tank.type" />
        <span class="text-xs font-semibold text-zinc-200">Tier {{ romanTier }}</span>
      </div>
      <div class="flex items-center gap-1.5 shrink-0">
        <img
          v-if="mastery && masteryIconUrl"
          :src="masteryIconUrl"
          :alt="mastery.title"
          :title="mastery.title"
          class="h-5 w-auto object-contain shrink-0"
        />
        <span
          v-else-if="mastery"
          :title="mastery.title"
          :class="mastery.cls"
          class="text-[10px] font-semibold px-1.5 py-0.5 rounded"
        >
          {{ mastery.label }}
        </span>
        <span v-if="tank.hp" class="text-[11px] text-zinc-400">{{ tank.hp.toLocaleString() }} HP</span>
      </div>
    </div>

    <!-- Tank Render Image -->
    <div class="relative z-10 h-28 w-full flex items-center justify-center my-0.5">
      <img
        v-if="tank.image && !imgFailed"
        :src="tank.image"
        :alt="tank.name"
        loading="lazy"
        class="h-full max-w-full w-auto object-contain drop-shadow-[0_6px_14px_rgba(0,0,0,0.65)]"
        @error="imgFailed = true"
      />
      <span v-else class="text-xs font-mono text-zinc-400">#{{ tank.tankId || tank.id }}</span>
    </div>

    <!-- Vehicle Title & Optional Commander Battle Stats -->
    <div class="relative z-10">
      <div class="flex items-center gap-1.5 min-w-0">
        <img
          v-if="flagUrl && !flagFailed"
          :src="flagUrl"
          :alt="nationMeta.label"
          :title="nationMeta.label"
          class="h-3.5 w-auto object-contain rounded-sm shrink-0"
          @error="flagFailed = true"
        />
        <span
          v-else
          class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-[#0b0b0c] text-zinc-400 shrink-0"
        >
          {{ nationMeta.short }}
        </span>

        <h3
          class="text-sm font-semibold truncate"
          :class="tierMeta.textClass"
          :title="grade ? `${tank.name} (${grade} Tier — ${tierMeta.word})` : tank.name"
        >
          {{ tank.name }}
        </h3>
      </div>

      <div v-if="typeof tank.battles === 'number'" class="mt-1.5 flex items-center gap-3 text-[11px] text-zinc-400">
        <span>{{ tank.battles.toLocaleString() }} battles</span>
        <span
          :class="
            Number(tank.winRate || 0) >= 52
              ? 'text-emerald-400'
              : Number(tank.winRate || 0) < 48
                ? 'text-red-400'
                : 'text-zinc-200'
          "
        >
          {{ Number(tank.winRate || 0).toFixed(1) }}% WR
        </span>
        <span>{{ (tank.avgDamage || 0).toLocaleString() }} DPG</span>
      </div>
      <p v-else class="text-[11px] text-zinc-400 mt-0.5">{{ nationMeta.label }}</p>
    </div>
  </button>
</template>

<script setup>
import { computed, ref } from 'vue'
import ClassIcon from '@/components/layout/ClassIcon.vue'
import { MASTERY_BADGES, NATIONS, TIER_META, TIER_ROMAN } from '@/constants/wot'
import { useMetaIcons } from '@/composables/useMetaIcons'
import { useRatings } from '@/composables/useRatings'

const props = defineProps({
  tank: { type: Object, required: true }
})

defineEmits(['open'])

const { getTankGrade } = useRatings()
const { getNationFlagUrl, getNationBgFlagUrl, getMasteryIconUrl } = useMetaIcons()

const imgFailed = ref(false)
const flagFailed = ref(false)

const grade = computed(() => getTankGrade(props.tank.id))
const tierMeta = computed(() => (grade.value ? TIER_META[grade.value] : TIER_META.NONE))
const romanTier = computed(() => TIER_ROMAN[props.tank.tier] || props.tank.tier)
const mastery = computed(() => (props.tank.markOfMastery ? MASTERY_BADGES[props.tank.markOfMastery] : null))
const masteryIconUrl = computed(() => getMasteryIconUrl(props.tank.markOfMastery))
const nationMeta = computed(
  () => NATIONS[props.tank.nation] || { label: props.tank.nation, short: (props.tank.nation || '').toUpperCase() }
)
const flagUrl = computed(() => getNationFlagUrl(props.tank.nation))
const bgFlagUrl = computed(() => getNationBgFlagUrl(props.tank.nation))
</script>
