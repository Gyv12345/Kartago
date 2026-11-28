import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../api.js'
import { useStore } from '../store.jsx'
import ProductCard from '../components/ProductCard.jsx'
import TrustBar from '../components/TrustBar.jsx'
import CategoryTiles from '../components/CategoryTiles.jsx'

// Home page, VOLTIQ-prototype structure: light hero with stats, trust
// strip, bestsellers grid, category tiles, story section, why cards,
// client reviews and a dark newsletter panel.
export default function Home() {
  const { t } = useTranslation()
  const { lang } = useStore()
  const [cats, setCats] = useState([])
  const [products, setProducts] = useState([])

  useEffect(() => {
    api('/categories?lang=' + lang).then(setCats)
    api('/products?limit=8&lang=' + lang).then((d) => setProducts(d.items))
  }, [lang])

  return (
    <div>
      {/* hero */}
      <section className="border-b border-line overflow-hidden">
        <div className="grid md:grid-cols-[1.02fr_1fr] gap-10 md:gap-14 items-center py-12 md:py-[72px] md:pb-16">
          <div>
            <span className="kicker">{t('home.heroKicker')}</span>
            <h1 className="h-display">{t('home.heroTitle')}</h1>
            <p className="text-ink-muted text-[17px] mt-[18px] max-w-[480px] leading-relaxed">{t('home.heroSub')}</p>
            <div className="flex flex-wrap gap-3 mt-[30px]">
              <Link to="/search" className="inline-flex items-center justify-center h-11 px-[22px] rounded-lg bg-primary text-white font-semibold text-[14.5px] hover:bg-primary-dark transition-colors">
                {t('home.shopNow')}
              </Link>
              <a href="#why" className="inline-flex items-center justify-center h-11 px-[22px] rounded-lg bg-surface border border-line font-semibold text-[14.5px] hover:border-ink-muted transition-colors">
                {t('home.heroCta2')}
              </a>
            </div>
            <div className="flex flex-wrap gap-8 md:gap-9 mt-11 pt-[26px] border-t border-line">
              {[1, 2, 3].map((n) => (
                <div key={n}>
                  <div className="mono text-[21px] font-semibold tracking-tight">{t('home.stat' + n + 'v')}</div>
                  <div className="text-[12.5px] text-ink-muted mt-0.5">{t('home.stat' + n + 'l')}</div>
                </div>
              ))}
            </div>
          </div>

          {/* studio art: one large cover with a smaller card overlapping */}
          <div className="relative">
            <div className="bg-tile border border-line rounded-[14px] overflow-hidden">
              <img src="/covers/fullstack.svg" alt="" className="w-full aspect-[4/3] object-cover" />
            </div>
            <div className="hidden md:block absolute -bottom-8 -left-8 w-[42%] bg-tile border border-line rounded-xl overflow-hidden shadow-lg">
              <img src="/covers/ai.svg" alt="" className="w-full aspect-square object-cover" />
            </div>
          </div>
        </div>
      </section>

      {/* trust strip */}
      <TrustBar />

      {/* bestsellers */}
      <section className="py-[76px]">
        <SectionHead
          k={t('home.best.k')}
          title={t('home.best.t')}
          sub={t('home.best.d')}
          action={<Link to="/search" className="link-arrow">{t('home.viewAll')} →</Link>}
        />
        <div className="grid grid-cols-2 md:grid-cols-4 gap-5">
          {products.map((p) => <ProductCard key={p.id} p={p} />)}
        </div>
      </section>

      {/* categories */}
      <section className="bg-surface border-y border-line py-[76px]">
        <SectionHead k={t('home.cats.k')} title={t('home.cats.t')} sub={t('home.cats.d')} />
        <CategoryTiles cats={cats} />
      </section>

      {/* story */}
      <section className="py-[76px]">
        <div className="grid md:grid-cols-2 gap-8 md:gap-14 items-center">
          <div className="grid grid-cols-2 gap-3.5 rounded-[14px] overflow-hidden">
            <figure className="col-span-2 bg-tile border border-line rounded-[10px] overflow-hidden m-0">
              <img src="/covers/desktop.svg" alt="" className="w-full aspect-[16/10] object-cover" loading="lazy" />
            </figure>
            <figure className="bg-tile border border-line rounded-[10px] overflow-hidden m-0">
              <img src="/covers/mobile.svg" alt="" className="w-full aspect-[4/3.2] object-cover" loading="lazy" />
            </figure>
            <figure className="bg-tile border border-line rounded-[10px] overflow-hidden m-0">
              <img src="/covers/automation.svg" alt="" className="w-full aspect-[4/3.2] object-cover" loading="lazy" />
            </figure>
          </div>
          <div>
            <span className="kicker">{t('home.story.k')}</span>
            <h2 className="h-section">{t('home.story.t')}</h2>
            <p className="text-ink-muted text-[15px] mt-3 leading-relaxed">{t('home.story.d')}</p>
            <ul className="mt-6 grid gap-3">
              {['p1', 'p2', 'p3'].map((k) => (
                <li key={k} className="flex gap-2.5 items-start text-sm">
                  <svg className="w-[15px] h-[15px] shrink-0 mt-[3px] text-good" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" viewBox="0 0 24 24"><path d="M20 6 9 17l-5-5" /></svg>
                  <span>{t('home.story.' + k)}</span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      </section>

      {/* why */}
      <section className="bg-surface border-y border-line py-[76px] scroll-mt-24" id="why">
        <SectionHead k={t('home.why.k')} title={t('home.why.t')} sub={t('home.why.d')} />
        <div className="grid md:grid-cols-3 gap-5">
          <WhyCard icon={<BoltIcon />} t={t('home.why.engineering.t')} d={t('home.why.engineering.d')} />
          <WhyCard icon={<FlagIcon />} t={t('home.why.milestone.t')} d={t('home.why.milestone.d')} />
          <WhyCard icon={<LoopIcon />} t={t('home.why.support.t')} d={t('home.why.support.d')} />
        </div>
      </section>

      {/* reviews */}
      <section className="py-[76px]">
        <SectionHead k={t('home.reviews.k')} title={t('home.reviews.t')} />
        <div className="grid md:grid-cols-3 gap-5">
          {[1, 2, 3].map((n) => (
            <div key={n} className="bg-surface border border-line rounded-[14px] p-6 flex flex-col gap-3.5">
              <Stars />
              <p className="text-sm leading-relaxed flex-1">{t('home.rev' + n + '.text')}</p>
              <div className="flex items-center gap-3">
                <span className="mono w-9 h-9 rounded-full bg-tile border border-line flex items-center justify-center text-xs font-semibold text-ink-muted">
                  {(t('home.rev' + n + '.name') || '').slice(0, 2)}
                </span>
                <div>
                  <div className="text-[13.5px] font-semibold">{t('home.rev' + n + '.name')}</div>
                  <div className="text-xs text-ink-muted">{t('home.rev' + n + '.meta')}</div>
                </div>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* newsletter */}
      <section className="pb-[76px]">
        <div className="bg-panel-dark text-white rounded-[14px] p-8 md:p-11 grid md:grid-cols-[1.1fr_0.9fr] gap-8 md:gap-11 items-center">
          <div>
            <h2 className="h-section">{t('home.news.t')}</h2>
            <p className="text-[#b8bcc2] mt-2.5 text-[14.5px] leading-relaxed">{t('home.news.d')}</p>
            <SubscribeForm />
            <div className="text-xs text-white/45 mt-2">{t('home.news.fine')}</div>
          </div>
          <figure className="rounded-xl overflow-hidden border border-white/10 m-0 max-md:order-first">
            <img src="/covers/ai.svg" alt="" className="w-full aspect-[4/3] object-cover" loading="lazy" />
          </figure>
        </div>
      </section>
    </div>
  )
}

// shared section heading: kicker + display title + muted sub, optional
// right-aligned action link
function SectionHead({ k, title, sub, action }) {
  return (
    <div className="flex items-end justify-between gap-6 mb-[34px]">
      <div>
        <span className="kicker">{k}</span>
        <h2 className="h-section">{title}</h2>
        {sub && <p className="text-ink-muted text-base mt-2.5 max-w-[560px]">{sub}</p>}
      </div>
      {action && <LinkWrap>{action}</LinkWrap>}
    </div>
  )
}

// SectionHead passes a <Link>; wrap only to keep the arrow hover styling
// on one class. Rendered as-is otherwise.
function LinkWrap({ children }) {
  return <div className="shrink-0 text-primary text-sm font-semibold hover:opacity-80 transition-opacity [&_.arr]:inline-block">{children}</div>
}

function WhyCard({ icon, t: title, d }) {
  return (
    <div className="bg-surface border border-line rounded-[14px] px-[26px] pt-[26px] pb-7">
      <div className="w-10 h-10 rounded-[10px] bg-primary-soft text-primary flex items-center justify-center mb-[18px]">{icon}</div>
      <div className="text-base font-semibold font-display tracking-tight">{title}</div>
      <div className="mt-2 text-[13.5px] text-ink-muted leading-relaxed">{d}</div>
    </div>
  )
}

function Stars() {
  return (
    <div className="flex gap-0.5 text-[#e2a93b]" aria-hidden="true">
      {[1, 2, 3, 4, 5].map((n) => (
        <svg key={n} className="w-[14px] h-[14px]" fill="currentColor" viewBox="0 0 24 24"><path d="M12 2l2.9 6.3 6.9.8-5.1 4.7 1.4 6.8L12 17.2 5.9 20.6l1.4-6.8L2.2 9.1l6.9-.8L12 2z" /></svg>
      ))}
    </div>
  )
}

function BoltIcon() {
  return <svg className="w-5 h-5" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" viewBox="0 0 24 24"><path d="M13 2 4.5 13.5H11L9.5 22 19 10h-6.5L13 2Z" /></svg>
}
function FlagIcon() {
  return <svg className="w-5 h-5" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" viewBox="0 0 24 24"><path d="M5 21V4" /><path d="M5 4h13l-3 4 3 4H5" /></svg>
}
function LoopIcon() {
  return <svg className="w-5 h-5" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" viewBox="0 0 24 24"><path d="M21 12a9 9 0 1 1-2.64-6.36" /><path d="M21 3v5h-5" /></svg>
}

// newsletter form (dark panel variant) — posts to /subscribe
function SubscribeForm() {
  const { t } = useTranslation()
  const [email, setEmail] = useState('')
  const [phone, setPhone] = useState('')
  const [done, setDone] = useState(false)
  const [err, setErr] = useState('')

  function submit(e) {
    e.preventDefault()
    api('/subscribe', { method: 'POST', body: JSON.stringify({ email, phone }) })
      .then(() => setDone(true))
      .catch((e) => setErr(e.message))
  }

  const inputCls = 'flex-1 h-[46px] px-4 rounded-lg bg-white/8 border border-white/15 text-white text-sm placeholder:text-white/45 focus:outline-none focus:border-primary focus:bg-white/12 min-w-0'

  if (done) {
    return <div className="mt-5 border border-good/40 bg-good/10 text-[#7dd3a8] rounded-lg p-3.5 text-sm">✓ {t('footer.subscribed')}</div>
  }
  return (
    <form onSubmit={submit} className="mt-5 grid gap-2.5">
      <div className="flex gap-2.5">
        <input value={email} onChange={(e) => setEmail(e.target.value)} type="email" required placeholder={t('footer.emailPlaceholder')} className={inputCls} />
        <button className="h-[46px] px-[22px] rounded-lg bg-primary text-white font-semibold text-[14.5px] hover:bg-primary-dark cursor-pointer whitespace-nowrap transition-colors">
          {t('footer.subscribe')}
        </button>
      </div>
      <input value={phone} onChange={(e) => setPhone(e.target.value)} placeholder={t('footer.phonePlaceholder')} className={inputCls + ' flex-none'} />
      {err && <div className="text-xs text-[#f3a6a6]">{err}</div>}
    </form>
  )
}
