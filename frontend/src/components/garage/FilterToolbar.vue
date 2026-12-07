<template>
  <section
    class="rounded-xl p-3.5 space-y-2.5"
    :class="
      isHoliday
        ? 'backdrop-blur-md bg-slate-900/75 shadow-[0_8px_30px_rgba(0,0,0,0.28)]'
        : 'bg-[#111113]'
    "
  >
    <!-- Top Row: Class Filter Pills + Search Box -->
    <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-2.5">
      <div class="flex flex-wrap items-center gap-1.5">
        <button
          v-for="cls in VEHICLE_CLASSES"
          :key="cls.key"
          type="button"
          class="h-7 px-2.5 rounded-lg text-[11px] transition inline-flex items-center gap-1.5"
          :class="
            filters.classType === cls.key
              ? isHoliday
                ? 'bg-red-600 text-white font-semibold shadow-[0_0_10px_rgba(220,38,38,0.35)]'
                : 'bg-white text-[#0b0b0c] font-semibold'
              : isHoliday
                ? 'bg-[#0B111A]/85 hover:bg-[#121C24] text-slate-200 hover:text-white font-medium'
                : 'bg-[#0b0b0c] hover:bg-[#17171b] text-zinc-200 hover:text-white font-medium'
          "
          @click="selectClass(cls.key)"
        >
          <ClassIcon
            v-if="cls.key !== 'ALL'"
            :type="cls.key"
            :color-class="
              filters.classType === cls.key
                ? isHoliday
                  ? 'text-amber-200'
                  : 'text-[#0b0b0c]'
                : 'text-[#DFD9B7]'
            "
          />
          <span>{{ cls.label }}</span>
        </button>
      </div>

      <div class="relative w-full lg:w-72">
        <svg
          class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
          :class="isHoliday ? 'text-slate-400' : 'text-zinc-400'"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
          />
        </svg>
        <input
          v-model="filters.search"
          type="text"
          placeholder="Search tanks..."
          class="w-full h-7 rounded-lg pl-8 pr-7 text-[11px] text-white focus:outline-none"
          :class="
            isHoliday
              ? 'bg-[#0B111A]/90 placeholder-slate-500 focus-visible:ring-2 focus-visible:ring-amber-400/50'
              : 'bg-[#0b0b0c] placeholder-zinc-500 focus-visible:ring-2 focus-visible:ring-white/40'
          "
        />
        <button
          v-if="filters.search"
          type="button"
          class="absolute right-2.5 top-1/2 -translate-y-1/2 text-zinc-400 hover:text-white text-xs"
          @click="filters.search = ''"
        >
          ✕
        </button>
      </div>
    </div>

    <!-- Bottom Row: Tier, Nation, Category, Tier Grade, Sort -->
    <div class="pt-1 flex flex-wrap items-center justify-between gap-2.5">
      <div class="flex flex-wrap items-center gap-2">
        <div class="flex items-center gap-1.5">
          <label for="tierFilter" class="text-[11px]" :class="isHoliday ? 'text-slate-400' : 'text-zinc-400'">Tier:</label>
          <select
            id="tierFilter"
            v-model="filters.tier"
            class="h-7 rounded-lg px-2.5 text-[11px] focus:outline-none"
            :class="
              isHoliday
                ? 'bg-[#0B111A]/90 text-slate-200 focus-visible:ring-2 focus-visible:ring-amber-400/50'
                : 'bg-[#0b0b0c] text-zinc-200'
            "
            @change="handleServerFilterChange"
          >
            <option value="ALL">All tiers</option>
            <option v-for="t in [11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1]" :key="t" :value="String(t)">
              Tier {{ TIER_ROMAN[t] }}
            </option>
          </select>
        </div>

        <div class="flex items-center gap-1.5">
          <label for="nationFilter" class="text-[11px]" :class="isHoliday ? 'text-slate-400' : 'text-zinc-400'">Nation:</label>
          <select
            id="nationFilter"
            v-model="filters.nation"
            class="h-7 rounded-lg px-2.5 text-[11px] focus:outline-none"
            :class="
              isHoliday
                ? 'bg-[#0B111A]/90 text-slate-200 focus-visible:ring-2 focus-visible:ring-amber-400/50'
                : 'bg-[#0b0b0c] text-zinc-200'
            "
            @change="handleServerFilterChange"
          >
            <option value="ALL">All nations</option>
            <option v-for="(info, key) in NATIONS" :key="key" :value="key">
              {{ info.label }}
            </option>
          </select>
        </div>

        <div class="flex items-center gap-1.5">
          <label for="statusFilter" class="text-[11px]" :class="isHoliday ? 'text-slate-400' : 'text-zinc-400'">Category:</label>
          <select
            id="statusFilter"
            v-model="filters.status"
            class="h-7 rounded-lg px-2.5 text-[11px] focus:outline-none"
            :class="
              isHoliday
                ? 'bg-[#0B111A]/90 text-slate-200 focus-visible:ring-2 focus-visible:ring-amber-400/50'
                : 'bg-[#0b0b0c] text-zinc-200'
            "
          >
            <option value="ALL">All categories</option>
            <option value="TECH_TREE">Tech tree</option>
            <option value="PREMIUM">Premium tanks</option>
          </select>
        </div>

        <div class="flex items-center gap-1.5">
          <label for="ratingFilter" class="text-[11px]" :class="isHoliday ? 'text-slate-400' : 'text-zinc-400'">Grade:</label>
          <select
            id="ratingFilter"
            v-model="filters.rating"
            class="h-7 rounded-lg px-2.5 text-[11px] focus:outline-none"
            :class="
              isHoliday
                ? 'bg-[#0B111A]/90 text-slate-200 focus-visible:ring-2 focus-visible:ring-amber-400/50'
                : 'bg-[#0b0b0c] text-zinc-200'
            "
          >
            <option value="ALL">All vehicles</option>
            <option value="RATED">Ranked only</option>
            <option value="UNRATED">Unranked only</option>
            <option v-for="g in TIER_GRADES" :key="g" :value="g">
              {{ g }} Tier ({{ TIER_META[g].word }})
            </option>
          </select>
        </div>

        <button
          v-if="isAuthenticated"
          type="button"
          role="switch"
          :aria-checked="filters.inGarageOnly"
          class="h-7 px-2.5 rounded-lg text-[11px] transition inline-flex items-center gap-2 focus:outline-none"
          :class="
            filters.inGarageOnly
              ? isHoliday
                ? 'bg-emerald-700/90 text-emerald-50 font-semibold shadow-[0_0_12px_rgba(21,128,61,0.4)] focus-visible:ring-2 focus-visible:ring-amber-400/50'
                : 'bg-white text-[#0b0b0c] font-semibold focus-visible:ring-2 focus-visible:ring-white/40'
              : isHoliday
                ? 'bg-[#0B111A]/85 hover:bg-[#121C24] text-slate-200 hover:text-white font-medium focus-visible:ring-2 focus-visible:ring-amber-400/50'
                : 'bg-[#0b0b0c] hover:bg-[#17171b] text-zinc-200 hover:text-white font-medium focus-visible:ring-2 focus-visible:ring-white/40'
          "
          @click="toggleInGarageOnly"
        >
          <span
            class="w-6 h-3.5 rounded-full relative transition-colors shrink-0"
            :class="
              filters.inGarageOnly
                ? isHoliday
                  ? 'bg-amber-400/25'
                  : 'bg-[#0b0b0c]/20'
                : isHoliday
                  ? 'bg-slate-800'
                  : 'bg-zinc-700'
            "
          >
            <span
              class="absolute top-0.5 w-2.5 h-2.5 rounded-full transition-all"
              :class="
                filters.inGarageOnly
                  ? isHoliday
                    ? 'left-3 bg-amber-300'
                    : 'left-3 bg-[#0b0b0c]'
                  : isHoliday
                    ? 'left-0.5 bg-slate-300'
                    : 'left-0.5 bg-zinc-300'
              "
            />
          </span>
          <span>In my garage</span>
        </button>
      </div>

      <div class="flex items-center gap-2.5 ml-auto">
        <button
          v-if="hasActiveFilters"
          type="button"
          class="h-7 px-2.5 rounded-lg text-[11px] font-medium transition inline-flex items-center"
          :class="
            isHoliday
              ? 'bg-red-600/20 hover:bg-red-600/30 text-red-200 hover:text-white'
              : 'bg-[#0b0b0c] hover:bg-[#17171b] text-zinc-200 hover:text-white'
          "
          @click="resetAllFilters"
        >
          Clear filters
        </button>
        <span class="text-[11px] tabular-nums" :class="isHoliday ? 'text-slate-400' : 'text-zinc-400'">
          Showing {{ filteredTanks.length }} {{ filteredTanks.length === 1 ? 'tank' : 'tanks' }}
        </span>
        <div class="flex items-center gap-1.5">
          <label for="sortSelect" class="text-[11px]" :class="isHoliday ? 'text-slate-400' : 'text-zinc-400'">Sort:</label>
          <select
            id="sortSelect"
            v-model="filters.sort"
            class="h-7 rounded-lg px-2.5 text-[11px] focus:outline-none"
            :class="
              isHoliday
                ? 'bg-[#0B111A]/90 text-slate-200 focus-visible:ring-2 focus-visible:ring-amber-400/50'
                : 'bg-[#0b0b0c] text-zinc-200'
            "
          >
            <option value="rating_desc">Highest tier first (S → F)</option>
            <option value="rating_asc">Lowest tier first (F → S)</option>
            <option value="tier_desc">Vehicle tier (X → I)</option>
            <option value="battles_desc">Most battles played</option>
            <option value="winrate_desc">Win rate (high → low)</option>
            <option value="dpg_desc">Avg damage (high → low)</option>
            <option value="name_asc">Name (A → Z)</option>
            <option value="hp_desc">Hit points (high → low)</option>
          </select>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import ClassIcon from '@/components/layout/ClassIcon.vue'
import { NATIONS, TIER_GRADES, TIER_META, TIER_ROMAN, VEHICLE_CLASSES } from '@/constants/wot'
import { useAuth } from '@/composables/useAuth'
import { useGarage } from '@/composables/useGarage'
import { useTheme } from '@/composables/useTheme'

const { isAuthenticated, ensureGarageTanksLoaded } = useAuth()
const { filters, filteredTanks, resetAllFilters } = useGarage()
const { isHoliday } = useTheme()

const hasActiveFilters = computed(
  () =>
    filters.classType !== 'ALL' ||
    filters.tier !== 'ALL' ||
    filters.nation !== 'ALL' ||
    filters.status !== 'ALL' ||
    filters.rating !== 'ALL' ||
    (isAuthenticated.value && filters.inGarageOnly) ||
    Boolean(filters.search && filters.search.trim())
)

function selectClass(classKey) {
  filters.classType = classKey
}

function toggleInGarageOnly() {
  ensureGarageTanksLoaded()
  filters.inGarageOnly = !filters.inGarageOnly
}

function handleServerFilterChange() {}
</script>
