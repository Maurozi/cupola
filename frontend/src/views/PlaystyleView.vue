<template>
  <main class="relative z-10 flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-7 space-y-6">
    <section
      class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4"
    >
      <div>
        <h2 class="font-large-header text-xl font-semibold text-white tracking-tight">
          Commander playstyle calculator
        </h2>
        <p class="text-xs text-garage-muted mt-0.5">
          Diagnose combat archetypes, tactical traits, and Tier XI vehicle fits from service telemetry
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
          @keydown.enter="analyze(false)"
        />

        <button
          type="button"
          title="Pick a random commander to analyze"
          class="px-3 py-1.5 rounded-lg text-xs font-medium bg-[#0b0b0c] hover:bg-[#17171b] text-zinc-200 transition"
          @click="handleRandom"
        >
          🎲 Random
        </button>

        <button
          type="button"
          class="px-4 py-1.5 rounded-lg text-xs font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition"
          @click="analyze(false)"
        >
          Analyze Commander →
        </button>
      </div>
    </section>

    <LoadingSpinner
      v-if="isLoading"
      padding-class="py-10"
      text="Calculating combat archetype & DNA profile..."
    />

    <div
      v-else-if="!telemetry"
      class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-10 text-center space-y-2"
    >
      <h3 class="font-medium-header text-lg font-semibold text-white">
        Select a commander to diagnose playstyle
      </h3>
      <p class="text-xs text-garage-muted max-w-md mx-auto">
        Enter a commander nickname above or click <strong class="text-zinc-200">Random</strong> to evaluate
        combat role tendencies and Tier XI tank recommendations.
      </p>
    </div>

    <div v-else class="space-y-6">
      <PlaystyleArchetypeHero
        :metrics="telemetry.career"
        :primary="telemetry.playstyle.primary"
        :class-breakdown="telemetry.playstyle.classBreakdown"
      />
      <section class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <TacticalTraitsCard :traits="telemetry.playstyle.traits" />
        <CombatProfileFitsCard :primary="telemetry.playstyle.primary" />
      </section>
    </div>
  </main>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import PlaystyleArchetypeHero from '@/components/playstyle/PlaystyleArchetypeHero.vue'
import TacticalTraitsCard from '@/components/playstyle/TacticalTraitsCard.vue'
import CombatProfileFitsCard from '@/components/playstyle/CombatProfileFitsCard.vue'
import LoadingSpinner from '@/components/layout/LoadingSpinner.vue'
import { DEFAULT_WG_REALM, REALMS } from '@/constants/wot'
import { useApi } from '@/composables/useApi'
import { useGarage } from '@/composables/useGarage'
import { useToast } from '@/composables/useToast'

const api = useApi()
const { wgNickname, wgRealm } = useGarage()
const { showToast } = useToast()

const nicknameInput = ref('')
const realmInput = ref(DEFAULT_WG_REALM)
const isLoading = ref(false)
const telemetry = ref(null)

onMounted(() => {
  if (wgNickname.value && !nicknameInput.value) {
    nicknameInput.value = wgNickname.value
    realmInput.value = wgRealm.value || DEFAULT_WG_REALM
    analyze(true)
  }
})

async function analyze(silent = false) {
  const nick = nicknameInput.value.trim()
  if (!nick) {
    if (!silent) showToast('Enter a commander nickname to analyze playstyle')
    return
  }

  isLoading.value = true
  try {
    telemetry.value = await api.getCommanderTelemetry(realmInput.value, nick)
    if (!silent) {
      showToast(`Analyzed ${telemetry.value.career.nickname}'s playstyle`)
    }
  } catch (err) {
    telemetry.value = null
    if (!silent) showToast(err.message || 'Unable to analyze commander playstyle')
  } finally {
    isLoading.value = false
  }
}

async function handleRandom() {
  isLoading.value = true
  try {
    const { nickname } = await api.getRandomCommander(realmInput.value, nicknameInput.value.trim())
    nicknameInput.value = nickname
    await analyze(false)
  } catch (err) {
    isLoading.value = false
    showToast(err.message)
  }
}
</script>
