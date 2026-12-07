<template>
  <div
    class="rounded-xl overflow-hidden flex flex-col sm:flex-row"
    :class="
      isHoliday
        ? 'backdrop-blur-md bg-slate-900/75 shadow-[0_6px_24px_rgba(0,0,0,0.25)]'
        : 'bg-[#111113]'
    "
  >
    <!-- Original Rating Colors Preserved + Subtle Frost Corner -->
    <div
      class="relative sm:w-28 shrink-0 px-4 py-3 flex sm:flex-col items-center justify-center gap-1"
      :class="meta.rowBadgeClass"
    >
      <span
        v-if="isHoliday"
        class="absolute top-0 left-0 w-7 h-7 bg-gradient-to-br from-white/20 to-transparent pointer-events-none"
        aria-hidden="true"
      />
      <span
        v-if="isHoliday"
        class="absolute top-1.5 right-1.5 w-1.5 h-1.5 rounded-full bg-amber-300/60 pointer-events-none"
        aria-hidden="true"
      />
      <span class="relative text-lg font-bold leading-none">{{ gradeKey || '—' }}</span>
      <span v-if="gradeKey" class="relative text-[11px] font-semibold opacity-85">{{ meta.word }}</span>
    </div>

    <div
      class="tier-row-dropzone flex-1 p-3 flex flex-wrap items-center gap-2 min-h-[68px] transition-all"
      :class="{
        'drag-over': isDragOver,
        'ring-2 ring-inset ring-amber-400/70 bg-amber-500/10': isHoliday && isDragOver
      }"
      @dragover.prevent="isDragOver = true"
      @dragleave="isDragOver = false"
      @drop.prevent="onDrop"
    >
      <template v-if="tanks.length > 0">
        <button
          v-for="t in tanks"
          :key="t.id"
          type="button"
          draggable="true"
          :title="`${t.name} (Tier ${TIER_ROMAN[t.tier] || t.tier}) — click for details`"
          class="relative cursor-grab active:cursor-grabbing rounded-lg p-1 flex flex-col sm:flex-row items-center justify-center gap-1 transition focus:outline-none"
          :class="
            isHoliday
              ? 'bg-[#0B111A]/60 hover:bg-[#0B111A]/90 focus-visible:ring-2 focus-visible:ring-amber-400/60'
              : 'focus-visible:ring-2 focus-visible:ring-white/40'
          "
          @dragstart="$emit('drag-start', t.id)"
          @click="$emit('open', t)"
        >
          <img
            v-if="t.image && !failedImgs[t.id]"
            :src="t.image"
            :alt="t.name"
            class="w-16 h-10 object-contain shrink-0"
            @error="failedImgs[t.id] = true"
          />
          <span v-else class="px-1.5 py-2 text-[11px] font-mono text-slate-400">#{{ t.tankId || t.id }}</span>
          <span class="sm:hidden text-[10px] text-slate-200 max-w-[72px] truncate">{{ t.name }}</span>
        </button>
      </template>

      <span v-else class="text-xs text-slate-500 py-2">Drop vehicles here or rate from a vehicle page</span>
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { TIER_META, TIER_ROMAN } from '@/constants/wot'
import { useTheme } from '@/composables/useTheme'

const { isHoliday } = useTheme()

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
