import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../api.js'
import { useStore } from '../store.jsx'

// Cart, prototype style: hairline cart lines with studio-tile thumbs,
// tabular-mono prices and an underlined remove link.
export default function Cart() {
  const { t } = useTranslation()
  const { lang, formatPrice } = useStore()
  const [data, setData] = useState(null)
  const navigate = useNavigate()

  function load() {
    api('/cart?lang=' + lang).then(setData)
  }
  useEffect(load, [lang])

  function updateQty(id, qty) {
    api('/cart/items/' + id, { method: 'PUT', body: JSON.stringify({ quantity: qty }) }).then(load)
  }
  function remove(id) {
    api('/cart/items/' + id, { method: 'DELETE' }).then(load)
  }

  if (!data) return <div className="text-ink-muted py-20 text-center">loading…</div>
  if (data.items.length === 0) {
    return (
      <div className="text-center py-24">
        <div className="text-ink-muted mb-5">{t('cart.empty')}</div>
        <Link
          to="/search"
          className="inline-flex items-center justify-center h-11 px-[22px] rounded-lg bg-primary text-white font-semibold text-[14.5px] hover:bg-primary-dark transition-colors"
        >
          {t('home.shopNow')} →
        </Link>
      </div>
    )
  }

  const freeAt = 299
  const progress = Math.min(100, Math.round((Number(data.subTotal) / freeAt) * 100))

  return (
    <div className="max-w-3xl mx-auto py-8">
      <span className="kicker">{t('cart.title')}</span>
      <h1 className="h-section mt-2 mb-7">{t('cart.title')}</h1>

      <div className="grid">
        {data.items.map((it, i) => (
          <div key={it.id} className={`grid grid-cols-[84px_1fr_auto] gap-4 py-4 items-center border-t border-line ${i === 0 ? 'border-t-0 pt-0' : ''}`}>
            <div className="w-[84px] h-[84px] rounded-[10px] overflow-hidden border border-line bg-tile">
              <img src={it.image} alt="" className="w-full h-full object-cover" />
            </div>
            <div>
              <Link to={`/product/${it.productId}`} className="text-sm font-semibold font-display hover:text-primary">{it.name}</Link>
              {(it.options || []).map((o) => (
                <div key={o.name} className="text-xs text-ink-muted mt-0.5">{o.name}: {o.value}</div>
              ))}
              <div className="flex items-center gap-2.5 mt-2">
                <div className="inline-flex items-center border border-line rounded-lg overflow-hidden bg-surface scale-[0.82] origin-left">
                  <button onClick={() => updateQty(it.id, it.quantity - 1)} className="mono w-8 h-9 text-[15px] text-ink-muted hover:text-ink hover:bg-muted cursor-pointer">−</button>
                  <input
                    value={it.quantity}
                    onChange={(e) => updateQty(it.id, Math.max(0, Number(e.target.value)))}
                    className="mono w-10 h-9 text-center border-x border-line text-sm bg-surface focus:outline-none"
                  />
                  <button onClick={() => updateQty(it.id, it.quantity + 1)} className="mono w-8 h-9 text-[15px] text-ink-muted hover:text-ink hover:bg-muted cursor-pointer">+</button>
                </div>
                <button onClick={() => remove(it.id)} className="text-xs text-ink-muted underline underline-offset-2 hover:text-accent cursor-pointer">
                  {t('cart.remove')}
                </button>
              </div>
            </div>
            <div className="mono text-[14.5px] font-semibold text-right">{formatPrice(it.lineTotal)}</div>
          </div>
        ))}
      </div>

      <div className="bg-surface border border-line rounded-[14px] p-6 mt-4">
        <div className="grid gap-2.5 pb-4 border-b border-line">
          <div className="flex justify-between text-sm text-ink-muted">
            <span>{t('checkout.subTotal')}</span>
            <span className="mono text-ink">{formatPrice(data.subTotal)}</span>
          </div>
          <div className="flex justify-between text-sm text-ink-muted">
            <span>{t('checkout.shipping')}</span>
            <span className="mono text-ink">{Number(data.subTotal) >= freeAt ? t('checkout.free') : '+' + formatPrice(15)}</span>
          </div>
        </div>
        {Number(data.subTotal) < freeAt && (
          <div className="mt-3.5">
            <div className="text-xs text-ink-muted mb-1.5">{t('checkout.freeShipHint', { amount: formatPrice(freeAt - Number(data.subTotal)) })}</div>
            <div className="h-1.5 bg-muted rounded-full overflow-hidden">
              <div className="h-full bg-primary" style={{ width: progress + '%' }} />
            </div>
          </div>
        )}
        <button
          onClick={() => navigate('/checkout')}
          className="w-full h-11 rounded-lg bg-primary text-white mt-5 font-semibold text-[14.5px] hover:bg-primary-dark cursor-pointer transition-colors"
        >
          {t('checkout.toCheckout')} →
        </button>
      </div>
    </div>
  )
}
