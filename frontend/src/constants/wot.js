export const STORAGE_KEY = 'wot_garage_rater_v2_state'
export const DEFAULT_WG_REALM = 'eu'

export const TIER_GRADES = ['S', 'A', 'B', 'C', 'D', 'F']

export const TIER_META = {
  S: {
    word: 'Meta / Godlike',
    score: 6,
    textClass: 'text-purple-400',
    activeBtnClass: 'bg-purple-500 text-white',
    rowBadgeClass: 'bg-purple-500/20 text-purple-300'
  },
  A: {
    word: 'Great',
    score: 5,
    textClass: 'text-emerald-400',
    activeBtnClass: 'bg-emerald-500 text-white',
    rowBadgeClass: 'bg-emerald-500/20 text-emerald-300'
  },
  B: {
    word: 'Good',
    score: 4,
    textClass: 'text-lime-400',
    activeBtnClass: 'bg-lime-500 text-[#0b0b0c]',
    rowBadgeClass: 'bg-lime-500/20 text-lime-300'
  },
  C: {
    word: 'Average',
    score: 3,
    textClass: 'text-amber-300',
    activeBtnClass: 'bg-amber-400 text-[#0b0b0c]',
    rowBadgeClass: 'bg-amber-400/20 text-amber-300'
  },
  D: {
    word: 'Weak',
    score: 2,
    textClass: 'text-orange-400',
    activeBtnClass: 'bg-orange-500 text-white',
    rowBadgeClass: 'bg-orange-500/20 text-orange-300'
  },
  F: {
    word: 'Bad',
    score: 1,
    textClass: 'text-red-400',
    activeBtnClass: 'bg-red-500 text-white',
    rowBadgeClass: 'bg-red-500/20 text-red-300'
  },
  NONE: {
    word: 'Unranked',
    score: 0,
    textClass: 'text-zinc-500',
    activeBtnClass: 'bg-white text-[#0b0b0c]',
    rowBadgeClass: 'bg-zinc-800 text-zinc-400'
  }
}

export const TIER_ROMAN = {
  1: 'I',
  2: 'II',
  3: 'III',
  4: 'IV',
  5: 'V',
  6: 'VI',
  7: 'VII',
  8: 'VIII',
  9: 'IX',
  10: 'X',
  11: 'XI'
}

export const REALMS = [
  { value: 'eu', label: 'EU' },
  { value: 'com', label: 'NA' },
  { value: 'asia', label: 'ASIA' }
]

export const VEHICLE_CLASSES = [
  { key: 'ALL', label: 'All Classes' },
  { key: 'heavyTank', label: 'Heavy Tanks' },
  { key: 'mediumTank', label: 'Medium Tanks' },
  { key: 'lightTank', label: 'Light Tanks' },
  { key: 'AT_SPG', label: 'Tank Destroyers' },
  { key: 'SPG', label: 'SPGs' }
]

export const NATIONS = {
  ussr: { label: 'U.S.S.R.', short: 'USSR' },
  germany: { label: 'Germany', short: 'GER' },
  usa: { label: 'U.S.A.', short: 'USA' },
  uk: { label: 'U.K.', short: 'UK' },
  france: { label: 'France', short: 'FRA' },
  sweden: { label: 'Sweden', short: 'SWE' },
  czech: { label: 'Czechoslovakia', short: 'CS' },
  poland: { label: 'Poland', short: 'POL' },
  italy: { label: 'Italy', short: 'ITA' },
  japan: { label: 'Japan', short: 'JPN' },
  china: { label: 'China', short: 'CHN' }
}

export const MASTERY_BADGES = {
  1: { label: 'III', title: '3rd Class Mastery', cls: 'bg-[#4a3728] text-[#eadfce]' },
  2: { label: 'II', title: '2nd Class Mastery', cls: 'bg-[#7a5230] text-[#f5e0c8]' },
  3: { label: 'I', title: '1st Class Mastery', cls: 'bg-zinc-500/40 text-zinc-100' },
  4: { label: 'M', title: 'Ace Tanker Mastery', cls: 'bg-[#c9a227] text-[#1a1408]' }
}

export function getDefaultNationFlagDataUri(nationKey) {
  const svgs = {
    ussr: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="24" height="16" fill="#c8102e"/><polygon points="5,3.2 5.7,5.2 7.8,5.2 6.1,6.4 6.8,8.4 5,7.2 3.2,8.4 3.9,6.4 2.2,5.2 4.3,5.2" fill="#facc15"/></svg>`,
    germany: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="24" height="5.34" y="0" fill="#111111"/><rect width="24" height="5.33" y="5.34" fill="#dc2626"/><rect width="24" height="5.33" y="10.67" fill="#facc15"/></svg>`,
    usa: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="24" height="16" fill="#dc2626"/><rect width="24" height="2.3" y="2.3" fill="#ffffff"/><rect width="24" height="2.3" y="6.9" fill="#ffffff"/><rect width="24" height="2.3" y="11.5" fill="#ffffff"/><rect width="11" height="8.6" fill="#1d4ed8"/></svg>`,
    uk: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="24" height="16" fill="#1e3a8a"/><path d="M0,0 L24,16 M24,0 L0,16" stroke="#ffffff" stroke-width="3"/><path d="M0,0 L24,16 M24,0 L0,16" stroke="#dc2626" stroke-width="1.5"/><path d="M12,0 V16 M0,8 H24" stroke="#ffffff" stroke-width="5"/><path d="M12,0 V16 M0,8 H24" stroke="#dc2626" stroke-width="2.8"/></svg>`,
    france: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="8" height="16" x="0" fill="#1d4ed8"/><rect width="8" height="16" x="8" fill="#ffffff"/><rect width="8" height="16" x="16" fill="#dc2626"/></svg>`,
    sweden: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="24" height="16" fill="#1d4ed8"/><rect width="3" height="16" x="7" fill="#facc15"/><rect width="24" height="3" y="6.5" fill="#facc15"/></svg>`,
    czech: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="24" height="8" y="0" fill="#ffffff"/><rect width="24" height="8" y="8" fill="#dc2626"/><polygon points="0,0 12,8 0,16" fill="#1d4ed8"/></svg>`,
    poland: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="24" height="8" y="0" fill="#ffffff"/><rect width="24" height="8" y="8" fill="#dc2626"/></svg>`,
    italy: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="8" height="16" x="0" fill="#16a34a"/><rect width="8" height="16" x="8" fill="#ffffff"/><rect width="8" height="16" x="16" fill="#dc2626"/></svg>`,
    japan: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="24" height="16" fill="#ffffff"/><circle cx="12" cy="8" r="4.5" fill="#dc2626"/></svg>`,
    china: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 16"><rect width="24" height="16" fill="#dc2626"/><polygon points="5,3.2 5.7,5.2 7.8,5.2 6.1,6.4 6.8,8.4 5,7.2 3.2,8.4 3.9,6.4 2.2,5.2 4.3,5.2" fill="#facc15"/></svg>`
  }
  const raw = svgs[nationKey]
  return raw ? `data:image/svg+xml;utf8,${encodeURIComponent(raw)}` : ''
}

export function getCategoryLabel(category) {
  if (category === 'PREMIUM') return 'Premium'
  if (category === 'REWARD') return 'Reward'
  return 'Tech tree'
}

export function getClassLabelForType(typeKey) {
  const match = VEHICLE_CLASSES.find((c) => c.key === typeKey)
  return match ? match.label : typeKey || 'Vehicle'
}
