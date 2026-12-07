<template>
  <SnowfallOverlay />
  <AppHeader />
  <router-view />
  <ToastNotification />
</template>

<script setup>
import { onMounted, watch } from 'vue'
import AppHeader from '@/components/layout/AppHeader.vue'
import SnowfallOverlay from '@/components/layout/SnowfallOverlay.vue'
import ToastNotification from '@/components/layout/ToastNotification.vue'
import { loadSavedGarageSession, useGarage } from '@/composables/useGarage'
import { loadSavedAuthSession, useAuth } from '@/composables/useAuth'
import { useMetaIcons } from '@/composables/useMetaIcons'
import { loadSavedRatings } from '@/composables/useRatings'

const { fetchTankopediaVehicles, syncPersonalStats, clearPersonalStats } = useGarage()
const { session, isAuthenticated } = useAuth()
const { loadMetaIcons } = useMetaIcons()

watch(isAuthenticated, (loggedIn) => {
  if (loggedIn && session.value?.nickname) {
    syncPersonalStats(session.value.nickname, true)
  } else {
    clearPersonalStats()
  }
})

onMounted(() => {
  loadSavedAuthSession()
  loadSavedRatings()
  loadSavedGarageSession()
  loadMetaIcons('eu')

  fetchTankopediaVehicles(true)
  if (isAuthenticated.value && session.value?.nickname) {
    syncPersonalStats(session.value.nickname, true)
  } else {
    clearPersonalStats()
  }
})
</script>
