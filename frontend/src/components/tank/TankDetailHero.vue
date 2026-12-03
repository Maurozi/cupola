<template>
  <section class="tank-detail-hero">
    <div class="tank-detail-hero-content p-5 sm:p-6 lg:p-0 lg:pt-1">
      <div class="flex flex-wrap items-center gap-2">
        <ClassIcon :type="tank.type" size-class="w-4 h-4" />
        <span class="text-xs font-semibold text-zinc-300">Tier {{ romanTier }}</span>
        <span class="text-[11px] px-2 py-0.5 rounded-md bg-white/10 text-zinc-300">
          {{ getCategoryLabel(tank.category) }}
        </span>
        <span class="text-[11px] px-2 py-0.5 rounded-md bg-white/10 text-zinc-400">
          {{ getClassLabelForType(tank.type) }}
        </span>
      </div>

      <div class="mt-4">
        <div class="flex items-center gap-2.5 sm:gap-3 min-w-0">
          <img
            v-if="flagUrl && !flagFailed"
            :src="flagUrl"
            :alt="nationMeta.label"
            :title="nationMeta.label"
            class="w-8 h-5 sm:w-9 sm:h-6 object-cover rounded-sm shrink-0 shadow-sm"
            @error="flagFailed = true"
          />
          <span
            v-else
            class="text-[11px] font-semibold px-2 py-0.5 rounded bg-white/10 text-zinc-300 shrink-0"
          >
            {{ nationMeta.short }}
          </span>
          <h2
            class="font-large-header text-2xl sm:text-3xl lg:text-4xl font-semibold text-white tracking-tight truncate"
            :title="fullName"
          >
            {{ fullName }}
          </h2>
        </div>

        <p class="text-sm text-zinc-400 mt-2 leading-relaxed max-w-lg">
          {{ descriptionText }}
        </p>
      </div>

      <div v-if="priceGold || priceCredit" class="mt-3 flex flex-wrap gap-2 text-xs text-zinc-300">
        <span v-if="priceGold" class="px-2.5 py-1 rounded-md bg-[#0b0b0c]">
          🪙 {{ Number(priceGold).toLocaleString() }} gold
        </span>
        <span v-if="priceCredit" class="px-2.5 py-1 rounded-md bg-[#0b0b0c]">
          💳 {{ Number(priceCredit).toLocaleString() }} credits
        </span>
      </div>

      <TierGradePicker class="mt-5" :tank-id="tank.id" />
    </div>

    <TankHeroRender
      :tank="tank"
      :encyclopedia="encyclopedia"
      :realm="realm"
      :alt="fullName"
    />
  </section>
</template>

<script setup>
import { computed, ref } from 'vue'
import ClassIcon from '@/components/layout/ClassIcon.vue'
import TierGradePicker from './TierGradePicker.vue'
import TankHeroRender from './TankHeroRender.vue'
import { getCategoryLabel, getClassLabelForType, NATIONS, TIER_ROMAN } from '@/constants/wot'
import { useMetaIcons } from '@/composables/useMetaIcons'

const props = defineProps({
  tank: { type: Object, required: true },
  encyclopedia: { type: Object, default: null },
  realm: { type: String, default: 'eu' }
})

const { getNationFlagUrl } = useMetaIcons()
const flagFailed = ref(false)

const romanTier = computed(() => TIER_ROMAN[props.tank.tier] || props.tank.tier)
const nationMeta = computed(
  () => NATIONS[props.tank.nation] || { label: props.tank.nation, short: (props.tank.nation || '').toUpperCase() }
)
const flagUrl = computed(() => getNationFlagUrl(props.tank.nation))
const fullName = computed(() => props.encyclopedia?.name || props.tank.name)
const priceGold = computed(() => props.encyclopedia?.price_gold || 0)
const priceCredit = computed(() => props.encyclopedia?.price_credit || 0)

const descriptionText = computed(() => {
  const raw = (props.encyclopedia?.description || '').replace(/<[^>]+>/g, '').trim()
  if (!raw) return nationMeta.value.label
  return raw.length > 220 ? `${raw.slice(0, 220)}…` : raw
})
</script>
