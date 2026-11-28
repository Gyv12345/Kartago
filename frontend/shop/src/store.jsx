// Store: global app state via context — meta, language, currency,
// auth user.
import { createContext, useContext, useEffect, useState } from 'react'
import { api, setToken, getToken } from './api.js'

const StoreContext = createContext(null)

// Kartago rename (was gocart_*): pull pre-rename preference keys forward.
for (const [o, n] of [['gocart_lang', 'kartago_lang'], ['gocart_currency', 'kartago_currency']]) {
  const v = localStorage.getItem(o)
  if (v !== null && localStorage.getItem(n) === null) {
    localStorage.setItem(n, v)
    localStorage.removeItem(o)
  }
}

export function StoreProvider({ children }) {
  const [meta, setMeta] = useState(null)
  const [lang, setLang] = useState(localStorage.getItem('kartago_lang') || 'zh-cn')
  const [currency, setCurrency] = useState(localStorage.getItem('kartago_currency') || 'CNY')
  const [user, setUser] = useState(null)
  const [cartCount, setCartCount] = useState(0)

  // refresh cart badge
  function refreshCart() {
    api('/cart').then((d) => setCartCount(d.count || 0)).catch(() => {})
  }

  useEffect(() => {
    refreshCart()
  }, [])

  useEffect(() => {
    api('/meta').then((m) => {
      setMeta(m)
      // apply admin-selected storefront theme (OpenCart config_theme)
      const theme = m.settings?.config_theme || 'blue'
      document.documentElement.setAttribute('data-theme', theme)
    }).catch(() => {})
  }, [])

  // hydrate logged-in user on boot
  useEffect(() => {
    if (getToken()) {
      api('/account').then(setUser).catch(() => setToken(''))
    }
  }, [])

  // persist selections
  useEffect(() => {
    localStorage.setItem('kartago_lang', lang)
    localStorage.setItem('kartago_currency', currency)
    document.documentElement.lang = lang
  }, [lang, currency])

  // OpenCart-style display conversion: price × currency.value
  function formatPrice(value) {
    const cur = (meta?.currencies || []).find((c) => c.code === currency)
    if (!cur) return String(value)
    const converted = Number(value) * Number(cur.value)
    const digits = cur.decimalPlaces ?? 2
    const num = converted.toFixed(digits)
    return (cur.symbolLeft || '') + num + (cur.symbolRight || '')
  }

  const value = { meta, lang, setLang, currency, setCurrency, user, setUser, formatPrice, cartCount, refreshCart }
  return <StoreContext.Provider value={value}>{children}</StoreContext.Provider>
}

export function useStore() {
  return useContext(StoreContext)
}
