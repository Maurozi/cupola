const API_BASE = import.meta.env.VITE_API_BASE || ''

async function requestJson(path, options = {}) {
  const res = await fetch(`${API_BASE}${path}`, options)
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`)
  }
  return data
}

export function useApi() {
  return {
    getMeta(realm = 'eu') {
      return requestJson(`/api/meta?realm=${encodeURIComponent(realm)}`)
    },

    getTanks({ realm = 'eu', tier = 'ALL', nation = 'ALL', type = 'ALL' } = {}) {
      const params = new URLSearchParams({ realm })
      if (tier !== 'ALL') params.set('tier', tier)
      if (nation !== 'ALL') params.set('nation', nation)
      if (type !== 'ALL') params.set('type', type)
      return requestJson(`/api/tanks?${params.toString()}`)
    },

    getTankDetail(tankId, realm = 'eu') {
      return requestJson(`/api/tanks/${encodeURIComponent(tankId)}?realm=${encodeURIComponent(realm)}`)
    },

    getCommanderGarage(realm, nickname) {
      return requestJson(`/api/commander/${encodeURIComponent(realm)}/${encodeURIComponent(nickname)}`)
    },

    getRandomCommander(realm = 'eu', exclude = '') {
      const params = new URLSearchParams()
      if (exclude) params.set('exclude', exclude)
      const q = params.toString() ? `?${params.toString()}` : ''
      return requestJson(`/api/random-commander/${encodeURIComponent(realm)}${q}`)
    },

    buildRenderProxyUrl(imageUrl) {
      if (!imageUrl) return ''
      return `${API_BASE}/api/render-proxy?url=${encodeURIComponent(imageUrl)}`
    },

    getAuthLoginUrl(realm = 'eu', redirectUri) {
      return requestJson(
        `/api/auth/login-url?realm=${encodeURIComponent(realm)}&redirect_uri=${encodeURIComponent(redirectUri)}`
      )
    },

    async logoutAuth(realm, accessToken) {
      await fetch(`${API_BASE}/api/auth/logout`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ realm, accessToken })
      }).catch(() => {})
    },

    getOwnedTankIds({ accessToken, accountId, nickname = '', realm = 'eu' } = {}) {
      return requestJson('/api/auth/owned-tanks', {
        headers: {
          Authorization: `Bearer ${accessToken}`,
          'X-WG-Account-Id': String(accountId || ''),
          'X-WG-Nickname': nickname || '',
          'X-WG-Realm': realm
        }
      })
    },

    getGarageTankIds({ accessToken, accountId, nickname = '', realm = 'eu' } = {}) {
      return requestJson('/api/auth/garage-tanks', {
        headers: {
          Authorization: `Bearer ${accessToken}`,
          'X-WG-Account-Id': String(accountId || ''),
          'X-WG-Nickname': nickname || '',
          'X-WG-Realm': realm
        }
      })
    },

    getCalendarEntries({ from, to, type, realm } = {}) {
      const params = new URLSearchParams()
      if (from) params.set('from', from)
      if (to) params.set('to', to)
      if (type && type !== 'all') params.set('type', type)
      if (realm && realm !== 'all') params.set('realm', realm)
      const q = params.toString() ? `?${params.toString()}` : ''
      return requestJson(`/api/calendar/entries${q}`)
    },

    getCalendarEntry(id) {
      return requestJson(`/api/calendar/entries/${encodeURIComponent(id)}`)
    },

    buildCalendarFeedUrl({ type, realm } = {}) {
      const params = new URLSearchParams()
      if (type && type !== 'all') params.set('type', type)
      if (realm && realm !== 'all') params.set('realm', realm)
      const q = params.toString() ? `?${params.toString()}` : ''
      const base = API_BASE || window.location.origin
      return `${base}/api/calendar/feed.ics${q}`
    },

    buildCalendarEntryIcsUrl(id) {
      return `${API_BASE}/api/calendar/entries/${encodeURIComponent(id)}/event.ics`
    }
  }
}
