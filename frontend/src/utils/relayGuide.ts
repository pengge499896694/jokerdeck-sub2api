export function relayEndpoints(value: string) {
  try {
    const url = new URL(value.trim())
    if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password || url.search || url.hash) return null
    const root = `${url.origin}${url.pathname.replace(/\/+$/, '').replace(/\/v1$/, '')}`
    return { root, v1: `${root}/v1`, models: `${root}/v1/models` }
  } catch { return null }
}
export function powershellString(value: string) { return `'${value.replace(/'/g, "''")}'` }
export function bashString(value: string) { return `'${value.replace(/'/g, "'\\''")}'` }
