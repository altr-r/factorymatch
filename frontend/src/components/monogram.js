const monogramColors = ['#1e3a5f', '#2563eb', '#0e7490', '#1d4ed8', '#155e75', '#334155']

// Local generated identity: first-two-word initials, deterministic
// brand-palette color from the name. No upload, no external avatar API.
export function monogram(name = '') {
  const words = name.trim().split(/\s+/).filter(Boolean)
  const initials = words.slice(0, 2).map((word) => word[0]).join('') || '?'
  let hash = 0
  for (const ch of name) hash = (hash * 31 + ch.charCodeAt(0)) >>> 0
  return { initials: initials.toUpperCase(), color: monogramColors[hash % monogramColors.length] }
}
