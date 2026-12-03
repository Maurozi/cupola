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
      <select
        v-model="realmInput"
        class="bg-[#0b0b0c] rounded-lg px-2.5 py-1.5 text-xs text-zinc-200 focus:outline-none"
      >
        <option v-for="r in REALMS" :key="r.value" :value="r.value">{{ r.label }}</option>
      </select>

      <input
        v-model="nicknameInput"
        type="text"
        placeholder="Enter WoT Nickname..."
        class="bg-[#0b0b0c] rounded-lg px-3 py-1.5 text-xs text-white placeholder-zinc-500 focus:outline-none w-48"
        @keydown.enter="handleLoadCommander"
      />

      <button
        type="button"
        title="Pick a random real commander"
        class="px-3 py-1.5 rounded-lg text-xs font-medium bg-[#0b0b0c] hover:bg-[#17171b] text-zinc-200 transition"
        @click="handleRandom"
      >
        🎲 Random
      </button>

      <button
        type="button"
        class="px-4 py-1.5 rounded-lg text-xs font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition"
        @click="handleLoadCommander"
      >
        Load Commander
      </button>

      <button
        type="button"
        class="px-3 py-1.5 rounded-lg text-xs font-medium bg-[#0b0b0c] hover:bg-[#17171b] text-zinc-300 transition"
        @click="handleAllTanks"
      >
        All Tanks
      </button>
    </div>
  </section>
</template>

<script setup>
import { ref, watch } from 'vue'
import { REALMS } from '@/constants/wot'
import { useGarage } from '@/composables/useGarage'

const { wgNickname, wgRealm, syncPersonalGarage, loadRandomCommander, loadAllTanks } = useGarage()

const nicknameInput = ref(wgNickname.value)
const realmInput = ref(wgRealm.value)

watch(wgNickname, (val) => {
  nicknameInput.value = val
})
watch(wgRealm, (val) => {
  realmInput.value = val
})

function handleLoadCommander() {
  syncPersonalGarage(nicknameInput.value, realmInput.value, false)
}

async function handleRandom() {
  const picked = await loadRandomCommander(realmInput.value)
  if (picked) nicknameInput.value = picked
}

function handleAllTanks() {
  nicknameInput.value = ''
  loadAllTanks()
}
</script>
