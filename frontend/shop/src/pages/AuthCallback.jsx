import { useEffect, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { supabase } from '../lib/supabase.js'
import { api, setToken } from '../api.js'
import { useStore } from '../store.jsx'

// OAuth return path (https://aiagenthub.cc/auth/callback). Exchanges the
// PKCE code for a Supabase session, then swaps the verified profile for
// a Kartago customer session.
export default function AuthCallback() {
  const navigate = useNavigate()
  const { t } = useTranslation()
  const { setUser, refreshCart } = useStore()
  const started = useRef(false)

  useEffect(() => {
    if (started.current) return
    started.current = true
    ;(async () => {
      try {
        const { data, error } = await supabase.auth.exchangeCodeForSession(window.location.href)
        if (error || !data.session?.user) throw error || new Error('no session')

        const u = data.session.user
        const name =
          u.user_metadata?.name ||
          u.user_metadata?.full_name ||
          [u.user_metadata?.first_name, u.user_metadata?.last_name].filter(Boolean).join(' ') ||
          ''

        const res = await api('/auth/oauth', {
          method: 'POST',
          body: JSON.stringify({
            email: u.email,
            name,
            provider: u.app_metadata?.provider || 'oauth',
          }),
        })
        setToken(res.token)
        setUser(res.user)
        refreshCart()
        navigate('/account', { replace: true })
      } catch (e) {
        console.error('oauth callback failed', e)
        navigate('/login?oauth=failed', { replace: true })
        return t('nav.login')
      }
    })()
  }, [navigate, setUser, refreshCart, t])

  return (
    <div className="max-w-sm mx-auto py-20 text-center text-muted text-sm">
      <p>{t('oauth.working', 'Signing you in…')}</p>
    </div>
  )
}
