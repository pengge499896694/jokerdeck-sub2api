export function desktopLoginRequest(query: Record<string, unknown>): { callback: string; state: string } | null {
  if (typeof query.callback !== 'string' || typeof query.state !== 'string' || !/^[A-Za-z0-9_-]{43}$/.test(query.state)) return null
  try {
    const url = new URL(query.callback)
    const port = Number(url.port)
    if (url.protocol !== 'http:' || url.hostname !== '127.0.0.1' || port < 1024 || port > 65535 || url.pathname !== '/callback' || url.search || url.hash || url.username || url.password) return null
    return { callback: url.href, state: query.state }
  } catch { return null }
}
