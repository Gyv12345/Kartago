import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../api.js'
import { useStore } from '../store.jsx'

// Checkout, prototype style: step indicators, contact/address panels,
// express WhatsApp button above the payment method tiles, compliance
// note, and a sticky tabular-mono summary with coupon row.
export default function Checkout() {
  const { t } = useTranslation()
  const { lang, user, formatPrice, refreshCart } = useStore()
  const [summary, setSummary] = useState(null)
  const [err, setErr] = useState('')
  const [couponMsg, setCouponMsg] = useState('')
  const [couponCode, setCouponCode] = useState('')
  const [payCode, setPayCode] = useState('whatsapp')
  const [placing, setPlacing] = useState(false)
  const [form, setForm] = useState({
    firstname: user?.firstname || '', lastname: user?.lastname || '',
    email: user?.email || '', telephone: user?.telephone || '',
    address1: '', city: '', province: '', postcode: '', country: '中国',
  })
  const navigate = useNavigate()

  function load() {
    api('/checkout?lang=' + lang).then(setSummary).catch((e) => setErr(e.message))
  }
  useEffect(load, [lang])

  function applyCoupon() {
    if (!couponCode) return
    api('/checkout/coupon', { method: 'POST', body: JSON.stringify({ code: couponCode }) })
      .then((s) => { setSummary(s); setCouponMsg('✓ ' + s.couponCode + ': -' + formatPrice(s.couponOff)) })
      .catch((e) => setCouponMsg(e.message))
  }

  function doSubmit() {
    setErr('')
    setPlacing(true)
    api('/orders', {
      method: 'POST',
      body: JSON.stringify({ ...form, paymentCode: activePay, couponCode: couponCode }),
    })
      .then((d) => {
        refreshCart()
        navigate('/account/orders/' + d.order.id + '?created=1')
      })
      .catch((e) => { setErr(e.message); setPlacing(false) })
  }

  function submit(e) {
    e.preventDefault()
    doSubmit()
  }

  function expressOrder() {
    // one-tap: force the WhatsApp flow, then place the order directly
    setPayCode('whatsapp')
    doSubmit()
  }

  if (err && !summary) {
    return (
      <div className="bg-surface border border-line rounded-[14px] p-10 text-center text-ink-muted my-8">
        {err} · <button onClick={() => navigate('/cart')} className="text-primary cursor-pointer">{t('cart.title')}</button>
      </div>
    )
  }
  if (!summary) return <div className="text-ink-muted py-20 text-center">loading…</div>

  // payment tiles come from admin config (localized server-side);
  // fall back to the built-in trio so a store with no config still checks out
  const FALLBACK_METHODS = [
    { code: 'whatsapp', name: t('checkout.whatsapp'), desc: t('checkout.whatsappDesc') },
    { code: 'bank_transfer', name: t('checkout.bankTransfer'), desc: t('checkout.bankTransferDesc') },
    { code: 'cod', name: t('checkout.cod'), desc: t('checkout.codDesc') },
  ]
  const methods = (summary.paymentMethods || []).length ? summary.paymentMethods : FALLBACK_METHODS
  const enabled = new Set(methods.map((m) => m.code))
  // selection must always be an enabled method
  const activePay = enabled.has(payCode) ? payCode : methods[0].code

  const inputCls = 'w-full h-11 px-3 bg-surface border border-line rounded-lg text-sm focus:outline-none focus:border-primary focus:ring-[3px] focus:ring-primary/10'
  const steps = [t('checkout.stepContact'), t('checkout.stepAddress'), t('checkout.stepPay')]

  return (
    <div className="grid md:grid-cols-[1fr_400px] gap-8 md:gap-12 items-start py-[34px] pb-20 max-w-[1240px]">
      <form onSubmit={submit}>
        {/* step indicators */}
        <div className="flex items-center gap-2.5 pt-[26px] pb-1">
          {steps.map((s, i) => (
            <div key={s} className="flex items-center gap-2.5">
              {i > 0 && <span className="text-line-strong">→</span>}
              <span className={`inline-flex items-center gap-2 text-[13px] ${i === 0 ? 'text-ink font-semibold' : 'text-ink-muted'}`}>
                <span className={`mono w-6 h-6 rounded-full border text-[11px] inline-flex items-center justify-center ${i === 0 ? 'bg-ink border-ink text-surface' : 'bg-surface border-line'}`}>
                  {i + 1}
                </span>
                {s}
              </span>
            </div>
          ))}
        </div>

        {err && <div className="bg-accent/10 text-accent text-sm rounded-lg px-3.5 py-2.5 mt-3">{err}</div>}

        {/* contact */}
        <div className="bg-surface border border-line rounded-[14px] p-[30px] mt-[22px] grid gap-3">
          <h2 className="text-[19px] font-bold font-display tracking-tight">{t('checkout.contact')}</h2>
          <div className="grid grid-cols-2 gap-3.5">
            <input required value={form.firstname} onChange={(e) => setForm({ ...form, firstname: e.target.value })} placeholder={t('account.firstname')} className={inputCls} />
            <input required value={form.lastname} onChange={(e) => setForm({ ...form, lastname: e.target.value })} placeholder={t('account.lastname')} className={inputCls} />
          </div>
          <div className="grid grid-cols-2 gap-3.5">
            <input required type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} placeholder="Email" className={inputCls} />
            <input required value={form.telephone} onChange={(e) => setForm({ ...form, telephone: e.target.value })} placeholder={t('account.phone')} className={inputCls} />
          </div>
        </div>

        {/* address */}
        <div className="bg-surface border border-line rounded-[14px] p-[30px] mt-4 grid gap-3">
          <h2 className="text-[19px] font-bold font-display tracking-tight">{t('checkout.address')}</h2>
          <input required value={form.address1} onChange={(e) => setForm({ ...form, address1: e.target.value })} placeholder={t('checkout.address1')} className={inputCls} />
          <div className="grid grid-cols-3 gap-3.5">
            <input required value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} placeholder={t('checkout.city')} className={inputCls} />
            <input value={form.province} onChange={(e) => setForm({ ...form, province: e.target.value })} placeholder={t('checkout.province')} className={inputCls} />
            <input value={form.postcode} onChange={(e) => setForm({ ...form, postcode: e.target.value })} placeholder={t('checkout.postcode')} className={inputCls} />
          </div>
          <input value={form.country} onChange={(e) => setForm({ ...form, country: e.target.value })} placeholder={t('checkout.country')} className={inputCls} />
        </div>

        {/* express + payment */}
        <div className="bg-surface border border-line rounded-[14px] p-[30px] mt-4">
          <h2 className="text-[19px] font-bold font-display tracking-tight mb-5">{t('checkout.payment')}</h2>

          {enabled.has('whatsapp') && (<div>
          <div className="text-[11.5px] font-semibold tracking-[0.07em] uppercase text-ink-muted mb-2.5">{t('checkout.express')}</div>
          <button
            type="button"
            onClick={expressOrder}
            disabled={placing}
            className="w-full h-[46px] rounded-[10px] bg-panel-dark text-white font-semibold text-[15px] font-display inline-flex items-center justify-center gap-2 hover:bg-panel-dark-2 disabled:opacity-60 cursor-pointer transition-colors"
          >
            <svg className="w-5 h-5" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <path d="M12 2a10 10 0 0 0-8.6 15.1L2 22l5-1.3A10 10 0 1 0 12 2Zm5.3 14.2c-.2.6-1.2 1.2-1.7 1.2-.4.1-1 .1-1.6-.1a13 13 0 0 1-3-1.2 11.5 11.5 0 0 1-3.4-3.4c-.7-1-1.3-2.2-1.3-3.2 0-1 .5-1.6.8-1.9.3-.3.6-.3.8-.3h.6c.2 0 .4 0 .6.5l.9 2.1c.1.2.1.4 0 .6l-.4.6c-.2.2-.3.4-.1.7a8.6 8.6 0 0 0 3.9 3.4c.3.1.5.1.7-.1l.8-1c.2-.3.4-.2.7-.1l2 .9c.3.2.5.3.6.5 0 .2 0 .7-.3 1.2Z" />
            </svg>
            {t('checkout.expressWa')}
          </button>
          <div className="flex items-center gap-3 text-ink-muted text-xs my-4">
            <span className="h-px flex-1 bg-line" />OR<span className="h-px flex-1 bg-line" />
          </div></div>)}

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
            {methods.map(({ code, name, desc }) => (
              <button
                key={code}
                type="button"
                onClick={() => setPayCode(code)}
                className={`text-left p-3.5 border rounded-[10px] cursor-pointer transition-colors ${
                  activePay === code ? 'border-primary bg-primary-soft' : 'border-line hover:border-ink-muted'
                }`}
              >
                <div className="text-sm font-semibold">{name}</div>
                <div className="text-xs text-ink-muted mt-1 leading-relaxed">{desc}</div>
              </button>
            ))}
          </div>

          <div className="border border-dashed border-line-strong rounded-[10px] px-4 py-3.5 text-[13px] text-ink-muted leading-relaxed mt-5">
            {t('checkout.payNote')}
          </div>

          <button
            type="submit"
            disabled={placing}
            className="w-full h-12 rounded-lg bg-primary text-white mt-6 font-semibold text-[15px] hover:bg-primary-dark disabled:opacity-60 cursor-pointer transition-colors"
          >
            {placing ? '…' : t('checkout.placeOrder')} · <span className="mono">{formatPrice(summary.total)}</span>
          </button>
        </div>
      </form>

      {/* sticky summary */}
      <aside className="md:sticky md:top-[84px] bg-surface border border-line rounded-[14px] p-[26px]">
        <h2 className="text-[17px] font-bold font-display mb-4">{t('checkout.summary')}</h2>
        <div className="grid gap-2.5 pb-4 border-b border-line">
          {summary.lines.map((l) => (
            <div key={l.id} className="flex justify-between text-sm text-ink-muted gap-3">
              <span className="truncate">{l.name} × {l.quantity}</span>
              <span className="mono text-ink whitespace-nowrap">{formatPrice(l.lineTotal)}</span>
            </div>
          ))}
        </div>
        <div className="grid gap-2.5 pt-4">
          <div className="flex justify-between text-sm text-ink-muted">
            <span>{t('checkout.subTotal')}</span>
            <span className="mono text-ink">{formatPrice(summary.subTotal)}</span>
          </div>
          <div className="flex justify-between text-sm text-ink-muted">
            <span>{t('checkout.shipping')}</span>
            <span className="mono text-ink">{Number(summary.shipping) === 0 ? t('checkout.free') : formatPrice(summary.shipping)}</span>
          </div>
          {summary.couponCode && (
            <div className="flex justify-between text-sm text-good">
              <span>{summary.couponCode}</span>
              <span className="mono">-{formatPrice(summary.couponOff)}</span>
            </div>
          )}
          <div className="flex justify-between pt-4 font-semibold">
            <span className="text-base">{t('checkout.total')}</span>
            <span className="mono text-xl">{formatPrice(summary.total)}</span>
          </div>
        </div>
        <div className="flex gap-2 mt-4">
          <input
            value={couponCode}
            onChange={(e) => setCouponCode(e.target.value)}
            placeholder={t('checkout.couponPlaceholder')}
            className="mono flex-1 min-w-0 h-10 px-3 border border-line rounded-lg text-[13.5px] tracking-wider uppercase focus:outline-none focus:border-primary"
          />
          <button type="button" onClick={applyCoupon} className="h-10 px-3.5 border border-line rounded-lg text-sm hover:border-ink-muted cursor-pointer transition-colors">
            {t('checkout.apply')}
          </button>
        </div>
        {couponMsg && !summary.couponCode && <div className="text-xs text-ink-muted mt-2">{couponMsg}</div>}
      </aside>
    </div>
  )
}
