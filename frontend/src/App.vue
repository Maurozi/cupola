<template>
  <AppHeader />
  <router-view />
  <ToastNotification />
</template>

<script setup>
import { onMounted } from 'vue'
import AppHeader from '@/components/layout/AppHeader.vue'
import ToastNotification from '@/components/layout/ToastNotification.vue'
import { loadSavedGarageSession, useGarage } from '@/composables/useGarage'
import { useMetaIcons } from '@/composables/useMetaIcons'
import { loadSavedRatings } from '@/composables/useRatings'

const { wgNickname, wgRealm, lastSyncedAt, syncPersonalGarage, fetchTankopediaVehicles } = useGarage()
const { loadMetaIcons } = useMetaIcons()

onMounted(() => {
  loadSavedRatings()
  loadSavedGarageSession()
  loadMetaIcons(wgRealm.value)

  const cacheAgeMs = lastSyncedAt.value ? Date.now() - lastSyncedAt.value : Infinity
  if (wgNickname.value) {
    if (cacheAgeMs > 12 * 60 * 60 * 1000) {
      syncPersonalGarage(wgNickname.value, wgRealm.value, true)
    }
  } else {
    fetchTankopediaVehicles(true)
  }
})
</script>
