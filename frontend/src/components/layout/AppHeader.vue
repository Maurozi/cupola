<template>
  <header class="sticky top-0 z-30 bg-[#0b0b0c]">
    <div class="w-full px-4 sm:px-6 lg:px-8 min-h-12 py-1.5 flex items-center justify-between gap-3 flex-wrap">
      <div class="flex items-center gap-4 min-w-0">
        <router-link to="/garage" class="flex items-center gap-2 shrink-0">
          <svg class="w-5 h-5 text-white shrink-0" viewBox="0 0 100 100" fill="currentColor" aria-hidden="true">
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
          <span class="font-large-header text-base font-semibold text-white tracking-tight">
            Cupola
          </span>
        </router-link>

        <nav aria-label="Primary navigation" class="h-7 inline-flex items-center gap-0.5 rounded-lg bg-[#141417] p-0.5">
          <router-link
            v-for="tab in navTabs"
            :key="tab.to"
            :to="tab.to"
            :class="
              route.path === tab.to
                ? 'h-6 px-2.5 rounded-md text-[11px] font-semibold bg-white text-[#0b0b0c] transition inline-flex items-center'
                : 'h-6 px-2.5 rounded-md text-[11px] font-medium text-zinc-400 hover:text-white hover:bg-[#1c1c21] transition inline-flex items-center'
            "
          >
            {{ tab.label }}
          </router-link>
        </nav>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <template v-if="isAuthenticated">
          <span class="text-[11px] text-zinc-400">
            Logged in as <strong class="font-semibold text-white">{{ session.nickname }}</strong>
          </span>
          <button
            type="button"
            class="h-7 px-2.5 rounded-lg text-[11px] font-medium bg-[#141417] hover:bg-[#1c1c21] text-zinc-200 hover:text-white transition inline-flex items-center"
            @click="logout"
          >
            Log out
          </button>
        </template>

        <button
          v-else
          type="button"
          class="h-7 px-2.5 rounded-lg text-[11px] font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition inline-flex items-center"
          @click="loginWithWargaming('eu')"
        >
          Log in with Wargaming
        </button>
      </div>
    </div>
  </header>
</template>

<script setup>
import { useRoute } from 'vue-router'
import { useAuth } from '@/composables/useAuth'

const route = useRoute()
const { session, isAuthenticated, loginWithWargaming, logout } = useAuth()

const navTabs = [
  { to: '/garage', label: 'Grid view' },
  { to: '/tier-board', label: 'Tier board' },
  { to: '/calendar', label: 'Calendar' }
]
</script>
