<template>
  <main class="relative z-10 flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-12 flex items-center justify-center">
    <div v-if="errorMsg" class="bg-garage-panel/90 backdrop-blur-md rounded-xl p-8 max-w-md w-full text-center space-y-4">
      <h2 class="font-large-header text-xl font-semibold text-white">Wargaming login failed</h2>
      <p class="text-xs text-red-400">{{ errorMsg }}</p>
      <router-link
        to="/garage"
        class="inline-block px-4 py-2 rounded-lg text-xs font-semibold bg-white hover:bg-zinc-200 text-[#0b0b0c] transition"
      >
        Back to Garage
      </router-link>
    </div>

    <LoadingSpinner v-else text="Completing Wargaming login and syncing your garage..." padding-class="py-12" />
  </main>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import LoadingSpinner from '@/components/layout/LoadingSpinner.vue'
import { DEFAULT_WG_REALM } from '@/constants/wot'
import { useAuth } from '@/composables/useAuth'
import { useGarage } from '@/composables/useGarage'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const router = useRouter()
const { saveAuthFromCallback } = useAuth()
const { syncPersonalGarage } = useGarage()
const { showToast } = useToast()

const errorMsg = ref('')

onMounted(async () => {
  const q = route.query
  if (q.status === 'error') {
    errorMsg.value = String(q.message || 'Authentication was cancelled or denied by Wargaming.')
    return
  }

  if (q.status !== 'ok' || !q.access_token || !q.nickname) {
    errorMsg.value = 'Missing Wargaming authentication parameters in callback.'
    return
  }

  const realm = String(q.realm || DEFAULT_WG_REALM)
  const saved = saveAuthFromCallback({
    access_token: String(q.access_token),
    account_id: String(q.account_id || ''),
    nickname: String(q.nickname),
    realm,
    expires_at: String(q.expires_at || '')
  })

  await syncPersonalGarage(saved.nickname, saved.realm, true)
  showToast(`Logged in as ${saved.nickname}`)
  router.replace('/garage')
})
</script>
