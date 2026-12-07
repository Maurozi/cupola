import { ref, watch } from 'vue'

const SNOWFALL_STORAGE_KEY = 'cupola_holiday_snowfall_v1'

function loadSnowfallPreference() {
  try {
    const raw = localStorage.getItem(SNOWFALL_STORAGE_KEY)
    if (raw === null) return true
    return raw === 'true'
  } catch {
    return true
  }
}

const snowfallEnabled = ref(loadSnowfallPreference())

watch(snowfallEnabled, (val) => {
  try {
    localStorage.setItem(SNOWFALL_STORAGE_KEY, String(Boolean(val)))
  } catch {
    // Ignore storage quota errors
  }
})

export function useSnowfall() {
  function toggleSnowfall() {
    snowfallEnabled.value = !snowfallEnabled.value
  }

  return {
    snowfallEnabled,
    toggleSnowfall
  }
}
