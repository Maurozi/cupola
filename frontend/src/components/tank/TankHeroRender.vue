<template>
  <div v-if="activeSrc" class="tank-detail-hero-visual">
    <div class="tank-detail-hero-visual-frame">
      <img
        ref="imgEl"
        :src="activeSrc"
        :alt="alt"
        crossorigin="anonymous"
        :class="{ 'tank-detail-hero-img-trimmed': isTrimmed }"
        @load="handleLoad"
        @error="handleError"
      />
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useApi } from '@/composables/useApi'
import {
  getCachedTrimmedHero,
  resolveTankRenderImages,
  trimHeroImageFromElement
} from '@/utils/trimHeroImage'

const props = defineProps({
  tank: { type: Object, required: true },
  encyclopedia: { type: Object, default: null },
  realm: { type: String, default: 'eu' },
  alt: { type: String, default: 'Vehicle render' }
})

const api = useApi()
const imgEl = ref(null)
const step = ref('hd')
const trimmedUrl = ref('')

const renders = computed(() => resolveTankRenderImages(props.tank, props.encyclopedia, props.realm))

const originalUrl = computed(() => {
  if (step.value === 'hd') return renders.value.hd || renders.value.fallback
  if (step.value === 'eu') return renders.value.hdEu || renders.value.fallback
  if (step.value === 'fallback') return renders.value.fallback
  return ''
})

const activeSrc = computed(() => {
  if (trimmedUrl.value) return trimmedUrl.value
  if (!originalUrl.value) return ''
  return api.buildRenderProxyUrl(originalUrl.value)
})

const isTrimmed = computed(() => Boolean(trimmedUrl.value))

watch(
  () => [props.tank?.id, props.encyclopedia?.tank_id],
  () => {
    step.value = 'hd'
    const cached = getCachedTrimmedHero(originalUrl.value)
    trimmedUrl.value = cached
  },
  { immediate: true }
)

async function handleLoad() {
  if (trimmedUrl.value || !imgEl.value || !originalUrl.value) return
  const result = await trimHeroImageFromElement(imgEl.value, originalUrl.value)
  if (result) {
    trimmedUrl.value = result
  }
}

function handleError() {
  trimmedUrl.value = ''
  if (step.value === 'hd' && renders.value.hdEu && renders.value.hdEu !== originalUrl.value) {
    step.value = 'eu'
    return
  }
  if (step.value !== 'fallback' && renders.value.fallback && renders.value.fallback !== originalUrl.value) {
    step.value = 'fallback'
    return
  }
  step.value = 'none'
}
</script>
