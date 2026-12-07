<template>
  <button
    type="button"
    class="tank-card w-full text-left relative overflow-hidden p-4 flex flex-col justify-between gap-3 cursor-pointer transition duration-150 hover:scale-[1.02] focus:outline-none"
    :class="
      isHoliday
        ? [
            'focus-visible:ring-2 focus-visible:ring-amber-400/60',
            isPremium ? 'shadow-[0_0_20px_rgba(245,158,11,0.14)]' : ''
          ]
        : 'focus-visible:ring-2 focus-visible:ring-white/40'
    "
    :title="`View ${tank.name} details`"
    @click="$emit('open', tank)"
  >
    <!-- Subtle Frost / Snow Corner Accents -->
    <div
      v-if="isHoliday"
      class="absolute top-0 left-0 w-14 h-14 bg-gradient-to-br from-sky-100/15 via-sky-200/5 to-transparent pointer-events-none"
      aria-hidden="true"
    />
    <div
      v-if="isHoliday"
      class="absolute top-0 right-0 w-14 h-14 bg-gradient-to-bl from-sky-100/15 via-sky-200/5 to-transparent pointer-events-none"
      aria-hidden="true"
    />

    <!-- Subtle Gold Shimmer for Premium Vehicles -->
    <div
      v-if="isHoliday && isPremium"
      class="holiday-premium-shimmer absolute inset-y-0 w-20 bg-gradient-to-r from-transparent via-amber-300/10 to-transparent pointer-events-none"
      aria-hidden="true"
    />

    <div v-if="bgFlagUrl" class="absolute inset-0 pointer-events-none select-none overflow-hidden" aria-hidden="true">
      <img
        :src="bgFlagUrl"
        alt=""
        loading="lazy"
        class="w-full h-full object-cover opacity-[0.14] blur-sm scale-105"
      />
      <div
        class="absolute inset-0"
        :class="
          isHoliday
            ? 'bg-gradient-to-t from-[#0B111A] via-[#121C24]/75 to-[#121C24]/50'
            : 'bg-gradient-to-t from-[#111113] via-[#111113]/70 to-[#111113]/45'
        "
      ></div>
    </div>

    <div class="relative z-10 flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5 min-w-0">
        <ClassIcon :type="tank.type" />
        <span class="text-xs font-semibold tabular-nums" :class="isHoliday ? 'text-slate-100' : 'text-zinc-200'">
          Tier {{ romanTier }}
        </span>
        <span
          v-if="isHoliday && isPremium"
          class="px-1.5 py-0.5 rounded text-[9px] font-bold uppercase tracking-wider bg-amber-400/15 text-amber-300"
        >
          Prem
        </span>
      </div>
      <div class="flex items-center gap-1.5 shrink-0">
        <span
          v-if="inGarage"
          class="inline-flex items-center justify-center w-5 h-5 rounded text-white"
          :class="isHoliday ? 'bg-emerald-700/80' : ''"
          title="Currently in your Wargaming garage"
          aria-label="In garage"
        >
          <svg
            class="w-3.5 h-3.5"
            viewBox="0 0 24 24"
            fill="currentColor"
            aria-hidden="true"
          >
            <path d="M12 3.5L1.5 11l1.8 2.3L5 12v8.5h2.2V12h9.6v8.5H19V12l1.7 1.3L22.5 11 12 3.5z" />
            <rect x="8.2" y="13.1" width="7.6" height="1.9" />
            <rect x="8.2" y="15.8" width="7.6" height="1.9" />
            <rect x="8.2" y="18.5" width="7.6" height="2" />
          </svg>
        </span>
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
        <span v-if="tank.hp" class="text-[11px] text-slate-400 tabular-nums">{{ tank.hp.toLocaleString() }} HP</span>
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
      <span v-else class="text-xs font-mono text-slate-400">#{{ tank.tankId || tank.id }}</span>
    </div>

    <!-- Vehicle Title & Optional Commander Battle Stats (Original Rating Colors Preserved) -->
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

      <div v-if="typeof tank.battles === 'number'" class="mt-1.5 flex items-center gap-3 text-[11px] text-slate-400 tabular-nums">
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
      <p v-else class="text-[11px] text-slate-400 mt-0.5">{{ nationMeta.label }}</p>
    </div>
  </button>
</template>

<script setup>
import { computed, ref } from 'vue'
import ClassIcon from '@/components/layout/ClassIcon.vue'
import { MASTERY_BADGES, NATIONS, TIER_META, TIER_ROMAN } from '@/constants/wot'
import { useAuth } from '@/composables/useAuth'
import { useMetaIcons } from '@/composables/useMetaIcons'
import { useRatings } from '@/composables/useRatings'
import { useTheme } from '@/composables/useTheme'

const props = defineProps({
  tank: { type: Object, required: true }
})

defineEmits(['open'])

const { isInGarage } = useAuth()
const { getTankGrade } = useRatings()
const { getNationFlagUrl, getNationBgFlagUrl, getMasteryIconUrl } = useMetaIcons()
const { isHoliday } = useTheme()

const imgFailed = ref(false)
const flagFailed = ref(false)

const isPremium = computed(() => props.tank.category === 'PREMIUM' || Boolean(props.tank.isPremium))
const inGarage = computed(() => isInGarage(props.tank.id))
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
