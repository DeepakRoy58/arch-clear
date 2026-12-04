const units = ['b', 'kib', 'mib', 'gib', 'tib']

export function displaySize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return '0 b'
  const unit = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
  return `${(bytes / 1024 ** unit).toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`
}
