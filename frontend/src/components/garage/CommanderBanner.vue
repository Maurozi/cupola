<template>
  <section v-if="commanderProfile" class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-5">
    <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
      <div class="flex items-center gap-3.5">
        <div class="min-w-[4.25rem] h-10 px-3 rounded-lg bg-[#17171b] flex items-center justify-center shrink-0">
          <span class="text-xs font-bold tracking-wider text-white">
            {{ commanderProfile.clanTag ? `[${commanderProfile.clanTag}]` : 'SOLO' }}
          </span>
        </div>
        <div>
          <div class="flex items-center gap-2">
            <h2 class="font-large-header text-xl font-semibold text-white tracking-tight">
              {{ commanderProfile.nickname }}
            </h2>
            <span class="text-[10px] px-1.5 py-0.5 rounded bg-[#17171b] text-zinc-400">
              {{ (commanderProfile.realm || 'EU').toUpperCase() }}
            </span>
          </div>
          <p class="text-xs text-garage-muted">
            {{
              commanderProfile.clanName
                ? `${commanderProfile.clanName} • Public Service Record`
                : 'Independent Commander • Public Service Record'
            }}
          </p>
        </div>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-5 gap-4 lg:gap-6">
        <div>
          <div class="text-[11px] text-garage-muted">WTR / rating</div>
          <div class="font-large-header text-lg font-semibold text-white">
            {{ Number(commanderProfile.globalRating || 0).toLocaleString() }}
          </div>
        </div>
        <div>
          <div class="text-[11px] text-garage-muted">Win rate</div>
          <div class="font-large-header text-lg font-semibold text-emerald-400">
            {{ Number(commanderProfile.winRate || 0).toFixed(2) }}%
          </div>
        </div>
        <div>
          <div class="text-[11px] text-garage-muted">Total battles</div>
          <div class="font-large-header text-lg font-semibold text-white">
            {{ Number(commanderProfile.battles || 0).toLocaleString() }}
          </div>
        </div>
        <div>
          <div class="text-[11px] text-garage-muted">Avg damage</div>
          <div class="font-large-header text-lg font-semibold text-zinc-200">
            {{ Number(commanderProfile.avgDamage || 0).toLocaleString() }}
          </div>
        </div>
        <div>
          <div class="text-[11px] text-garage-muted">Max XP / kills</div>
          <div class="font-large-header text-lg font-semibold text-zinc-300">
            {{ Number(commanderProfile.maxXp || 0).toLocaleString() }} / {{ commanderProfile.maxFrags || 0 }}
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { useGarage } from '@/composables/useGarage'

const { commanderProfile } = useGarage()
</script>
