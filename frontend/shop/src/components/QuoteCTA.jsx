import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from '../api.js'

// Product-page CTA: send a quote request (inquiry) to the studio.
export default function QuoteCTA({ productId }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const [form, setForm] = useState({ name: '', contact: '', message: '' })
  const [state, setState] = useState('idle') // idle | sending | ok | error

  async function submit(e) {
    e.preventDefault()
    setState('sending')
    try {
      await api('/inquiries', {
        method: 'POST',
        body: JSON.stringify({ ...form, productId }),
      })
      setState('ok')
    } catch {
      setState('error')
    }
  }

  const inputCls =
    'w-full rounded-lg border border-line bg-surface px-3 py-2 text-sm outline-none focus:border-accent'

  return (
    <div className="mt-4">
      <button
        onClick={() => setOpen((v) => !v)}
        className="w-full bg-accent text-white rounded-lg py-3 text-sm font-semibold hover:opacity-90 transition-opacity cursor-pointer"
      >
        💬 {t('quote.cta')}
      </button>
      {open && (
        <form onSubmit={submit} className="mt-3 p-4 card space-y-3">
          <p className="text-sm text-muted">{t('quote.sub')}</p>
          <input
            required
            placeholder={t('quote.name')}
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            className={inputCls}
          />
          <input
            required
            placeholder={t('quote.contact')}
            value={form.contact}
            onChange={(e) => setForm({ ...form, contact: e.target.value })
            }
            className={inputCls}
          />
          <textarea
            required
            rows={3}
            placeholder={t('quote.message')}
            value={form.message}
            onChange={(e) => setForm({ ...form, message: e.target.value })}
            className={inputCls}
          />
          <button
            type="submit"
            disabled={state === 'sending'}
            className="w-full bg-accent text-white rounded-lg py-2 text-sm font-medium disabled:opacity-60"
          >
            {state === 'sending' ? t('quote.sending') : t('quote.submit')}
          </button>
          {state === 'ok' && <p className="text-xs text-[var(--color-good)]">{t('quote.ok')}</p>}
          {state === 'error' && <p className="text-xs text-red-400">{t('quote.error')}</p>}
        </form>
      )}
    </div>
  )
}
