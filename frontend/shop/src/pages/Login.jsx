import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api, setToken } from '../api.js'
import { useStore } from '../store.jsx'
import { signInWithProvider, supabaseConfigured } from '../lib/supabase.js'

export default function Login() {
  const { t } = useTranslation()
  const { setUser, refreshCart } = useStore()
  const [email, setEmail] = useState('')
  const [pwd, setPwd] = useState('')
  const [err, setErr] = useState('')
  const navigate = useNavigate()

  function submit(e) {
    e.preventDefault()
    api('/auth/login', { method: 'POST', body: JSON.stringify({ email, password: pwd }) })
      .then((d) => {
        setToken(d.token)
        setUser(d.customer)
        refreshCart()
        navigate('/account')
      })
      .catch((e) => setErr(e.message))
  }

  function oauth(provider) {
    signInWithProvider(provider).then((err) => err && setErr(err.message))
  }

  return (
    <div className="max-w-sm mx-auto bg-surface border border-line rounded-lg p-6">
      <h1 className="text-xl font-bold mb-4">{t('nav.login')}</h1>
      {err && <div className="bg-accent/10 text-accent text-sm rounded px-3 py-2 mb-3">{err}</div>}
      <form onSubmit={submit} className="space-y-3">
        <input value={email} onChange={(e) => setEmail(e.target.value)} type="email" required placeholder="email@example.com" className="w-full bg-surface border border-line rounded px-3 py-2 text-sm" />
        <input value={pwd} onChange={(e) => setPwd(e.target.value)} type="password" required placeholder="••••••" className="w-full bg-surface border border-line rounded px-3 py-2 text-sm" />
        <button className="w-full bg-primary text-white py-2 rounded-md hover:bg-primary-dark cursor-pointer">{t('nav.login')}</button>
      </form>
      <div className="text-sm text-ink-muted mt-3 text-center">
        {t('nav.register')}: <Link to="/register" className="text-primary hover:underline">{t('nav.register')}</Link>
      </div>
      {supabaseConfigured && (
        <div className="mt-4">
          <div className="flex items-center gap-2 my-3">
            <div className="h-px bg-line flex-1" />
            <span className="text-xs text-ink-muted px-1">or</span>
            <div className="h-px bg-line flex-1" />
          </div>
          <button onClick={() => oauth('google')} className="w-full border border-line rounded-md py-2 text-sm hover:border-primary cursor-pointer mb-2">
            Continue with Google
          </button>
          <button onClick={() => oauth('github')} className="w-full border border-line rounded-md py-2 text-sm hover:border-primary cursor-pointer">
            Continue with GitHub
          </button>
          <p className="text-xs text-ink-muted mt-2 text-center">One click sign-in. We communicate by email (EN/ZH welcome).</p>
        </div>
      )}
    </div>
  )
}
