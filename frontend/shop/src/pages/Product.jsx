import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../api.js'
import { useStore } from '../store.jsx'
import QuoteCTA from '../components/QuoteCTA.jsx'
import ProductCard from '../components/ProductCard.jsx'

// PDP, prototype style: breadcrumbs, studio-tile gallery with thumbs,
// tabular-mono pricing, option chips with live stock, perks list,
// reviews and related grid.
export default function Product() {
  const { id } = useParams()
  const { t } = useTranslation()
  const { lang, meta, formatPrice, user, refreshCart } = useStore()
  const [data, setData] = useState(null)
  const [qty, setQty] = useState(1)
  const [picked, setPicked] = useState({})
  const [mainImg, setMainImg] = useState('')
  const [reviews, setReviews] = useState({ reviews: [], summary: { avg: 0, count: 0 } })
  const [reviewText, setReviewText] = useState('')
  const [reviewRating, setReviewRating] = useState(5)
  const [reviewMsg, setReviewMsg] = useState('')
  const [added, setAdded] = useState(false)

  useEffect(() => {
    setQty(1)
    setPicked({})
    setMainImg('')
    setAdded(false)
    api(`/products/${id}?lang=${lang}`).then(setData).catch(() => setData(undefined))
    api(`/products/${id}/reviews`).then(setReviews)
  }, [id, lang])

  if (data === null) return <div className="text-ink-muted py-20 text-center">loading…</div>
  if (data === undefined) return <div className="text-ink-muted py-20 text-center">404</div>

  const p = data.product
  const langId = (meta?.languages || []).find((l) => l.code === lang)?.id || 1
  const special = Number(p.specialPrice) > 0 && Number(p.specialPrice) < Number(p.price)
  const basePrice = special ? p.specialPrice : p.price
  const optionStocks = data.optionStocks || []
  const stockOf = (povId) => optionStocks.find((s) => s.productOptionValueId === povId)

  // live price = base + Σ(selected option deltas)
  const pickedDelta = (p.options || []).reduce((sum, o) => {
    const povId = picked[o.id]
    if (!povId) return sum
    const v = (o.values || []).find((x) => x.id === povId)
    return sum + (v ? Number(v.price) : 0)
  }, 0)
  const livePrice = Number(basePrice) + pickedDelta
  const hasSpecial = special && pickedDelta === 0

  // selected-option stock summary
  const selectedStock = (p.options || []).reduce((min, o) => {
    const povId = picked[o.id]
    if (!povId) return min
    const s = stockOf(povId)
    if (!s) return min
    return min === null ? s.quantity : Math.min(min, s.quantity)
  }, null)
  const allPicked = (p.options || []).every((o) => !o.required || picked[o.id])

  const gallery = [p.image, ...(p.images || []).map((i) => i.image)].filter(Boolean)
  const img = mainImg || gallery[0]

  function nameOf(obj) {
    const descs = obj?.descriptions || []
    return descs.find((d) => d.languageId === langId)?.name || descs[0]?.name || ''
  }

  function pickValue(optionId, valueId) {
    setPicked({ ...picked, [optionId]: valueId })
  }

  function addToCart() {
    // block out-of-stock SKU selections
    for (const o of p.options || []) {
      const povId = picked[o.id]
      if (!povId) continue
      const s = stockOf(povId)
      if (s && !s.available) {
        alert(t('product.skuOutOfStock'))
        return
      }
    }
    const options = Object.entries(picked).map(([poId, povId]) => ({
      productOptionId: Number(poId),
      productOptionValueId: povId,
    }))
    api('/cart/items', {
      method: 'POST',
      body: JSON.stringify({ productId: p.id, quantity: qty, options }),
    })
      .then(() => {
        refreshCart()
        setAdded(true)
        setTimeout(() => setAdded(false), 2200)
      })
      .catch((e) => alert(e.message))
  }

  function submitReview(e) {
    e.preventDefault()
    api(`/products/${p.id}/reviews`, {
      method: 'POST',
      body: JSON.stringify({ text: reviewText, rating: reviewRating }),
    })
      .then(() => {
        setReviewMsg(t('review.submitted'))
        setReviewText('')
      })
      .catch((e) => setReviewMsg(e.message))
  }

  const avg = reviews.summary.avg || 0

  return (
    <div>
      {/* breadcrumbs */}
      <div className="flex items-center gap-2 pt-5 text-[13px] text-ink-muted">
        <Link to="/" className="hover:text-ink">{t('nav.home')}</Link>
        <span className="opacity-50">/</span>
        <span className="text-ink font-medium">{p.name}</span>
      </div>

      <div className="grid md:grid-cols-[1.05fr_1fr] gap-8 md:gap-14 pt-[26px] pb-[60px]">
        {/* gallery */}
        <div className="grid gap-3 self-start">
          <div className="bg-tile border border-line rounded-[14px] overflow-hidden aspect-square">
            <img src={img} alt={p.name} className="w-full h-full object-cover" />
          </div>
          {gallery.length > 1 && (
            <div className="grid grid-cols-4 gap-3">
              {gallery.map((g, i) => (
                <button
                  key={i}
                  onClick={() => setMainImg(g)}
                  aria-current={img === g}
                  className={`bg-tile border rounded-[10px] overflow-hidden aspect-square cursor-pointer p-0 transition-all ${
                    img === g ? 'border-ink opacity-100' : 'border-line opacity-75 hover:opacity-100'
                  }`}
                >
                  <img src={g} alt="" className="w-full h-full object-cover" />
                </button>
              ))}
            </div>
          )}
        </div>

        {/* info */}
        <div>
          <h1 className="text-[32px] font-bold font-display leading-[1.12] tracking-tight">{p.name}</h1>
          {reviews.summary.count > 0 && (
            <div className="flex items-center gap-2.5 mt-3.5 text-[13.5px] text-ink-muted">
              <span className="text-[#e2a93b]">{'★'.repeat(Math.round(avg))}{'☆'.repeat(5 - Math.round(avg))}</span>
              <span className="mono font-semibold text-ink">{avg.toFixed(1)}</span>
              <span>· {reviews.summary.count} {t('product.reviews')}</span>
            </div>
          )}
          <div className="mt-[18px] flex items-baseline gap-3">
            <span className={`mono text-[26px] font-semibold tracking-tight ${hasSpecial ? 'text-accent' : ''}`}>
              {formatPrice(livePrice)}
            </span>
            {hasSpecial && <span className="mono text-ink-muted line-through">{formatPrice(p.price)}</span>}
          </div>
          <div className="mt-1.5 text-[13px] text-ink-muted mono">{t('product.model')}: {p.model}</div>
          {/* inquiry-first storefront: delivery expectation sits right under the price */}
          {meta?.settings?.delivery_estimate && (
            <div className="mt-2.5 inline-flex items-center gap-1.5 text-[13px] text-ink border border-line rounded-md px-2.5 py-1">
              <svg className="w-3.5 h-3.5 text-primary" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" viewBox="0 0 24 24">
                <path d="M21 8 12 3 3 8v8l9 5 9-5V8Z" /><path d="m3.3 8.5 8.7 5 8.7-5M12 13.5V21" />
              </svg>
              {meta.settings.delivery_estimate}
            </div>
          )}
          {p.description && <p className="mt-3.5 text-ink-muted text-[15px] leading-relaxed">{p.description}</p>}

          {/* options */}
          <div className="mt-[26px] grid gap-[22px]">
            {(p.options || []).map((o) => (
              <div key={o.id}>
                <div className="text-[13px] font-semibold mb-2">
                  {nameOf(o.option)} {o.required && <span className="text-accent">*</span>}
                </div>
                <div className="flex flex-wrap gap-2">
                  {(o.values || []).map((v) => {
                    const descs = v.optionValue?.descriptions || []
                    const label = descs.find((d) => d.languageId === langId)?.name || descs[0]?.name || `#${v.id}`
                    const selected = picked[o.id] === v.id
                    const delta = Number(v.price)
                    const s = stockOf(v.id)
                    const out = s && !s.available
                    const low = s && s.available && s.quantity > 0 && s.quantity <= 5
                    return (
                      <button
                        key={v.id}
                        disabled={out}
                        onClick={() => pickValue(o.id, v.id)}
                        className={`px-3.5 py-2 border rounded-lg text-sm transition-colors ${
                          selected
                            ? 'border-ink bg-primary-soft text-primary font-semibold'
                            : 'border-line hover:border-ink-muted'
                        } ${out ? 'opacity-40 line-through cursor-not-allowed' : 'cursor-pointer'}`}
                      >
                        {label}
                        {delta > 0 && <span className="mono text-xs text-ink-muted"> +{formatPrice(delta)}</span>}
                        {out && <span className="text-xs text-accent ml-1.5">{t('product.soldOut')}</span>}
                        {low && <span className="text-xs text-accent ml-1.5">{t('product.lowStock', { n: s.quantity })}</span>}
                      </button>
                    )
                  })}
                </div>
              </div>
            ))}
          </div>

          {/* selected SKU stock line */}
          {allPicked && selectedStock !== null && (
            <div className={`mt-4 text-sm ${selectedStock <= 5 ? 'text-accent' : 'text-good'}`}>
              {selectedStock <= 5
                ? t('product.skuLowStock', { n: selectedStock })
                : t('product.skuInStock', { n: selectedStock })}
            </div>
          )}

          {/* qty + buy */}
          <div className="mt-[26px] flex flex-wrap items-center gap-3">
            <div className="inline-flex items-center border border-line rounded-lg overflow-hidden bg-surface">
              <button onClick={() => setQty(Math.max(1, qty - 1))} className="mono w-[38px] h-11 text-[17px] text-ink-muted hover:text-ink hover:bg-muted cursor-pointer">−</button>
              <input
                type="number"
                min="1"
                max={selectedStock || undefined}
                value={qty}
                onChange={(e) => setQty(Math.max(1, Number(e.target.value)))}
                className="mono w-11 h-11 text-center border-x border-line text-[14.5px] bg-surface focus:outline-none"
              />
              <button onClick={() => setQty(qty + 1)} className="mono w-[38px] h-11 text-[17px] text-ink-muted hover:text-ink hover:bg-muted cursor-pointer">+</button>
            </div>
            <button
              onClick={addToCart}
              disabled={allPicked && selectedStock !== null && selectedStock <= 0}
              className="flex-1 min-w-[180px] h-11 rounded-lg bg-primary text-white font-semibold text-[14.5px] hover:bg-primary-dark cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              {added ? '✓ ' + t('cart.added') : t('product.addToCart')}
            </button>
          </div>

          <QuoteCTA productId={p.id} />

          {/* perks */}
          <div className="mt-7 border-t border-line">
            {[
              ['shipping', t('trust.shipping'), t('trust.shippingSub')],
              ['returns', t('trust.returns'), t('trust.returnsSub')],
              ['quality', t('trust.quality', { price: formatPrice(50) }), t('trust.qualitySub')],
            ].map(([k, ti, d]) => (
              <div key={k} className="flex gap-3 py-3.5 border-b border-line items-start">
                <PerkIcon kind={k} />
                <div>
                  <div className="text-[13.5px] font-semibold">{ti}</div>
                  <div className="text-[12.5px] text-ink-muted mt-0.5">{d}</div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* reviews */}
      <section className="border-t border-line py-10">
        <div className="grid md:grid-cols-2 gap-8 md:gap-14">
          <div>
            <h2 className="text-[17px] font-bold font-display mb-3.5">{t('review.title')}</h2>
            {reviews.summary.count > 0 && (
              <div className="flex items-center gap-2 mb-4 text-sm">
                <span className="text-[#e2a93b]">{'★'.repeat(Math.round(avg))}{'☆'.repeat(5 - Math.round(avg))}</span>
                <span className="mono font-semibold">{avg.toFixed(1)}</span>
                <span className="text-ink-muted">· {reviews.summary.count} {t('product.reviews')}</span>
              </div>
            )}
            <div className="grid gap-2.5 mb-5">
              {reviews.reviews.map((r) => (
                <div key={r.id} className="bg-tile border border-line rounded-xl p-4 text-sm">
                  <div className="flex justify-between items-center">
                    <span className="font-semibold">{r.author}</span>
                    <span className="text-[#e2a93b]">{'★'.repeat(r.rating)}</span>
                  </div>
                  <div className="text-ink-muted mt-1.5 leading-relaxed">{r.text}</div>
                </div>
              ))}
              {reviews.reviews.length === 0 && <div className="text-sm text-ink-muted">{t('review.empty')}</div>}
            </div>
            {user ? (
              <form onSubmit={submitReview} className="bg-surface border border-line rounded-xl p-4 grid gap-2.5">
                <div className="flex gap-1 text-xl leading-none">
                  {[1, 2, 3, 4, 5].map((n) => (
                    <button
                      key={n}
                      type="button"
                      onClick={() => setReviewRating(n)}
                      className={`cursor-pointer ${n <= reviewRating ? 'text-[#e2a93b]' : 'text-line-strong'}`}
                    >★</button>
                  ))}
                </div>
                <textarea
                  value={reviewText}
                  onChange={(e) => setReviewText(e.target.value)}
                  required
                  rows={2}
                  placeholder={t('review.write')}
                  className="w-full bg-surface border border-line rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-primary"
                />
                <div className="flex items-center gap-3">
                  <button className="h-[34px] px-4 rounded-lg bg-primary text-white text-[13px] font-semibold hover:bg-primary-dark cursor-pointer">{t('review.submit')}</button>
                  {reviewMsg && <span className="text-xs text-ink-muted">{reviewMsg}</span>}
                </div>
              </form>
            ) : (
              <div className="text-sm text-ink-muted">{t('review.loginFirst')}</div>
            )}
          </div>

          {/* related */}
          <div>
            <h2 className="text-[17px] font-bold font-display mb-3.5">{t('product.related')}</h2>
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4 auto-rows-min">
              {(data.related || []).map((r) => <ProductCard key={r.id} p={r} />)}
            </div>
          </div>
        </div>
      </section>
    </div>
  )
}

function PerkIcon({ kind }) {
  const cls = 'w-[18px] h-[18px] shrink-0 mt-0.5 text-ink-muted'
  const common = { fill: 'none', stroke: 'currentColor', strokeWidth: 1.6, strokeLinecap: 'round', strokeLinejoin: 'round', viewBox: '0 0 24 24', className: cls }
  if (kind === 'shipping') {
    return <svg {...common}><path d="M21 8 12 3 3 8v8l9 5 9-5V8Z" /><path d="m3.3 8.5 8.7 5 8.7-5M12 13.5V21" /></svg>
  }
  if (kind === 'returns') {
    return <svg {...common}><path d="M12 2 4 5v6c0 5 3.4 9.4 8 11 4.6-1.6 8-6 8-11V5l-8-3Z" /><path d="m9 12 2.5 2.5L16 10" /></svg>
  }
  return <svg {...common}><rect x="4" y="10" width="16" height="11" rx="2" /><path d="M8 10V7a4 4 0 0 1 8 0v3" /></svg>
}
