// Admin API client: fetch wrapper with admin JWT.
const TOKEN_KEY = 'kartago_admin_token'
// rename migration: pull pre-rename token forward
if (localStorage.getItem('gocart_admin_token') && !localStorage.getItem(TOKEN_KEY)) {
  localStorage.setItem(TOKEN_KEY, localStorage.getItem('gocart_admin_token'))
  localStorage.removeItem('gocart_admin_token')
}

export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(t) {
  if (t) localStorage.setItem(TOKEN_KEY, t)
  else localStorage.removeItem(TOKEN_KEY)
}

export async function api(path, options = {}) {
  const headers = { 'Content-Type': 'application/json' }
  const token = getToken()
  if (token) headers.Authorization = 'Bearer ' + token
  if (options.headers) Object.assign(headers, options.headers)
  if (options.body && typeof options.body !== 'string') {
    options = { ...options, body: JSON.stringify(options.body) }
  }

  const res = await fetch('/api/admin' + path, { ...options, headers })
  if (!res.ok) {
    let msg = 'HTTP ' + res.status
    try {
      const body = await res.json()
      if (body.error) msg = body.error
    } catch { /* keep default */ }
    if (res.status === 401) {
      setToken('')
      window.location.href = '/login'
    }
    const err = new Error(msg)
    err.status = res.status
    throw err
  }
  return res.json()
}

export async function upload(file) {
  const fd = new FormData()
  fd.append('file', file)
  const res = await fetch('/api/admin/upload', {
    method: 'POST',
    headers: { Authorization: 'Bearer ' + getToken() },
    body: fd,
  })
  if (!res.ok) throw new Error('upload failed')
  return res.json() // { url }
}
