<template>
  <div class="bg-[#0b0b0c] rounded-xl p-3.5 space-y-2">
    <div class="flex items-center justify-between">
      <span class="text-xs font-semibold" :class="accentClass">{{ label }}</span>
      <div class="flex items-center gap-2">
        <button
          type="button"
          :title="`Pick a random commander for ${label}`"
          class="text-[11px] text-zinc-400 hover:text-white transition"
          @click="$emit('random')"
        >
          🎲 Random
        </button>
        <span class="text-[11px] text-zinc-500">{{ tag || '—' }}</span>
      </div>
    </div>

    <div class="flex items-center gap-2">
      <select
        :value="realm"
        class="bg-[#141417] rounded-lg px-2.5 py-1.5 text-xs text-zinc-200 focus:outline-none"
        @change="$emit('update:realm', $event.target.value)"
      >
        <option v-for="r in REALMS" :key="r.value" :value="r.value">{{ r.label }}</option>
      </select>

      <input
        :value="nickname"
        type="text"
        :placeholder="`${label} nickname...`"
        class="flex-1 bg-[#141417] rounded-lg px-3 py-1.5 text-xs text-white placeholder-zinc-500 focus:outline-none"
        @input="$emit('update:nickname', $event.target.value)"
        @keydown.enter="$emit('submit')"
      />
    </div>
  </div>
</template>

<script setup>
import { REALMS } from '@/constants/wot'

defineProps({
  label: { type: String, required: true },
  accentClass: { type: String, default: 'text-red-400' },
  realm: { type: String, default: 'eu' },
  nickname: { type: String, default: '' },
  tag: { type: String, default: '' }
})

defineEmits(['update:realm', 'update:nickname', 'random', 'submit'])
</script>
