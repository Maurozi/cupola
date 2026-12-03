const trimCache = new Map()

export function getWgCdnRealmSlug(realm) {
  const map = { eu: 'eu', com: 'na', asia: 'sg' }
  return map[realm] || 'eu'
}

export function parseVehicleImageStemFromBigIconUrl(bigIconUrl) {
  if (!bigIconUrl || typeof bigIconUrl !== 'string') return ''
  const match = bigIconUrl.match(/\/([^/]+)\.png(?:\?.*)?$/i)
  if (!match) return ''
  const base = match[1]
  const dashIndex = base.indexOf('-')
  if (dashIndex < 0) return ''
  return base.slice(dashIndex + 1).toLowerCase()
}

export function buildTankopediaHdImageUrl(stem, cdnRealmSlug = 'eu') {
  if (!stem) return ''
  return `https://${cdnRealmSlug}-wotp.wgcdn.co/dcont/tankopedia_images/${stem}/${stem}_image.png`
}

export function resolveTankRenderImages(tank, encyclopediaEntry = null, realm = 'eu') {
  const bigIcon = encyclopediaEntry?.images?.big_icon || tank?.image || ''
  const fallback = bigIcon ? bigIcon.replace(/^http:\/\//i, 'https://') : tank?.imageHd || ''
  const stem = tank?.imageStem || parseVehicleImageStemFromBigIconUrl(fallback)
  const cdnRealm = getWgCdnRealmSlug(realm)
  const hd = stem ? tank?.imageHd || buildTankopediaHdImageUrl(stem, cdnRealm) : ''
  const hdEu = stem && cdnRealm !== 'eu' ? buildTankopediaHdImageUrl(stem, 'eu') : ''
  return { hd, hdEu, fallback, stem }
}

export function getCachedTrimmedHero(originalUrl) {
  return originalUrl ? trimCache.get(originalUrl) || '' : ''
}

export function trimHeroImageFromElement(img, originalUrl) {
  return new Promise((resolve) => {
    if (!img || !originalUrl) {
      resolve('')
      return
    }
    if (trimCache.has(originalUrl)) {
      resolve(trimCache.get(originalUrl))
      return
    }

    const runTrim = () => {
      try {
        const w = img.naturalWidth
        const h = img.naturalHeight
        if (!w || !h) {
          resolve('')
          return
        }

        const canvas = document.createElement('canvas')
        canvas.width = w
        canvas.height = h
        const ctx = canvas.getContext('2d', { willReadFrequently: true })
        if (!ctx) {
          resolve('')
          return
        }
        ctx.drawImage(img, 0, 0)

        const data = ctx.getImageData(0, 0, w, h).data
        const alphaCut = 12
        const step = w > 1200 || h > 1200 ? 2 : 1
        let minX = w
        let minY = h
        let maxX = 0
        let maxY = 0

        for (let y = 0; y < h; y += step) {
          for (let x = 0; x < w; x += step) {
            const a = data[(y * w + x) * 4 + 3]
            if (a > alphaCut) {
              if (x < minX) minX = x
              if (x > maxX) maxX = x
              if (y < minY) minY = y
              if (y > maxY) maxY = y
            }
          }
        }

        if (maxX <= minX || maxY <= minY) {
          resolve('')
          return
        }

        minX = Math.max(0, minX - step * 2)
        minY = Math.max(0, minY - step * 2)
        maxX = Math.min(w - 1, maxX + step * 2)
        maxY = Math.min(h - 1, maxY + step * 2)

        const tw = maxX - minX + 1
        const th = maxY - minY + 1
        const padX = Math.round(tw * 0.035)
        const padY = Math.round(th * 0.035)
        const cropX = Math.max(0, minX - padX)
        const cropY = Math.max(0, minY - padY)
        const cropW = Math.min(w - cropX, tw + padX * 2)
        const cropH = Math.min(h - cropY, th + padY * 2)

        const out = document.createElement('canvas')
        out.width = cropW
        out.height = cropH
        out.getContext('2d').drawImage(canvas, cropX, cropY, cropW, cropH, 0, 0, cropW, cropH)

        const trimmed = out.toDataURL('image/png')
        trimCache.set(originalUrl, trimmed)
        resolve(trimmed)
      } catch (err) {
        resolve('')
      }
    }

    if (img.complete && img.naturalWidth > 0) {
      runTrim()
    } else {
      img.addEventListener('load', runTrim, { once: true })
    }
  })
}
