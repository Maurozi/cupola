import { ref } from 'vue'
import { getDefaultNationFlagDataUri } from '@/constants/wot'
import { useApi } from './useApi'

const localFilterFlagModules = import.meta.glob('../assets/filter-*.webp', {
  eager: true,
  import: 'default'
})

const localBgFlagModules = import.meta.glob('../assets/*.webp', {
  eager: true,
  import: 'default'
})

const localFilterFlags = Object.fromEntries(
  Object.entries(localFilterFlagModules).map(([path, url]) => {
    const match = path.match(/filter-([^/\\]+)\.webp$/i)
    return [match ? match[1].toLowerCase() : path, url]
  })
)

const localBgFlags = Object.fromEntries(
  Object.entries(localBgFlagModules)
    .filter(([path]) => !/\/(filter-[^/\\]+|ace_tanker|class_i{1,3})\.webp$/i.test(path))
    .map(([path, url]) => {
      const match = path.match(/([^/\\]+)\.webp$/i)
      return [match ? match[1].toLowerCase() : path, url]
    })
)

const MASTERY_KEY_MAP = {
  1: 'class_iii',
  2: 'class_ii',
  3: 'class_i',
  4: 'ace_tanker'
}

const localMasteryIcons = Object.fromEntries(
  Object.entries(localBgFlagModules)
    .filter(([path]) => /\/(ace_tanker|class_i{1,3})\.webp$/i.test(path))
    .map(([path, url]) => {
      const match = path.match(/([^/\\]+)\.webp$/i)
      return [match ? match[1].toLowerCase() : path, url]
    })
)

const nationFlags = ref({ ...localFilterFlags })
const nationBgFlags = ref({ ...localBgFlags })
const classIcons = ref({})
let loadedForRealm = ''

export function useMetaIcons() {
  const api = useApi()

  async function loadMetaIcons(realm = 'eu') {
    if (loadedForRealm === realm && Object.keys(classIcons.value).length > 0) {
      return
    }
    try {
      const data = await api.getMeta(realm)
      if (data.classIcons) classIcons.value = data.classIcons
      loadedForRealm = realm
    } catch {
      // Local assets and SVG fallbacks remain active
    }
  }

  function getNationFlagUrl(nationKey) {
    const key = (nationKey || '').toLowerCase()
    return nationFlags.value[key] || getDefaultNationFlagDataUri(key)
  }

  function getNationBgFlagUrl(nationKey) {
    const key = (nationKey || '').toLowerCase()
    return nationBgFlags.value[key] || ''
  }

  function getMasteryIconUrl(markOfMastery) {
    const key = MASTERY_KEY_MAP[Number(markOfMastery)]
    return key ? localMasteryIcons[key] || '' : ''
  }

  return {
    nationFlags,
    nationBgFlags,
    classIcons,
    loadMetaIcons,
    getNationFlagUrl,
    getNationBgFlagUrl,
    getMasteryIconUrl
  }
}
