<template>
  <article class="tank-card p-4 flex flex-col justify-between gap-3">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-1.5 min-w-0">
        <ClassIcon :type="tank.type" />
        <span class="text-xs font-semibold text-zinc-300">Tier {{ romanTier }}</span>
      </div>
      <div class="flex items-center gap-1.5 shrink-0">
        <span
          v-if="mastery"
          :title="mastery.title"
          :class="mastery.cls"
          class="text-[10px] font-semibold px-1.5 py-0.5 rounded"
        >
          {{ mastery.label }}
        </span>
        <span v-if="tank.hp" class="text-[11px] text-zinc-500">{{ tank.hp.toLocaleString() }} HP</span>
      </div>
    </div>

    <!-- Tank Render Image -->
    <div
      class="relative h-28 flex items-center justify-center my-0.5 cursor-pointer"
      title="View vehicle details"
      @click="$emit('open', tank)"
    >
      <img
        v-if="tank.image && !imgFailed"
        :src="tank.image"
        :alt="tank.name"
        loading="lazy"
        class="max-h-24 w-auto object-contain drop-shadow-[0_6px_14px_rgba(0,0,0,0.65)] transition-transform duration-200 hover:scale-105"
        @error="imgFailed = true"
      />
      <span v-else class="text-xs font-mono text-zinc-500">#{{ tank.tankId || tank.id }}</span>
    </div>

    <!-- Vehicle Title & Optional Commander Battle Stats -->
    <div>
      <div class="flex items-center gap-1.5 min-w-0">
        <img
          v-if="flagUrl && !flagFailed"
          :src="flagUrl"
          :alt="nationMeta.label"
          :title="nationMeta.label"
          class="w-4 h-3 object-cover rounded-sm shrink-0"
          @error="flagFailed = true"
        />
        <span
          v-else
          class="text-[10px] font-semibold px-1.5 py-0.5 rounded bg-[#0b0b0c] text-zinc-400 shrink-0"
        >
          {{ nationMeta.short }}
        </span>

        <h3
          class="text-sm font-semibold text-white truncate cursor-pointer hover:text-zinc-200 transition"
          :title="`${tank.name} — open details`"
          @click="$emit('open', tank)"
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
                : 'text-zinc-300'
          "
        >
          {{ Number(tank.winRate || 0).toFixed(1) }}% WR
        </span>
        <span>{{ (tank.avgDamage || 0).toLocaleString() }} DPG</span>
      </div>
      <p v-else class="text-[11px] text-zinc-500 mt-0.5">{{ nationMeta.label }}</p>
    </div>

    <!-- Tier list grade (read-only; rate on detail page) -->
    <div class="pt-1 flex items-center justify-between gap-2">
      <span
        v-if="grade"
        class="text-xs font-bold px-2 py-0.5 rounded-md"
        :class="tierMeta.activeBtnClass"
        :title="`${grade} Tier — ${tierMeta.word}`"
      >
        {{ grade }}
      </span>
      <span v-else class="text-[11px] text-zinc-500">Unranked</span>

      <span class="text-xs font-semibold truncate" :class="tierMeta.textClass">
        {{ tierMeta.word }}
      </span>
    </div>
  </article>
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
const { getNationFlagUrl } = useMetaIcons()

const imgFailed = ref(false)
const flagFailed = ref(false)

const grade = computed(() => getTankGrade(props.tank.id))
const tierMeta = computed(() => (grade.value ? TIER_META[grade.value] : TIER_META.NONE))
const romanTier = computed(() => TIER_ROMAN[props.tank.tier] || props.tank.tier)
const mastery = computed(() => (props.tank.markOfMastery ? MASTERY_BADGES[props.tank.markOfMastery] : null))
const nationMeta = computed(
  () => NATIONS[props.tank.nation] || { label: props.tank.nation, short: (props.tank.nation || '').toUpperCase() }
)
const flagUrl = computed(() => getNationFlagUrl(props.tank.nation))
</script>
