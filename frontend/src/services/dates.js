export function localDateTime(value) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1) return ''
  return new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16)
}

export function displayDateTime(value) {
  const date = value && new Date(value)
  return date && !Number.isNaN(date.getTime()) && date.getUTCFullYear() > 1 ? date.toLocaleString() : 'Not set'
}
