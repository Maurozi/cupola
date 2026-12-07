<template>
  <header
    class="sticky top-0 z-30 relative"
    :class="
      isHoliday
        ? 'bg-[#0B111A]/85 backdrop-blur-md'
        : 'bg-[#0b0b0c]'
    "
  >
    <div class="w-full px-4 sm:px-6 lg:px-8 min-h-12 py-1.5 flex items-center justify-between gap-3 flex-wrap">
      <div class="flex items-center gap-4 min-w-0">
        <router-link to="/garage" class="flex items-center gap-2 shrink-0 group">
          <div class="relative shrink-0">
            <svg
              class="w-5 h-5"
              :class="isHoliday ? 'text-slate-50' : 'text-white'"
              viewBox="0 0 100 100"
              fill="currentColor"
              aria-hidden="true"
            >
              <circle cx="50" cy="50" r="14" />
              <path d="M60.83 48.09 L93.33 42.36 A44 44 0 0 1 93.33 57.64 L60.83 51.91 Z" />
              <path d="M70.48 64.34 L86.04 75.24 A44 44 0 0 1 75.24 86.04 L64.34 70.48 A25 25 0 0 0 70.48 64.34 Z" />
              <path d="M54.34 74.62 L57.64 93.33 A44 44 0 0 1 42.36 93.33 L45.66 74.62 A25 25 0 0 0 54.34 74.62 Z" />
              <path d="M35.66 70.48 L24.76 86.04 A44 44 0 0 1 13.96 75.24 L29.52 64.34 A25 25 0 0 0 35.66 70.48 Z" />
              <path d="M25.38 54.34 L6.67 57.64 A44 44 0 0 1 6.67 42.36 L25.38 45.66 A25 25 0 0 0 25.38 54.34 Z" />
              <path d="M29.52 35.66 L13.96 24.76 A44 44 0 0 1 24.76 13.96 L35.66 29.52 A25 25 0 0 0 29.52 35.66 Z" />
              <path d="M45.66 25.38 L42.36 6.67 A44 44 0 0 1 57.64 6.67 L54.34 25.38 A25 25 0 0 0 45.66 25.38 Z" />
              <path d="M64.34 29.52 L75.24 13.96 A44 44 0 0 1 86.04 24.76 L70.48 35.66 A25 25 0 0 0 64.34 29.52 Z" />
            </svg>
            <!-- Subtle Holly Accent Overlay -->
            <svg
              v-if="isHoliday"
              class="w-3.5 h-3.5 -top-1.5 -right-1.5 absolute drop-shadow-[0_1px_2px_rgba(0,0,0,0.8)]"
              viewBox="0 0 24 24"
              aria-hidden="true"
            >
              <path d="M12 11 C8 6, 3 7, 4 12 C7 13, 10 13, 12 11 Z" fill="#15803D" />
              <path d="M12 11 C16 6, 21 7, 20 12 C17 13, 14 13, 12 11 Z" fill="#16A34A" />
              <circle cx="11" cy="12" r="2" fill="#DC2626" />
              <circle cx="13.5" cy="12.5" r="1.8" fill="#EF4444" />
            </svg>
          </div>
          <span
            class="font-large-header text-base font-semibold tracking-tight flex items-center gap-1.5"
            :class="isHoliday ? 'text-slate-50' : 'text-white'"
          >
            <span>Cupola</span>
            <span
              v-if="isHoliday"
              class="hidden sm:inline-flex items-center px-1.5 py-0.5 rounded text-[9px] font-semibold uppercase tracking-wider bg-amber-400/15 text-amber-300"
            >
              Holiday Ops
            </span>
          </span>
        </router-link>

        <nav
          aria-label="Primary navigation"
          class="h-7 inline-flex items-center gap-0.5 rounded-lg p-0.5"
          :class="isHoliday ? 'bg-[#121C24]/90' : 'bg-[#141417]'"
        >
          <router-link
            v-for="tab in navTabs"
            :key="tab.to"
            :to="tab.to"
            :class="
              route.path === tab.to
                ? isHoliday
                  ? 'h-6 px-2.5 rounded-md text-[11px] font-semibold bg-red-600 text-white shadow-[0_0_12px_rgba(220,38,38,0.4)] transition inline-flex items-center'
                  : 'h-6 px-2.5 rounded-md text-[11px] font-semibold bg-white text-[#0b0b0c] transition inline-flex items-center'
                : isHoliday
                  ? 'h-6 px-2.5 rounded-md text-[11px] font-medium text-slate-400 hover:text-slate-50 hover:bg-slate-800/70 transition inline-flex items-center'
                  : 'h-6 px-2.5 rounded-md text-[11px] font-medium text-zinc-400 hover:text-white hover:bg-[#1c1c21] transition inline-flex items-center'
            "
          >
            {{ tab.label }}
          </router-link>
        </nav>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <button
          type="button"
          :aria-pressed="isHoliday"
          class="h-7 px-2.5 rounded-lg text-[11px] font-medium transition inline-flex items-center gap-1.5"
          :class="
            isHoliday
              ? 'bg-[#121C24]/90 text-amber-200 hover:bg-slate-800/80'
              : 'bg-[#141417] hover:bg-[#1c1c21] text-zinc-200 hover:text-white'
          "
          title="Switch between Holiday Ops and Original styling"
          @click="toggleTheme"
        >
          <span>Theme: {{ isHoliday ? 'Holiday' : 'Original' }}</span>
        </button>

        <button
          v-if="isHoliday"
          type="button"
          :aria-pressed="snowfallEnabled"
          class="h-7 px-2.5 rounded-lg text-[11px] font-medium transition inline-flex items-center gap-1.5"
          :class="
            snowfallEnabled
              ? 'bg-slate-900/75 text-sky-100 hover:bg-slate-800/80'
              : 'bg-[#121C24]/80 text-slate-400 hover:text-slate-200'
          "
          title="Toggle ambient snowfall"
          @click="toggleSnowfall"
        >
          <span aria-hidden="true" class="text-sky-300">*</span>
          <span>Snowfall: {{ snowfallEnabled ? 'On' : 'Off' }}</span>
        </button>

        <template v-if="isAuthenticated">
          <div
            v-if="isHoliday"
            class="h-7 px-2.5 rounded-lg bg-gradient-to-r from-amber-400/15 via-red-600/10 to-amber-400/15 inline-flex items-center gap-1.5"
            title="Authenticated via Wargaming OpenID"
          >
            <span class="w-1.5 h-1.5 rounded-full bg-amber-400 shadow-[0_0_6px_rgba(245,158,11,0.9)]" aria-hidden="true" />
            <span class="hidden md:inline text-[10px] font-semibold uppercase tracking-wider text-amber-300">
              Commander's Holiday Pass
            </span>
            <span class="hidden md:inline text-slate-500">·</span>
            <strong class="text-[11px] font-semibold text-slate-50">{{ session.nickname }}</strong>
          </div>
          <span v-else class="text-[11px] text-zinc-400">
            Logged in as <strong class="font-semibold text-white">{{ session.nickname }}</strong>
          </span>

          <button
            type="button"
            class="h-7 px-2.5 rounded-lg text-[11px] font-medium transition inline-flex items-center"
            :class="
              isHoliday
                ? 'bg-[#121C24] hover:bg-slate-800 text-slate-200 hover:text-white'
                : 'bg-[#141417] hover:bg-[#1c1c21] text-zinc-200 hover:text-white'
            "
            @click="logout"
          >
            Log out
          </button>
        </template>

        <button
          v-else
          type="button"
          class="h-7 px-3 rounded-lg text-[11px] font-semibold transition inline-flex items-center"
          :class="
            isHoliday
              ? 'bg-red-600 hover:bg-red-500 text-white shadow-[0_0_14px_rgba(220,38,38,0.35)]'
              : 'bg-white hover:bg-zinc-200 text-[#0b0b0c]'
          "
          @click="loginWithWargaming('eu')"
        >
          Log in with Wargaming
        </button>
      </div>
    </div>

    <!-- Subtle Festive String-Light / Candy-Cane Accent Line -->
    <div
      v-if="isHoliday"
      class="h-[2px] w-full bg-gradient-to-r from-red-600/70 via-amber-400/80 via-50% to-emerald-600/70 opacity-85"
      aria-hidden="true"
    />
  </header>
</template>

<script setup>
import { useRoute } from 'vue-router'
import { useAuth } from '@/composables/useAuth'
import { useSnowfall } from '@/composables/useSnowfall'
import { useTheme } from '@/composables/useTheme'

const route = useRoute()
const { session, isAuthenticated, loginWithWargaming, logout } = useAuth()
const { snowfallEnabled, toggleSnowfall } = useSnowfall()
const { isHoliday, toggleTheme } = useTheme()

const navTabs = [
  { to: '/garage', label: 'Grid view' },
  { to: '/tier-board', label: 'Tier board' },
  { to: '/calendar', label: 'Calendar' }
]
</script>
