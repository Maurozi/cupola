export function formatStatNumber(value, decimals = null) {
  if (value == null || value === '' || Number.isNaN(value)) return null
  const n = Number(value)
  if (Number.isNaN(n)) return String(value)
  if (decimals != null) return n.toFixed(decimals)
  return Number.isInteger(n) ? n.toLocaleString() : n.toFixed(2).replace(/\.?0+$/, '')
}

function pickPrimaryAmmoShell(ammoList) {
  if (!Array.isArray(ammoList) || ammoList.length === 0) return null
  const priority = ['ARMOR_PIERCING_CR', 'ARMOR_PIERCING', 'HOLLOW_CHARGE', 'ARMOR_PIERCING_PREMIUM']
  for (const type of priority) {
    const shell = ammoList.find((a) => a?.type === type)
    if (shell) return shell
  }
  return ammoList[0]
}

function shellMidValue(values) {
  if (!Array.isArray(values) || values.length === 0) return null
  if (values.length >= 2) return values[1]
  return values[0]
}

function formatArmorSlopes(part) {
  if (!part || typeof part !== 'object') return null
  const front = part.front ?? '—'
  const side = part.sides ?? part.side ?? '—'
  const rear = part.rear ?? '—'
  return `${front} / ${side} / ${rear}`
}

export function normalizeStockProfile(profile) {
  if (!profile || typeof profile !== 'object') return null
  const speedForward = profile.speed_forward ?? profile.speed?.forward
  const speedBackward = profile.speed_backward ?? profile.speed?.backward
  const enginePower = profile.engine?.power ?? profile.engine_power
  const signalRange = profile.radio?.signal_range ?? profile.signal_range
  const viewRange = profile.turret?.view_range ?? profile.view_range
  const hullTraverse = profile.suspension?.traverse_speed ?? profile.hull_rotation_speed
  const turretTraverse = profile.turret?.traverse_speed ?? profile.turret_rotation_speed
  const weightKg = profile.weight
  const weightTons = typeof weightKg === 'number' ? weightKg / 1000 : null
  const specificPower = enginePower && weightTons ? enginePower / weightTons : null

  return {
    ...profile,
    speed_forward: speedForward,
    speed_backward: speedBackward,
    engine_power: enginePower,
    signal_range: signalRange,
    view_range: viewRange,
    hull_traverse: hullTraverse,
    turret_traverse: turretTraverse,
    weight_tons: weightTons,
    specific_power: specificPower
  }
}

export function buildTankStatSpecColumns(profile) {
  const p = normalizeStockProfile(profile)
  if (!p) return { firepower: [], mobility: [], survivability: [] }

  const gun = p.gun || {}
  const shell = pickPrimaryAmmoShell(p.ammo)
  const avgDamage = shell ? shellMidValue(shell.damage) : null
  const penetration = shell ? shellMidValue(shell.penetration) : null
  const reload = gun.reload_time
  const fireRate = gun.fire_rate
  const dpm = avgDamage && fireRate ? Math.round(avgDamage * fireRate) : null
  const engineFirePct = p.engine?.fire_chance != null ? p.engine.fire_chance * 100 : null

  const push = (list, label, value, suffix = '', indent = false) => {
    const text = formatStatNumber(value)
    if (text == null) return
    list.push({ label, value: `${text}${suffix}`, indent })
  }

  const firepower = []
  push(firepower, 'Avg. damage', avgDamage, ' hp')
  push(firepower, 'Penetration', penetration, ' mm')
  push(firepower, 'Reload', reload, ' s')
  push(firepower, 'Rate of fire', fireRate, ' rpm')
  push(firepower, 'Aim time', gun.aim_time, ' s')
  push(firepower, 'Accuracy at 100m', gun.dispersion, ' m')
  push(firepower, 'DPM', dpm, '')
  if (gun.caliber) push(firepower, 'Caliber', gun.caliber, ' mm')
  push(firepower, 'Gun depression', gun.move_down_arc, '°')
  push(firepower, 'Gun elevation', gun.move_up_arc, '°')
  if (gun.traverse_speed) push(firepower, 'Gun traverse', gun.traverse_speed, '°/s')
  if (p.max_ammo) push(firepower, 'Ammo capacity', p.max_ammo, '')

  const mobility = []
  push(mobility, 'Forward', p.speed_forward, ' km/h')
  push(mobility, 'Reverse', p.speed_backward, ' km/h')
  if (p.specific_power != null) {
    push(mobility, 'Specific power', p.specific_power, ' hp/t')
  }
  push(mobility, 'Engine power', p.engine_power, ' hp')
  push(mobility, 'Weight', p.weight_tons, ' t')
  push(mobility, 'Hull traverse', p.hull_traverse, '°/s')
  push(mobility, 'Turret traverse', p.turret_traverse, '°/s')

  const survivability = []
  push(survivability, 'Health', p.hp, ' hp')
  const hullArmor = formatArmorSlopes(p.armor?.hull)
  const turretArmor = formatArmorSlopes(p.armor?.turret)
  if (hullArmor) survivability.push({ label: 'Hull armor', value: `${hullArmor} mm`, indent: false })
  if (turretArmor) survivability.push({ label: 'Turret armor', value: `${turretArmor} mm`, indent: false })
  push(survivability, 'View range', p.view_range, ' m')
  push(survivability, 'Signal range', p.signal_range, ' m')
  if (p.hull_hp) push(survivability, 'Hull module HP', p.hull_hp, ' hp')
  if (p.turret?.hp) push(survivability, 'Turret module HP', p.turret.hp, ' hp')
  if (engineFirePct != null) {
    push(survivability, 'Engine fire chance', formatStatNumber(engineFirePct, 0), ' %')
  }

  return { firepower, mobility, survivability }
}
