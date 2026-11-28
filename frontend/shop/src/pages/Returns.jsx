import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api, getToken } from '../api.js'
import { useStore } from '../store.jsx'

// Standalone page: my return requests.
export default function Returns() {
  const { t } = useTranslation()
  const { user } = useStore()
  const [mine, setMine] = useState(null)

  useEffect(() => {
    if (user && getToken()) {
      api('/account/returns').then(setMine)
    }
  }, [user])

  if (!user) {
    return <div className="text-center py-20 text-ink-muted"><Link to="/login" className="text-primary">{t('nav.login')}</Link> {t('review.loginFirst')}</div>
  }
  if (mine === null) return <div className="text-ink-muted py-20 text-center">loading…</div>

  return (
    <div className="max-w-2xl mx-auto">
      <h1 className="text-xl font-bold mb-4">{t('returns.myReturns')}</h1>
      {mine.length === 0 ? (
        <div className="bg-surface border border-line rounded-lg p-10 text-center text-ink-muted">-</div>
      ) : (
        <div className="space-y-3">
          {mine.map((r) => (
            <div key={r.id} className="bg-surface border border-line rounded-lg p-4 text-sm">
              <div className="flex justify-between">
                <span className="font-medium">{r.productName} × {r.quantity}</span>
                <span className="text-ink-muted">{t('returns.status.' + r.status)}</span>
              </div>
              <div className="text-xs text-ink-muted mt-1">{r.orderNo} · {r.reason}</div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
