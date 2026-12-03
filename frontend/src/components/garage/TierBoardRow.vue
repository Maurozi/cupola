<template>
  <div class="bg-garage-panel/90 backdrop-blur-md rounded-xl overflow-hidden flex flex-col sm:flex-row">
    <div
      class="sm:w-28 shrink-0 px-4 py-3 flex sm:flex-col items-center justify-center gap-1"
      :class="meta.rowBadgeClass"
    >
      <span class="text-lg font-bold leading-none">{{ gradeKey || '—' }}</span>
      <span class="text-[11px] font-semibold opacity-85">{{ meta.word }}</span>
    </div>

    <div
      class="tier-row-dropzone flex-1 p-3 flex flex-wrap items-center gap-2 min-h-[68px] transition-colors"
      :class="{ 'drag-over': isDragOver }"
      @dragover.prevent="isDragOver = true"
      @dragleave="isDragOver = false"
      @drop.prevent="onDrop"
    >
      <template v-if="tanks.length > 0">
        <div
          v-for="t in tanks"
          :key="t.id"
          draggable="true"
          :title="`${t.name} (Tier ${TIER_ROMAN[t.tier] || t.tier}) — click for details`"
          class="group relative cursor-grab active:cursor-grabbing bg-[#141417] hover:bg-[#1c1c21] rounded-lg p-1.5 flex items-center justify-center transition"
          @dragstart="$emit('drag-start', t.id)"
          @click="$emit('open', t)"
        >
          <img
            v-if="t.image && !failedImgs[t.id]"
            :src="t.image"
            :alt="t.name"
            class="w-16 h-10 object-contain shrink-0 transition-transform duration-150 group-hover:scale-105"
            @error="failedImgs[t.id] = true"
          />
          <span v-else class="px-1.5 py-2 text-[11px] font-mono text-zinc-500">#{{ t.tankId || t.id }}</span>

          <div
            class="pointer-events-none opacity-0 group-hover:opacity-100 transition-opacity duration-150 absolute -top-8 left-1/2 -translate-x-1/2 z-20 whitespace-nowrap bg-[#0b0b0c]/95 text-white text-[11px] font-medium px-2.5 py-1 rounded-md shadow-lg"
          >
            {{ t.name }} <span class="text-zinc-400">• {{ TIER_ROMAN[t.tier] || t.tier }}</span>
          </div>
        </div>
      </template>

      <span v-else class="text-xs text-zinc-600 py-2">Drop vehicles here</span>
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { TIER_META, TIER_ROMAN } from '@/constants/wot'

const props = defineProps({
  gradeKey: { type: String, default: '' },
  tanks: { type: Array, default: () => [] }
})

const emit = defineEmits(['drag-start', 'drop-grade', 'open'])

const isDragOver = ref(false)
const failedImgs = reactive({})

const meta = computed(() => (props.gradeKey ? TIER_META[props.gradeKey] : TIER_META.NONE))

function onDrop() {
  isDragOver.value = false
  emit('drop-grade', props.gradeKey)
}
</script>
