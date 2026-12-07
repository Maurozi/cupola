import { computed, reactive, ref, watch } from 'vue'
import { DEFAULT_WG_REALM, NATIONS, STORAGE_KEY, TIER_GRADES, TIER_META } from '@/constants/wot'
import { useApi } from './useApi'
import { useAuth } from './useAuth'
import { useRatings } from './useRatings'
import { useToast } from './useToast'

const baseTanks = ref([])
const personalStatsByTankId = reactive({})
const wgNickname = ref('')
const wgRealm = ref(DEFAULT_WG_REALM)
const commanderProfile = ref(null)
const lastSyncedAt = ref(null)
const isLoading = ref(false)
const loadingText = ref('Loading vehicles...')
const detailCache = reactive({})

const tanks = computed(() =>
  baseTanks.value.map((t) => {
    const stats = personalStatsByTankId[t.tankId]
    return stats ? { ...t, ...stats } : t
  })
)

const FILTERS_STORAGE_KEY = 'cupola_garage_filters_v1'

const DEFAULT_FILTERS = {
  classType: 'ALL',
  tier: 'ALL',
  nation: 'ALL',
  status: 'ALL',
  rating: 'ALL',
  inGarageOnly: false,
  search: '',
  sort: 'rating_desc'
}

function loadSavedFilters() {
  try {
    const raw = localStorage.getItem(FILTERS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_FILTERS }
    const parsed = JSON.parse(raw)
    return {
      classType: typeof parsed.classType === 'string' ? parsed.classType : DEFAULT_FILTERS.classType,
      tier: typeof parsed.tier === 'string' ? parsed.tier : DEFAULT_FILTERS.tier,
      nation: typeof parsed.nation === 'string' ? parsed.nation : DEFAULT_FILTERS.nation,
      status: typeof parsed.status === 'string' ? parsed.status : DEFAULT_FILTERS.status,
      rating: typeof parsed.rating === 'string' ? parsed.rating : DEFAULT_FILTERS.rating,
      inGarageOnly: typeof parsed.inGarageOnly === 'boolean' ? parsed.inGarageOnly : DEFAULT_FILTERS.inGarageOnly,
      search: typeof parsed.search === 'string' ? parsed.search : DEFAULT_FILTERS.search,
      sort: typeof parsed.sort === 'string' ? parsed.sort : DEFAULT_FILTERS.sort
    }
  } catch {
    return { ...DEFAULT_FILTERS }
  }
}

const filters = reactive(loadSavedFilters())

watch(
  filters,
  (val) => {
    try {
      localStorage.setItem(FILTERS_STORAGE_KEY, JSON.stringify({ ...val }))
    } catch {
      // Ignore storage quota errors
    }
  },
  { deep: true }
)

function persistGarageSession() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    const existing = raw ? JSON.parse(raw) : {}
    localStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({
        ...existing,
        baseTanks: baseTanks.value,
        wgNickname: wgNickname.value,
        wgRealm: wgRealm.value,
        commanderProfile: commanderProfile.value,
        personalStatsByTankId: { ...personalStatsByTankId },
        lastSyncedAt: lastSyncedAt.value
      })
    )
  } catch {
    // Ignore storage quota errors
  }
}

export function loadSavedGarageSession() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return
    const parsed = JSON.parse(raw)
    if (Array.isArray(parsed.baseTanks)) baseTanks.value = parsed.baseTanks
    if (typeof parsed.wgNickname === 'string') wgNickname.value = parsed.wgNickname
    if (parsed.wgRealm) wgRealm.value = parsed.wgRealm
    if (parsed.commanderProfile) commanderProfile.value = parsed.commanderProfile
    if (parsed.personalStatsByTankId && typeof parsed.personalStatsByTankId === 'object') {
      Object.assign(personalStatsByTankId, parsed.personalStatsByTankId)
    }
    if (parsed.lastSyncedAt) lastSyncedAt.value = parsed.lastSyncedAt
  } catch {
    // Ignore malformed state
  }
}

