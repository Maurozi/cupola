import { computed, ref } from 'vue'
import { DEFAULT_WG_REALM } from '@/constants/wot'
import { useApi } from './useApi'
import { useToast } from './useToast'

const AUTH_STORAGE_KEY = 'wot_garage_rater_auth_v1'

const session = ref(null)

function persistSession(val) {
  try {
    if (val) {
      localStorage.setItem(AUTH_STORAGE_KEY, JSON.stringify(val))
    } else {
      localStorage.removeItem(AUTH_STORAGE_KEY)
    }
  } catch {
    // Ignore storage errors
  }
}

export function loadSavedAuthSession() {
  try {
    const raw = localStorage.getItem(AUTH_STORAGE_KEY)
    if (!raw) return
    const parsed = JSON.parse(raw)
    if (!parsed?.accessToken || !parsed?.nickname) return
    if (parsed.expiresAt && Date.now() / 1000 >= Number(parsed.expiresAt)) {
      localStorage.removeItem(AUTH_STORAGE_KEY)
      return
    }
    session.value = parsed
  } catch {
    // Ignore malformed auth cache
  }
}

export function useAuth() {
  const api = useApi()
  const { showToast } = useToast()

  const isAuthenticated = computed(() => Boolean(session.value?.accessToken && session.value?.nickname))

  async function loginWithWargaming(realm = DEFAULT_WG_REALM) {
    try {
      const r = realm || DEFAULT_WG_REALM
      const redirectUri = `${window.location.origin}/auth/callback?realm=${encodeURIComponent(r)}`
      const { url } = await api.getAuthLoginUrl(r, redirectUri)
      window.location.href = url
    } catch (err) {
      showToast(err.message || 'Unable to start Wargaming login')
    }
  }

  function saveAuthFromCallback(params) {
    const next = {
      accessToken: params.access_token,
      accountId: Number(params.account_id),
      nickname: params.nickname,
      realm: params.realm || DEFAULT_WG_REALM,
      expiresAt: Number(params.expires_at || 0)
    }
    session.value = next
    persistSession(next)
    return next
  }

  async function logout() {
    const current = session.value
    session.value = null
    persistSession(null)
    if (current?.accessToken) {
      await api.logoutAuth(current.realm, current.accessToken)
    }
    showToast('Logged out of Wargaming')
  }

  return {
    session,
    isAuthenticated,
    loginWithWargaming,
    saveAuthFromCallback,
    logout
  }
}
