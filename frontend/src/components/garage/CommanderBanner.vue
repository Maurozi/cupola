<template>
  <section v-if="commanderProfile" class="bg-garage-panel rounded-xl p-3.5">
    <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <div class="min-w-[3.5rem] h-8 px-2.5 rounded-lg bg-[#17171b] flex items-center justify-center shrink-0">
          <span class="text-[11px] font-bold tracking-wider text-white">
            {{ commanderProfile.clanTag ? `[${commanderProfile.clanTag}]` : 'SOLO' }}
          </span>
        </div>
        <div>
          <h2 class="font-large-header text-base font-semibold text-white tracking-tight">
            {{ commanderProfile.nickname }}
          </h2>
          <p class="text-[11px] text-zinc-400">
            {{
              commanderProfile.clanName
                ? `${commanderProfile.clanName} • Public service record`
                : 'Independent commander • Public service record'
            }}
          </p>
        </div>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-5 gap-3 lg:gap-5">
        <div>
          <div class="text-[10px] text-zinc-400">WTR / rating</div>
          <div class="font-large-header text-sm font-semibold text-white">
            {{ Number(commanderProfile.globalRating || 0).toLocaleString() }}
          </div>
        </div>
        <div>
          <div class="text-[10px] text-zinc-400">Win rate</div>
          <div class="font-large-header text-sm font-semibold text-emerald-400">
            {{ Number(commanderProfile.winRate || 0).toFixed(2) }}%
          </div>
        </div>
        <div>
          <div class="text-[10px] text-zinc-400">Total battles</div>
          <div class="font-large-header text-sm font-semibold text-white">
            {{ Number(commanderProfile.battles || 0).toLocaleString() }}
          </div>
        </div>
        <div>
          <div class="text-[10px] text-zinc-400">Avg damage</div>
          <div class="font-large-header text-sm font-semibold text-white">
            {{ Number(commanderProfile.avgDamage || 0).toLocaleString() }}
          </div>
        </div>
        <div>
          <div class="text-[10px] text-zinc-400">Max XP / kills</div>
          <div class="font-large-header text-sm font-semibold text-white">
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
