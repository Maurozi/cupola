<template>
  <header class="sticky top-0 z-30 bg-[#0b0b0c]/85 backdrop-blur-md">
    <div
      class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex flex-col md:flex-row md:items-center md:justify-between gap-4"
    >
      <div>
        <div class="flex items-center gap-2.5 flex-wrap">
          <router-link to="/garage" class="font-large-header text-xl sm:text-2xl font-semibold text-white tracking-tight">
            Cupola    
          </router-link>
        </div>
        <p class="text-xs text-garage-muted mt-1">
          A World of Tanks garage and statistics viewer
        </p>
      </div>

      <div class="flex items-center gap-2 flex-wrap">
        <div class="inline-flex rounded-lg bg-[#141417] p-0.5">
          <router-link
            v-for="tab in navTabs"
            :key="tab.to"
            :to="tab.to"
            :class="
              route.path === tab.to
                ? 'px-2.5 py-1 rounded-md text-xs font-semibold bg-white text-[#0b0b0c] transition'
                : 'px-2.5 py-1 rounded-md text-xs font-medium text-zinc-400 hover:text-white transition'
            "
          >
            {{ tab.label }}
          </router-link>
        </div>

        <button
          type="button"
          :disabled="isLoading"
          title="Sync vehicles from Wargaming API"
          class="px-3 py-1.5 rounded-lg text-xs font-medium bg-[#141417] hover:bg-[#1c1c21] text-zinc-200 transition flex items-center gap-1.5 disabled:opacity-60"
          @click="refreshCurrentRoster"
        >
          <svg
            class="w-3.5 h-3.5 text-zinc-400"
            :class="{ 'animate-spin': isLoading }"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
            />
          </svg>
          <span>Sync Roster</span>
        </button>

        <div v-if="isAuthenticated" class="inline-flex items-center gap-2 pl-1">
          <span
            class="px-2.5 py-1.5 rounded-lg text-xs font-medium bg-[#141417] text-emerald-400 flex items-center gap-1.5"
          >
            <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
            <span>{{ session.nickname }}</span>
          </span>
          <button
            type="button"
            class="px-2.5 py-1.5 rounded-lg text-xs font-medium bg-[#141417] hover:bg-[#1c1c21] text-zinc-300 transition"
            @click="logout"
          >
            Logout
          </button>
        </div>

        <button
          v-else
          type="button"
          class="px-3 py-1.5 rounded-lg text-xs font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition"
          @click="loginWithWargaming(wgRealm)"
        >
          Login with Wargaming
        </button>
      </div>
    </div>
  </header>
</template>

<script setup>
import { useRoute } from 'vue-router'
import { useAuth } from '@/composables/useAuth'
import { useGarage } from '@/composables/useGarage'

const route = useRoute()
const { isLoading, wgRealm, refreshCurrentRoster } = useGarage()
const { session, isAuthenticated, loginWithWargaming, logout } = useAuth()

const navTabs = [
  { to: '/garage', label: 'Grid View' },
  { to: '/tier-board', label: 'Tier Board' },
  { to: '/compare', label: 'Compare' },
  { to: '/playstyle', label: 'Playstyle' }
]
</script>
