// API client: fetch wrapper with auth token + guest session token.

// Kartago rename (was gocart_*): pull any pre-rename keys forward once.
function migrateKey(oldKey, newKey) {
  const v = localStorage.getItem(oldKey)
  if (v !== null && localStorage.getItem(newKey) === null) {
    localStorage.setItem(newKey, v)
    localStorage.removeItem(oldKey)
  }
}

const TOKEN_KEY = 'kartago_token'
const SESSION_KEY = 'kartago_session'
migrateKey('gocart_token', TOKEN_KEY)
migrateKey('gocart_session', SESSION_KEY)

export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(t) {
  if (t) localStorage.setItem(TOKEN_KEY, t)
  else localStorage.removeItem(TOKEN_KEY)
}

// guest session token for cart persistence (X-Session-Token header)
export function sessionToken() {
  let t = localStorage.getItem(SESSION_KEY)
  if (!t) {
    const bytes = new Uint8Array(16)
    crypto.getRandomValues(bytes)
    t = 'sess-' + Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
    localStorage.setItem(SESSION_KEY, t)
  }
  return t
}

export async function api(path, options = {}) {
  const headers = { 'Content-Type': 'application/json', 'X-Session-Token': sessionToken() }
  const token = getToken()
  if (token) headers.Authorization = 'Bearer ' + token
  if (options.headers) Object.assign(headers, options.headers)

  const res = await fetch('/api/v1' + path, { ...options, headers })
  if (!res.ok) {
    let msg = 'HTTP ' + res.status
    try {
      const body = await res.json()
      if (body.error) msg = body.error
    } catch { /* keep default */ }
    const err = new Error(msg)
    err.status = res.status
    throw err
  }
  return res.json()
}
