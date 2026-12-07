import { computed, ref } from 'vue'
import { DEFAULT_WG_REALM } from '@/constants/wot'
import { useApi } from './useApi'
import { useToast } from './useToast'

const AUTH_STORAGE_KEY = 'wot_garage_rater_auth_v1'

const session = ref(null)
const ownedTankIds = ref(new Set())
const garageTankIds = ref(new Set())
let ownedLoadedForAccount = 0
let ownedFetchInFlight = null
let garageLoadedForAccount = 0
let garageFetchInFlight = null

function extractNumericTankId(tankId) {
  const str = String(tankId || '')
  const cleaned = str.startsWith('wg_') ? str.slice(3) : str
  const num = Number(cleaned)
  return Number.isInteger(num) && num > 0 ? num : null
}

async function fetchOwnedTanksForSession(s) {
  if (!s?.accountId && !s?.nickname) return
  const sessionKey = s.accountId || s.nickname
  if (ownedLoadedForAccount === sessionKey && ownedTankIds.value.size > 0) return
  if (ownedFetchInFlight) return ownedFetchInFlight

  ownedFetchInFlight = (async () => {
    try {
      const api = useApi()
      const res = await api.getOwnedTankIds(s)
      if (Array.isArray(res?.tankIds)) {
        ownedTankIds.value = new Set(res.tankIds.map(Number))
        ownedLoadedForAccount = sessionKey
      }
    } catch {
      // Allow retry on next mount/check
    } finally {
      ownedFetchInFlight = null
    }
  })()

  return ownedFetchInFlight
}

async function fetchGarageTanksForSession(s) {
  if (!s?.accessToken || (!s?.accountId && !s?.nickname)) return
  const sessionKey = s.accountId || s.nickname
  if (garageLoadedForAccount === sessionKey) return
  if (garageFetchInFlight) return garageFetchInFlight

  garageFetchInFlight = (async () => {
    try {
      const api = useApi()
      const res = await api.getGarageTankIds(s)
      if (Array.isArray(res?.tankIds)) {
        garageTankIds.value = new Set(res.tankIds.map(Number))
        garageLoadedForAccount = sessionKey
      }
    } catch {
      // Allow retry on next mount/toggle
    } finally {
      garageFetchInFlight = null
    }
  })()

  return garageFetchInFlight
}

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
    fetchOwnedTanksForSession(parsed)
    fetchGarageTanksForSession(parsed)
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
    fetchOwnedTanksForSession(next)
    fetchGarageTanksForSession(next)
    return next
  }

  function ensureOwnedTanksLoaded() {
    if (!isAuthenticated.value || !session.value) return
    const sessionKey = session.value.accountId || session.value.nickname
    if (ownedLoadedForAccount !== sessionKey || ownedTankIds.value.size === 0) {
      fetchOwnedTanksForSession(session.value)
    }
  }

  function ownsTank(tankId) {
    if (!isAuthenticated.value) return false
    const num = extractNumericTankId(tankId)
    return num !== null && ownedTankIds.value.has(num)
  }

  function ensureGarageTanksLoaded() {
    if (!isAuthenticated.value || !session.value) return
    const sessionKey = session.value.accountId || session.value.nickname
    if (garageLoadedForAccount !== sessionKey) {
      fetchGarageTanksForSession(session.value)
    }
  }

  function isInGarage(tankId) {
    if (!isAuthenticated.value) return false
    const num = extractNumericTankId(tankId)
    return num !== null && garageTankIds.value.has(num)
  }

  async function logout() {
    const current = session.value
    session.value = null
    ownedTankIds.value = new Set()
    garageTankIds.value = new Set()
    ownedLoadedForAccount = 0
    garageLoadedForAccount = 0
    persistSession(null)
    if (current?.accessToken) {
      await api.logoutAuth(current.realm, current.accessToken)
    }
    showToast('Logged out of Wargaming')
  }

  return {
    session,
    isAuthenticated,
    ownedTankIds,
    garageTankIds,
    ownsTank,
    isInGarage,
    ensureOwnedTanksLoaded,
    ensureGarageTanksLoaded,
    loginWithWargaming,
    saveAuthFromCallback,
    logout
  }
}
