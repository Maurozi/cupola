import { ref } from 'vue'
import { getDefaultNationFlagDataUri } from '@/constants/wot'
import { useApi } from './useApi'

const nationFlags = ref({})
const classIcons = ref({})
let loadedForRealm = ''

export function useMetaIcons() {
  const api = useApi()

  async function loadMetaIcons(realm = 'eu') {
    if (loadedForRealm === realm && Object.keys(nationFlags.value).length > 0) {
      return
    }
    try {
      const data = await api.getMeta(realm)
      if (data.nationFlags) nationFlags.value = data.nationFlags
      if (data.classIcons) classIcons.value = data.classIcons
      loadedForRealm = realm
    } catch {
      // SVG fallbacks remain active
    }
  }

  function getNationFlagUrl(nationKey) {
    return nationFlags.value[nationKey] || getDefaultNationFlagDataUri(nationKey)
  }

  return {
    nationFlags,
    classIcons,
    loadMetaIcons,
    getNationFlagUrl
  }
}
