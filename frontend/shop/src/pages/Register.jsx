import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api, setToken } from '../api.js'
import { useStore } from '../store.jsx'

export default function Register() {
  const { t } = useTranslation()
  const { setUser } = useStore()
  const [form, setForm] = useState({ firstname: '', lastname: '', email: '', telephone: '', password: '' })
  const [err, setErr] = useState('')
  const navigate = useNavigate()

  function set(k, v) {
    setForm({ ...form, [k]: v })
  }

  function submit(e) {
    e.preventDefault()
    api('/auth/register', { method: 'POST', body: JSON.stringify(form) })
      .then((d) => {
        setToken(d.token)
        setUser(d.customer)
        navigate('/account')
      })
      .catch((e) => setErr(e.message))
  }

  const fields = [
    ['firstname', t('account.firstname')],
    ['lastname', t('account.lastname')],
    ['email', 'Email', 'email'],
    ['telephone', t('account.phone')],
    ['password', t('account.password'), 'password'],
  ]

  return (
    <div className="max-w-sm mx-auto bg-surface border border-line rounded-lg p-6">
      <h1 className="text-xl font-bold mb-4">{t('nav.register')}</h1>
      {err && <div className="bg-accent/10 text-accent text-sm rounded px-3 py-2 mb-3">{err}</div>}
      <form onSubmit={submit} className="space-y-3">
        {fields.map(([k, label, type]) => (
          <input
            key={k}
            value={form[k]}
            onChange={(e) => set(k, e.target.value)}
            type={type || 'text'}
            required={k !== 'telephone'}
            placeholder={label}
            className="w-full bg-surface border border-line rounded px-3 py-2 text-sm"
          />
        ))}
        <button className="w-full bg-primary text-white py-2 rounded-md hover:bg-primary-dark cursor-pointer">{t('nav.register')}</button>
      </form>
      <div className="text-sm text-ink-muted mt-3 text-center">
        {t('nav.login')}: <Link to="/login" className="text-primary hover:underline">{t('nav.login')}</Link>
      </div>
    </div>
  )
}
