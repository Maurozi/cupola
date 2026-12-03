import { ref } from 'vue'
import { STORAGE_KEY, TIER_GRADES } from '@/constants/wot'

const ratings = ref({})

function readStoredBlob() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : {}
  } catch {
    return {}
  }
}

function writeStoredRatings(nextRatings) {
  try {
    const existing = readStoredBlob()
    localStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({
        ...existing,
        ratings: nextRatings
      })
    )
  } catch {
    // Ignore storage quota errors
  }
}

export function loadSavedRatings() {
  const parsed = readStoredBlob()
  if (parsed.ratings && typeof parsed.ratings === 'object') {
    ratings.value = parsed.ratings
  }
}

export function useRatings() {
  function getTankGrade(tankId) {
    const g = ratings.value[tankId]
    return TIER_GRADES.includes(g) ? g : ''
  }

  function setTankGrade(tankId, grade, toggleIfSame = true) {
    const current = getTankGrade(tankId)
    const next = { ...ratings.value }
    if (toggleIfSame && current === grade) {
      delete next[tankId]
    } else if (grade && TIER_GRADES.includes(grade)) {
      next[tankId] = grade
    } else {
      delete next[tankId]
    }
    ratings.value = next
    writeStoredRatings(next)
  }

  return {
    ratings,
    getTankGrade,
    setTankGrade
  }
}
