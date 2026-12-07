<template>
  <section class="tank-detail-hero relative overflow-hidden bg-garage-panel rounded-xl p-5 sm:p-6">
    <div v-if="bgFlagUrl" class="absolute inset-0 pointer-events-none select-none overflow-hidden" aria-hidden="true">
      <img
        :src="bgFlagUrl"
        alt=""
        class="w-full h-full object-cover opacity-[0.14] blur-md scale-105"
      />
      <div class="absolute inset-0 bg-gradient-to-r from-[#111113]/90 via-[#111113]/65 to-[#111113]/85"></div>
    </div>

    <div class="tank-detail-hero-content relative z-10">
      <div>
        <div class="flex flex-wrap items-center gap-2">
        <ClassIcon :type="tank.type" size-class="w-4 h-4" />
        <span class="text-xs font-semibold text-zinc-200">Tier {{ romanTier }}</span>
        <span class="text-[11px] px-2 py-0.5 rounded-md bg-white/10 text-zinc-200">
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
            class="h-5 sm:h-6 w-auto object-contain rounded-sm shrink-0 shadow-sm"
            @error="flagFailed = true"
          />
          <span
            v-else
            class="text-[11px] font-semibold px-2 py-0.5 rounded bg-white/10 text-zinc-200 shrink-0"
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
          <button
            v-if="isTruncatable"
            type="button"
            class="inline ml-1 text-zinc-200 hover:text-white font-medium hover:underline underline-offset-2 focus:outline-none focus-visible:ring-2 focus-visible:ring-white/40 rounded"
            @click="isDescriptionExpanded = !isDescriptionExpanded"
          >
            {{ isDescriptionExpanded ? 'Show less' : 'More' }}
          </button>
        </p>
      </div>

      <div v-if="priceGold || priceCredit" class="mt-3 flex flex-wrap gap-2 text-xs text-zinc-200">
        <span v-if="priceGold" class="px-2.5 py-1 rounded-md bg-[#0b0b0c]">
          🪙 {{ Number(priceGold).toLocaleString() }} gold
        </span>
        <span v-if="priceCredit" class="px-2.5 py-1 rounded-md bg-[#0b0b0c] inline-flex items-center gap-1.5">
          <svg xmlns="http://www.w3.org/2000/svg" width="17" height="14" viewBox="0 0 17 14" class="w-4 h-3.5 shrink-0" aria-hidden="true">
            <path fill="#CED9D9" d="M16.883 1.996a.772.772 0 00.075-.328C16.958.744 15.211 0 13.057 0 10.9 0 9.154.75 9.154 1.668c0 .112.026.222.076.327a.776.776 0 00-.076.33C9.154 3.25 10.902 4 13.057 4c2.154 0 3.901-.75 3.901-1.675a.776.776 0 00-.075-.329zm.007 3.926c.058.12.088.246.088.375a.853.853 0 01-.075.347c.05.112.075.228.075.347 0 .976-1.746 1.768-3.901 1.768s-3.902-.792-3.902-1.768c0-.12.026-.236.075-.348a.845.845 0 01-.075-.346c0-.128.03-.252.088-.373.38.813 1.944 1.42 3.814 1.42s3.433-.613 3.813-1.422zm0-2.282c.058.12.088.246.088.375a.853.853 0 01-.075.346c.05.112.075.228.075.347 0 .976-1.746 1.769-3.901 1.769s-3.902-.793-3.902-1.769c0-.119.026-.235.075-.348a.845.845 0 01-.075-.345.85.85 0 01.088-.373c.38.812 1.944 1.42 3.814 1.42s3.433-.613 3.813-1.422zm.026 4.6a.863.863 0 01.085.37.86.86 0 01-.078.353.86.86 0 01.078.354c0 .976-1.747 1.768-3.901 1.768-2.155 0-3.903-.792-3.903-1.768a.86.86 0 01.079-.354.859.859 0 01-.079-.354c0-.126.03-.249.085-.367.373.817 1.94 1.428 3.818 1.428 1.875 0 3.442-.616 3.816-1.43zm0 2.255a.873.873 0 01-.021.696.863.863 0 01.084.368c0 .977-1.746 1.769-3.901 1.769s-3.902-.792-3.902-1.769c0-.126.029-.249.084-.367a.881.881 0 01-.023-.697c.329.808 1.923 1.418 3.841 1.418 1.916 0 3.51-.615 3.839-1.418zm-8.997-3.87a.772.772 0 00.076-.328c0-.924-1.747-1.668-3.902-1.668-2.155 0-3.902.75-3.902 1.668 0 .112.026.222.076.327a.776.776 0 00-.076.33c0 .924 1.747 1.675 3.902 1.675 2.155 0 3.902-.75 3.902-1.675a.776.776 0 00-.076-.329zm-.003 1.616A.863.863 0 018 8.609a.86.86 0 01-.078.354.86.86 0 01.078.354c0 .976-1.747 1.768-3.901 1.768-2.155 0-3.903-.792-3.903-1.768a.86.86 0 01.079-.354.859.859 0 01-.079-.354c0-.126.03-.249.085-.367.373.817 1.94 1.428 3.818 1.428 1.875 0 3.442-.616 3.816-1.43zm0 2.254a.873.873 0 01-.021.696.863.863 0 01.084.368c0 .977-1.746 1.769-3.901 1.769S.175 12.536.175 11.559c0-.126.029-.249.084-.367a.881.881 0 01-.023-.697c.329.808 1.923 1.418 3.841 1.418 1.916 0 3.51-.615 3.839-1.418z"/>
          </svg>
          <span>{{ Number(priceCredit).toLocaleString() }} credits</span>
        </span>
        </div>
      </div>

      <TierGradePicker class="pt-6" :tank-id="tank.id" />
    </div>

    <TankHeroRender
      class="relative z-10"
      :tank="tank"
      :encyclopedia="encyclopedia"
      :realm="realm"
      :alt="fullName"
    />
  </section>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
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

const { getNationFlagUrl, getNationBgFlagUrl } = useMetaIcons()
const flagFailed = ref(false)
const isDescriptionExpanded = ref(false)

watch(
  () => props.tank?.id,
  () => {
    isDescriptionExpanded.value = false
  }
)

const romanTier = computed(() => TIER_ROMAN[props.tank.tier] || props.tank.tier)
const nationMeta = computed(
  () => NATIONS[props.tank.nation] || { label: props.tank.nation, short: (props.tank.nation || '').toUpperCase() }
)
const flagUrl = computed(() => getNationFlagUrl(props.tank.nation))
const bgFlagUrl = computed(() => getNationBgFlagUrl(props.tank.nation))
const fullName = computed(() => props.encyclopedia?.name || props.tank.name)
const priceGold = computed(() => props.encyclopedia?.price_gold || 0)
const priceCredit = computed(() => props.encyclopedia?.price_credit || 0)

const rawDescription = computed(() => {
  const raw = (props.encyclopedia?.description || '').replace(/<[^>]+>/g, '').trim()
  return raw || nationMeta.value.label
})

const isTruncatable = computed(() => rawDescription.value.length > 220)

const descriptionText = computed(() => {
  if (!isTruncatable.value || isDescriptionExpanded.value) {
    return rawDescription.value
  }
  return `${rawDescription.value.slice(0, 220)}…`
})
</script>
