<template>
  <section
    class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4"
  >
    <div>
      <h2 class="font-large-header text-xl font-semibold text-white tracking-tight">Garage and tier list</h2>
      <p class="text-xs text-garage-muted mt-0.5">
        Load a commander's played vehicles or browse all Tankopedia vehicles to rank on an S–F scale
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <input
        v-model="nicknameInput"
        type="text"
        placeholder="Enter WoT nickname..."
        class="bg-[#0b0b0c] rounded-lg px-3 py-1.5 text-xs text-white placeholder-zinc-500 focus:outline-none w-48"
        @keydown.enter="handleLoadCommander"
      />

      <button
        type="button"
        class="px-4 py-1.5 rounded-lg text-xs font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition"
        @click="handleLoadCommander"
      >
        Load commander
      </button>

      <button
        type="button"
        class="px-3 py-1.5 rounded-lg text-xs font-medium bg-[#0b0b0c] hover:bg-[#17171b] text-zinc-300 transition"
        @click="handleAllTanks"
      >
        All tanks
      </button>
    </div>
  </section>
</template>

<script setup>
import { ref, watch } from 'vue'
import { DEFAULT_WG_REALM } from '@/constants/wot'
import { useGarage } from '@/composables/useGarage'

const { wgNickname, syncPersonalGarage, loadAllTanks } = useGarage()

const nicknameInput = ref(wgNickname.value)

watch(wgNickname, (val) => {
  nicknameInput.value = val
})

function handleLoadCommander() {
  syncPersonalGarage(nicknameInput.value, DEFAULT_WG_REALM, false)
}

function handleAllTanks() {
  nicknameInput.value = ''
  loadAllTanks()
}
</script>
