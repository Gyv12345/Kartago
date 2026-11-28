import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api, getToken } from '../api.js'

// Inline "request return" form for one order line.
export default function ReturnLine({ line }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const [done, setDone] = useState(false)
  const [err, setErr] = useState('')
  const [form, setForm] = useState({ quantity: 1, opened: false, reason: '', comment: '' })

  if (done) return <div className="text-xs text-green-600">✓ {t('returns.submitted')}</div>

  if (!open) {
    return (
      <a
        onClick={() => (getToken() ? setOpen(true) : navigate('/login'))}
        className="text-primary text-xs hover:underline"
      >
        {t('returns.apply')}
      </a>
    )
  }

  function submit(e) {
    e.preventDefault()
    api('/returns', { method: 'POST', body: JSON.stringify({ ...form, orderProductId: line.id }) })
      .then(() => setDone(true))
      .catch((e) => setErr(e.message))
  }

  return (
    <form onSubmit={submit} className="bg-muted rounded p-3 space-y-2 text-sm">
      <div className="font-medium text-xs">{t('returns.apply')}: {line.name}</div>
      <div className="flex gap-3 items-center text-xs">
        <label className="flex items-center gap-1">
          {t('returns.qty')}
          <input
            type="number"
            min="1"
            max={line.quantity}
            value={form.quantity}
            onChange={(e) => setForm({ ...form, quantity: Number(e.target.value) })}
            className="w-14 border rounded px-1 py-0.5"
          />
        </label>
        <label className="flex items-center gap-1">
          <input type="checkbox" checked={form.opened} onChange={(e) => setForm({ ...form, opened: e.target.checked })} />
          {t('returns.opened')}
        </label>
      </div>
      <input
        required
        placeholder={t('returns.reason')}
        value={form.reason}
        onChange={(e) => setForm({ ...form, reason: e.target.value })}
        className="w-full border rounded px-2 py-1 text-xs"
      />
      <textarea
        placeholder={t('returns.comment')}
        value={form.comment}
        onChange={(e) => setForm({ ...form, comment: e.target.value })}
        rows={2}
        className="w-full border rounded px-2 py-1 text-xs"
      />
      <div className="flex items-center gap-2">
        <button className="bg-primary text-white text-xs px-3 py-1 rounded cursor-pointer">{t('returns.submit')}</button>
        <button type="button" onClick={() => setOpen(false)} className="text-ink-muted text-xs">✕</button>
        {err && <span className="text-accent text-xs">{err}</span>}
      </div>
    </form>
  )
}