export function useGarage() {
  const api = useApi()
  const { isAuthenticated, isInGarage } = useAuth()
  const { ratings, getTankGrade } = useRatings()
  const { showToast } = useToast()

  const filteredTanks = computed(() => {
    const q = filters.search.trim().toLowerCase()

    const list = tanks.value.filter((tank) => {
      if (filters.classType !== 'ALL' && tank.type !== filters.classType) return false
      if (filters.tier !== 'ALL' && String(tank.tier) !== String(filters.tier)) return false
      if (filters.nation !== 'ALL' && tank.nation !== filters.nation) return false
      if (filters.status !== 'ALL' && tank.category !== filters.status) return false
      if (isAuthenticated.value && filters.inGarageOnly && !isInGarage(tank.id)) return false

      const grade = getTankGrade(tank.id)
      if (filters.rating === 'RATED' && !grade) return false
      if (filters.rating === 'UNRATED' && grade) return false
      if (TIER_GRADES.includes(filters.rating) && grade !== filters.rating) return false

      if (q) {
        const nLabel = (NATIONS[tank.nation]?.label || tank.nation || '').toLowerCase()
        const matchName = (tank.name || '').toLowerCase().includes(q)
        const matchNation = nLabel.includes(q) || (tank.nation || '').toLowerCase().includes(q)
        if (!matchName && !matchNation) return false
      }
      return true
    })

    list.sort((a, b) => {
      const gradeA = getTankGrade(a.id)
      const gradeB = getTankGrade(b.id)
      const scoreA = gradeA ? TIER_META[gradeA].score : 0
      const scoreB = gradeB ? TIER_META[gradeB].score : 0

      switch (filters.sort) {
        case 'rating_desc':
          return scoreB - scoreA || (b.tier || 0) - (a.tier || 0) || a.name.localeCompare(b.name)
        case 'rating_asc':
          return scoreA - scoreB || (b.tier || 0) - (a.tier || 0) || a.name.localeCompare(b.name)
        case 'tier_desc':
          return (b.tier || 0) - (a.tier || 0) || a.name.localeCompare(b.name)
        case 'battles_desc':
          return (b.battles || 0) - (a.battles || 0)
        case 'winrate_desc':
          return (b.winRate || 0) - (a.winRate || 0)
        case 'dpg_desc':
          return (b.avgDamage || 0) - (a.avgDamage || 0)
        case 'hp_desc':
          return (b.hp || 0) - (a.hp || 0)
        case 'name_asc':
        default:
          return a.name.localeCompare(b.name)
      }
    })

    return list
  })

  const statsSummary = computed(() => {
    const totalLoaded = tanks.value.length
    const ratedEntries = Object.entries(ratings.value).filter(([, g]) => TIER_GRADES.includes(g))
    const ratedCount = ratedEntries.length
    const ratedPercent = totalLoaded > 0 ? Math.round((ratedCount / totalLoaded) * 100) : 0

    let avgRatingLabel = '—'
    if (ratedCount > 0) {
      const sumScore = ratedEntries.reduce((acc, [, g]) => acc + TIER_META[g].score, 0)
      const avgScore = sumScore / ratedCount
      const closestGrade = TIER_GRADES.reduce(
        (best, g) =>
          Math.abs(TIER_META[g].score - avgScore) < Math.abs(TIER_META[best].score - avgScore) ? g : best,
        'C'
      )
      avgRatingLabel = `${closestGrade} (${avgScore.toFixed(1)})`
    }

    const sTanks = tanks.value.filter((t) => getTankGrade(t.id) === 'S')

    return {
      totalLoaded,
      ratedCount,
      ratedPercent,
      avgRatingLabel,
      sTierCount: sTanks.length,
      topPickName: sTanks.length > 0 ? sTanks[0].name : 'None yet',
      scopeLabel: wgNickname.value ? `${wgNickname.value} (${wgRealm.value.toUpperCase()})` : 'All tanks'
    }
  })

  async function fetchTankopediaVehicles(silent = false) {
    if (!silent && baseTanks.value.length === 0) {
      isLoading.value = true
      loadingText.value = 'Fetching vehicles from Wargaming Tankopedia...'
    }
    try {
      const data = await api.getTanks({ realm: DEFAULT_WG_REALM })
      baseTanks.value = data.tanks || []
      persistGarageSession()
      if (!silent) {
        showToast(`Loaded ${baseTanks.value.length} vehicles`)
      }
    } catch (err) {
      if (!silent) {
        showToast(`Sync warning: ${err.message}`)
      }
    } finally {
      isLoading.value = false
    }
  }

  function clearPersonalStats() {
    wgNickname.value = ''
    commanderProfile.value = null
    for (const key of Object.keys(personalStatsByTankId)) {
      delete personalStatsByTankId[key]
    }
    persistGarageSession()
  }

  async function syncPersonalStats(nicknameInput, silent = true) {
    const nick = (nicknameInput || '').trim()
    if (!nick) {
      clearPersonalStats()
      return
    }
    try {
      const data = await api.getCommanderGarage(DEFAULT_WG_REALM, nick)
      wgNickname.value = data.profile?.nickname || nick
      wgRealm.value = DEFAULT_WG_REALM
      commanderProfile.value = data.profile || null
      for (const key of Object.keys(personalStatsByTankId)) {
        delete personalStatsByTankId[key]
      }
      for (const t of data.tanks || []) {
        if (t.tankId) {
          personalStatsByTankId[t.tankId] = {
            battles: t.battles,
            winRate: t.winRate,
            avgDamage: t.avgDamage,
            markOfMastery: t.markOfMastery
          }
        }
      }
      lastSyncedAt.value = Date.now()
      persistGarageSession()
    } catch (err) {
      if (!silent) {
        showToast(err.message || 'Unable to load personal stats')
      }
    }
  }

  function resetAllFilters() {
    filters.classType = 'ALL'
    filters.tier = 'ALL'
    filters.nation = 'ALL'
    filters.status = 'ALL'
    filters.rating = 'ALL'
    filters.inGarageOnly = false
    filters.search = ''
    filters.sort = 'rating_desc'
  }

  function findTankById(tankId) {
    return tanks.value.find((t) => t.id === tankId || String(t.tankId) === String(tankId)) || null
  }

  async function fetchTankDetailByNumericId(numericId) {
    if (!numericId) return null
    if (detailCache[numericId]) return detailCache[numericId]
    const data = await api.getTankDetail(numericId, wgRealm.value)
    detailCache[numericId] = data
    if (data.tank) {
      const idx = baseTanks.value.findIndex((t) => t.tankId === Number(numericId))
      if (idx >= 0) {
        baseTanks.value[idx] = { ...baseTanks.value[idx], ...data.tank }
      }
    }
    return data
  }

  return {
    tanks,
    wgNickname,
    wgRealm,
    commanderProfile,
    lastSyncedAt,
    isLoading,
    loadingText,
    filters,
    filteredTanks,
    statsSummary,
    fetchTankopediaVehicles,
    syncPersonalStats,
    clearPersonalStats,
    resetAllFilters,
    findTankById,
    fetchTankDetailByNumericId
  }
}
