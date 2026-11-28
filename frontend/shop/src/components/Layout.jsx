import { useEffect, useState } from 'react'
import { Link, NavLink, useNavigate, Outlet } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api, setToken } from '../api.js'
import { useStore } from '../store.jsx'
import { toI18nCode } from '../i18n.js'

// Chrome shared by all shop pages, VOLTIQ-prototype style: dark announce
// bar, frosted sticky nav, dark footer panel with payment chips.
export default function Layout() {
  const { t, i18n } = useTranslation()
  const { meta, lang, setLang, currency, setCurrency, user, setUser, cartCount } = useStore()
  const [q, setQ] = useState('')
  const [topCats, setTopCats] = useState([])
  const [menuOpen, setMenuOpen] = useState(false)
  const navigate = useNavigate()

  const langs = meta?.languages || []
  const currencies = meta?.currencies || []

  useEffect(() => {
    api('/categories?lang=' + lang).then((cats) => setTopCats(cats.filter((c) => !c.parentId))).catch(() => {})
  }, [lang])

  // Chatwoot live chat (self-hosted multi-channel aggregation:
  // WhatsApp/Facebook/Telegram/LINE web chat). Opt-in: set the
  // chatwoot_base_url + chatwoot_website_token settings keys.
  useEffect(() => {
    const base = (meta?.settings?.chatwoot_base_url || '').replace(/\/$/, '')
    const token = meta?.settings?.chatwoot_website_token
    if (!base || !token || document.getElementById('chatwoot-sdk')) return
    window.chatwootSettings = { position: 'right' }
    const s = document.createElement('script')
    s.id = 'chatwoot-sdk'
    s.src = base + '/packs/js/sdk.js'
    s.defer = true
    s.onload = () => {
      window.$chatwoot?.run?.({ websiteToken: token, baseUrl: base })
    }
    document.body.appendChild(s)
  }, [meta])

  function submitSearch(e) {
    e.preventDefault()
    setMenuOpen(false)
    navigate('/search?q=' + encodeURIComponent(q))
  }

  function logout() {
    setToken('')
    setUser(null)
    navigate('/')
  }

  const navLinkCls = 'whitespace-nowrap shrink-0 px-2 py-1.5 rounded-lg text-[13.5px] text-ink-muted hover:text-ink hover:bg-muted transition-colors'

  return (
    <div className="min-h-screen flex flex-col">
      {/* announce bar */}
      <div className="bg-panel-dark text-white text-center text-[12.5px] tracking-wide px-4 py-2">
        <span className="mono">{t('announce')}</span>
      </div>

      {/* frosted sticky nav */}
      <header className="glass sticky top-0 z-40 border-b border-line">
        {/* full-width row: seven nav items + actions overflow a 1240px box */}
        <div className="px-6 h-[60px] flex items-center gap-4">
          <Link to="/" className="flex items-center gap-2.5 font-display font-bold text-[17px] shrink-0">
            <LogoMark />
            <span>{t('brandShort')}</span>
          </Link>

          <nav className="hidden lg:flex items-center gap-0 ml-0 min-w-0 overflow-x-auto">
            <NavLink to="/" className={navLinkCls}>{t('nav.home')}</NavLink>
            {topCats.map((c) => (
              <Link key={c.id} to={`/category/${c.id}`} className={navLinkCls}>{c.name}</Link>
            ))}
          </nav>

          <div className="ml-auto flex items-center gap-2">
            <form onSubmit={submitSearch} className="hidden 2xl:block">
              <input
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder={t('nav.search')}
                className="w-44 px-3 py-1.5 text-sm bg-surface border border-line rounded-lg focus:outline-none focus:border-primary"
              />
            </form>

            <select
              value={lang}
              onChange={(e) => { setLang(e.target.value); i18n.changeLanguage(toI18nCode(e.target.value)) }}
              className="hidden sm:block bg-surface border border-line rounded-lg px-2 h-[38px] text-xs mono cursor-pointer hover:border-ink-muted"
              aria-label="language"
            >
              {langs.map((l) => <option key={l.code} value={l.code}>{l.code.toUpperCase()}</option>)}
            </select>
            <select
              value={currency}
              onChange={(e) => setCurrency(e.target.value)}
              className="hidden sm:block bg-surface border border-line rounded-lg px-2 h-[38px] text-xs mono cursor-pointer hover:border-ink-muted"
              aria-label="currency"
            >
              {currencies.map((c) => <option key={c.code} value={c.code}>{c.code}</option>)}
            </select>

            {user ? (
              <>
                <Link to="/account" className={navLinkCls}>{t('nav.account')}</Link>
                <button onClick={logout} className={navLinkCls + ' cursor-pointer'}>{t('nav.logout')}</button>
              </>
            ) : (
              <>
                <Link to="/login" className={navLinkCls}>{t('nav.login')}</Link>
                <Link to="/register" className="hidden md:inline-flex px-3 py-1.5 rounded-lg text-sm bg-ink text-surface hover:opacity-85 transition-opacity">{t('nav.register')}</Link>
              </>
            )}

            <Link to="/cart" aria-label={t('nav.cart')} className="relative inline-flex items-center justify-center w-[38px] h-[38px] rounded-lg hover:bg-muted transition-colors">
              <svg className="w-5 h-5" fill="none" stroke="currentColor" strokeWidth="1.6" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" d="M15.75 10.5V6a3.75 3.75 0 10-7.5 0v4.5m11.356-1.993l1.263 12c.07.665-.45 1.243-1.119 1.243H4.25a1.125 1.125 0 01-1.12-1.243l1.264-12A1.125 1.125 0 015.513 7.5h12.974c.576 0 1.059.435 1.119 1.007zM8.625 10.5a.375.375 0 11-.75 0 .375.375 0 01.75 0zm7.5 0a.375.375 0 11-.75 0 .375.375 0 01.75 0z" />
              </svg>
              {cartCount > 0 && (
                <span className="mono absolute top-0.5 right-0.5 min-w-[17px] h-[17px] px-1 rounded-full bg-primary text-white text-[10.5px] font-semibold leading-[17px] text-center">
                  {cartCount}
                </span>
              )}
            </Link>

            <button
              onClick={() => setMenuOpen((v) => !v)}
              aria-label="menu"
              className="lg:hidden inline-flex items-center justify-center w-[38px] h-[38px] rounded-lg hover:bg-muted cursor-pointer"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" strokeWidth="1.8" viewBox="0 0 24 24">
                <path strokeLinecap="round" d={menuOpen ? 'M6 6l12 12M18 6L6 18' : 'M4 7h16M4 12h16M4 17h16'} />
              </svg>
            </button>
          </div>
        </div>

        {/* mobile nav */}
        {menuOpen && (
          <div className="lg:hidden border-t border-line bg-surface px-5 py-3">
            <form onSubmit={submitSearch} className="mb-2">
              <input
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder={t('nav.search')}
                className="w-full px-3 py-2 text-sm bg-surface border border-line rounded-lg focus:outline-none focus:border-primary"
              />
            </form>
            <Link to="/" onClick={() => setMenuOpen(false)} className="block py-2.5 text-[15px] font-medium border-b border-line">{t('nav.home')}</Link>
            {topCats.map((c) => (
              <Link key={c.id} to={`/category/${c.id}`} onClick={() => setMenuOpen(false)} className="block py-2.5 text-[15px] font-medium border-b border-line last:border-0">
                {c.name}
              </Link>
            ))}
            <div className="flex gap-2 pt-3">
              <select value={lang} onChange={(e) => { setLang(e.target.value); i18n.changeLanguage(toI18nCode(e.target.value)) }} className="flex-1 bg-surface border border-line rounded-lg px-2 py-1.5 text-xs mono">
                {langs.map((l) => <option key={l.code} value={l.code}>{l.name}</option>)}
              </select>
              <select value={currency} onChange={(e) => setCurrency(e.target.value)} className="flex-1 bg-surface border border-line rounded-lg px-2 py-1.5 text-xs mono">
                {currencies.map((c) => <option key={c.code} value={c.code}>{c.code}</option>)}
              </select>
            </div>
          </div>
        )}
      </header>

      <main className="flex-1 w-full max-w-[1240px] mx-auto px-5">
        <Outlet />
      </main>

      {/* dark footer panel */}
      <footer className="bg-panel-dark text-[#d3d6db] mt-0">
        <div className="max-w-[1240px] mx-auto px-5 pt-14 pb-11 grid gap-10 md:grid-cols-[1.6fr_1fr_1fr_1fr]">
          <div>
            <div className="flex items-center gap-2.5 font-display font-bold text-[17px] text-white">
              <LogoMark />
              <span>{t('brand')}</span>
            </div>
            <p className="text-[13.5px] text-[#9aa0a8] mt-3.5 max-w-[300px] leading-relaxed">{t('home.heroSub')}</p>
            <div className="mt-4 flex flex-wrap gap-1.5">
              {['SWIFT', '支付宝', '微信支付', 'PayPal', 'Stripe'].map((p) => (
                <span key={p} className="mono text-[11px] font-semibold border border-white/15 rounded-md px-2 py-1 text-[#c9cdd3]">{p}</span>
              ))}
            </div>
          </div>

          <div>
            <div className="text-xs font-semibold tracking-[0.07em] uppercase text-[#7d838c] mb-3.5">{t('footer.shopCol')}</div>
            <ul className="space-y-2 text-[13.5px]">
              <li><Link to="/search" className="hover:text-white transition-colors">{t('home.latest')}</Link></li>
              <li><Link to="/search?sort=price_asc" className="hover:text-white transition-colors">{t('footer.deals')}</Link></li>
              {topCats.slice(0, 4).map((c) => (
                <li key={c.id}><Link to={`/category/${c.id}`} className="hover:text-white transition-colors">{c.name}</Link></li>
              ))}
            </ul>
          </div>

          <div>
            <div className="text-xs font-semibold tracking-[0.07em] uppercase text-[#7d838c] mb-3.5">{t('footer.supportCol')}</div>
            <ul className="space-y-2 text-[13.5px]">
              <li>
                <a
                  href={`https://wa.me/${(meta?.settings?.whatsapp_number || '').replace(/[^0-9]/g, '')}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="hover:text-white transition-colors"
                >
                  {t('trust.whatsapp')}
                </a>
              </li>
              <li>support@kartago.dev</li>
              <li>{t('footer.hours')}</li>
            </ul>
          </div>

          <div>
            <div className="text-xs font-semibold tracking-[0.07em] uppercase text-[#7d838c] mb-3.5">{t('footer.aboutCol')}</div>
            <ul className="space-y-2 text-[13.5px]">
              <li><a href="#" className="hover:text-white transition-colors">{t('footer.ourStory')}</a></li>
              <li><a href="#" className="hover:text-white transition-colors">{t('footer.shipping')}</a></li>
              <li><a href="#" className="hover:text-white transition-colors">{t('footer.faq')}</a></li>
              <li><a href="#" className="hover:text-white transition-colors">{t('footer.warranty')}</a></li>
            </ul>
            <div className="mt-4 flex gap-2">
              {['facebook', 'instagram', 'tiktok'].map((s) => (
                <a key={s} href="#" aria-label={s} className="w-8 h-8 border border-white/15 rounded-lg flex items-center justify-center text-[#9aa0a8] hover:text-white hover:border-white/40 transition-colors">
                  <SocialIcon kind={s} />
                </a>
              ))}
            </div>
          </div>
        </div>

        {/* legal bar */}
        <div className="border-t border-white/10">
          <div className="max-w-[1240px] mx-auto px-5 py-5 flex flex-col md:flex-row justify-between gap-2 text-[12.5px] text-[#7d838c]">
            <div>© 2026 {meta?.settings?.config_name || t('brand')} · {t('footer.address')}</div>
            <div className="flex gap-4">
              <a href="#" className="hover:text-white transition-colors">{t('footer.terms')}</a>
              <a href="#" className="hover:text-white transition-colors">{t('footer.privacy')}</a>
              <button onClick={() => window.scrollTo({ top: 0, behavior: 'smooth' })} className="hover:text-white cursor-pointer transition-colors">
                ↑ {t('footer.top')}
              </button>
            </div>
          </div>
        </div>
      </footer>
    </div>
  )
}

// square-ish brand glyph, inherits currentColor
function LogoMark() {
  return (
    <svg className="w-6 h-6 shrink-0" viewBox="0 0 24 24" aria-hidden="true">
      <rect x="1" y="1" width="22" height="22" rx="6" fill="var(--color-primary)" />
      <path d="M13.2 4.5 7 13h4l-1.2 6.5L16 11h-4l1.2-6.5Z" fill="#fff" />
    </svg>
  )
}

// minimal social glyphs
function SocialIcon({ kind }) {
  const cls = 'w-4 h-4'
  if (kind === 'facebook') {
    return <svg className={cls} fill="currentColor" viewBox="0 0 24 24"><path d="M22 12a10 10 0 10-11.6 9.9v-7H7.9V12h2.5V9.8c0-2.5 1.5-3.9 3.8-3.9 1.1 0 2.2.2 2.2.2v2.5h-1.3c-1.2 0-1.6.8-1.6 1.6V12h2.8l-.4 2.9h-2.4v7A10 10 0 0022 12z" /></svg>
  }
  if (kind === 'instagram') {
    return <svg className={cls} fill="none" stroke="currentColor" strokeWidth="1.8" viewBox="0 0 24 24"><rect x="3" y="3" width="18" height="18" rx="5" /><circle cx="12" cy="12" r="4" /><circle cx="17.5" cy="6.5" r="1" fill="currentColor" stroke="none" /></svg>
  }
  return <svg className={cls} fill="currentColor" viewBox="0 0 24 24"><path d="M19.6 6.7a4.8 4.8 0 01-3.5-1.6 4.8 4.8 0 01-1.2-3.1h-3.1v12.5a2.9 2.9 0 11-2.9-2.9c.3 0 .6 0 .9.1V8.5a6 6 0 106.1 6V8.8a7.8 7.8 0 004.3 1.3V7a4.8 4.8 0 01-.6-.3z" /></svg>
}
