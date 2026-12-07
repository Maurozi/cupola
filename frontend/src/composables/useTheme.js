import { computed, ref, watch } from 'vue'

const THEME_STORAGE_KEY = 'cupola_theme_v1'

function loadSavedTheme() {
  try {
    const raw = localStorage.getItem(THEME_STORAGE_KEY)
    return raw === 'original' ? 'original' : 'holiday'
  } catch {
    return 'holiday'
  }
}

const theme = ref(loadSavedTheme())

watch(
  theme,
  (val) => {
    try {
      localStorage.setItem(THEME_STORAGE_KEY, val)
    } catch {
      // Ignore storage quota errors
    }
    if (typeof document !== 'undefined') {
      document.documentElement.classList.toggle('theme-holiday', val === 'holiday')
    }
  },
  { immediate: true }
)

export function useTheme() {
  const isHoliday = computed(() => theme.value === 'holiday')

  function toggleTheme() {
    theme.value = theme.value === 'holiday' ? 'original' : 'holiday'
  }

  return {
    theme,
    isHoliday,
    toggleTheme
  }
}
