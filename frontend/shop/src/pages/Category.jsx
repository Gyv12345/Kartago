import { useEffect, useState } from 'react'
import { useParams, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../api.js'
import { useStore } from '../store.jsx'
import ProductCard from '../components/ProductCard.jsx'

// Category page, Burrow-style: when the category has children, render
// per-child sections with an in-page anchor nav; a flat filterable grid
// otherwise (and for keyword search). Prototype styling: sticky glass
// anchor bar, hairline filter sidebar, mono result counts.
const PAGE = 12

export default function Category() {
  const { t } = useTranslation()
  const { id } = useParams()
  const [sp] = useSearchParams()
  const { lang } = useStore()
  const [catName, setCatName] = useState('')
  const [children, setChildren] = useState([]) // child categories of :id
  const [sections, setSections] = useState([]) // [{cat, items}] per child
  const [items, setItems] = useState([]) // flat grid (search / leaf category)
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [sort, setSort] = useState('default')
  const [makers, setMakers] = useState([])
  const [maker, setMaker] = useState(0)
  const [priceMin, setPriceMin] = useState('')
  const [priceMax, setPriceMax] = useState('')
  const [inStock, setInStock] = useState(false)

  const kw = sp.get('q') || ''
  // Burrow-style sectioning only makes sense when the category actually
  // has children; studio seed categories are all top-level, so leaf and
  // childless categories fall through to the flat filterable grid.
  const useSections = !!id && children.length > 0

  useEffect(() => {
    api('/manufacturers').then(setMakers)
  }, [])

  // load category meta (name + children)
  useEffect(() => {
    setSections([])
    setChildren([])
    if (!id && !kw) return
    api('/categories?lang=' + lang).then((cats) => {
      const all = cats.flatMap((c) => [c, ...(c.children || [])])
      if (id) {
        const found = all.find((c) => String(c.id) === id)
        setCatName(found?.name || '')
        setChildren(found?.children || [])
      } else {
        setCatName(t('category.results', { q: kw }))
      }
    })
  }, [id, kw, lang, t])

  // Burrow mode: fetch products per child category (parallel)
  useEffect(() => {
    if (!useSections || children.length === 0) return
    Promise.all(
      children.map((ch) =>
        api(`/products?category=${ch.id}&limit=12&sort=${sort}&lang=${lang}`).then((d) => ({
          cat: ch,
          items: d.items,
        })),
      ),
    ).then(setSections)
  }, [children, sort, lang, useSections])

  // flat mode: filters + pagination (search & leaf)
  useEffect(() => {
    setPage(1)
  }, [id, kw, sort, maker, inStock, priceMin, priceMax])

  useEffect(() => {
    if (useSections) return // sections mode handles its own fetching
    const params = new URLSearchParams()
    if (id) params.set('category', id)
    if (kw) params.set('q', kw)
    if (sort !== 'default') params.set('sort', sort)
    if (maker) params.set('manufacturer', maker)
    if (priceMin) params.set('priceMin', priceMin)
    if (priceMax) params.set('priceMax', priceMax)
    if (inStock) params.set('inStock', '1')
    params.set('page', page)
    params.set('limit', PAGE)
    params.set('lang', lang)
    api('/products?' + params).then((d) => {
      setItems(d.items)
      setTotal(d.total)
    })
  }, [id, kw, page, sort, maker, inStock, priceMin, priceMax, lang, useSections])

  function jumpTo(childId) {
    document.getElementById('cat-section-' + childId)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  // ---------- Burrow mode: anchor nav + per-child sections ----------
  if (useSections) {
    return (
      <div>
        {/* sticky glass anchor nav */}
        {children.length > 0 && (
          <div className="sticky top-[60px] z-30 glass border-b border-line -mx-5 px-5 py-2.5 flex gap-2 overflow-x-auto">
            {children.map((ch) => (
              <button
                key={ch.id}
                onClick={() => jumpTo(ch.id)}
                className="whitespace-nowrap px-4 py-1.5 text-sm border border-line rounded-full bg-surface hover:border-primary hover:text-primary transition-colors cursor-pointer"
              >
                {ch.name}
              </button>
            ))}
          </div>
        )}

        <div className="page-head-wrap pt-11 pb-7 border-b border-line mb-2">
          <h1 className="h-section">{catName || t('category.all')}</h1>
        </div>

        {children.length === 0 ? (
          <div className="text-ink-muted py-16 text-center">{t('category.empty')}</div>
        ) : (
          sections
            .filter((s) => s.items.length > 0)
            .map((s) => (
              <section key={s.cat.id} id={'cat-section-' + s.cat.id} className="py-9 scroll-mt-28 border-b border-line last:border-b-0">
                <div className="flex items-baseline justify-between mb-5">
                  <h2 className="text-xl font-bold font-display tracking-tight">{s.cat.name}</h2>
                  <span className="text-[13px] text-ink-muted mono">{t('category.total', { total: s.items.length })}</span>
                </div>
                <div className="grid grid-cols-2 md:grid-cols-3 gap-5">
                  {s.items.map((p) => <ProductCard key={p.id} p={p} />)}
                </div>
              </section>
            ))
        )}
      </div>
    )
  }

  // ---------- flat mode: search results & leaf categories ----------
  const optCls = (active) =>
    'flex items-center gap-2 w-full text-left px-1 py-1.5 text-sm rounded-md cursor-pointer transition-colors ' +
    (active ? 'text-primary font-semibold' : 'text-ink-muted hover:text-ink')

  return (
    <div>
      <div className="pt-11 pb-7 border-b border-line">
        <span className="kicker">{kw ? t('category.results', { q: kw }) : t('category.all')}</span>
        <h1 className="h-section mt-2">{catName || t('category.all')}</h1>
      </div>

      <div className="grid md:grid-cols-[218px_1fr] gap-8 md:gap-10 py-[34px] pb-[76px]">
        {/* sticky filter sidebar */}
        <aside className="md:sticky md:top-[84px] md:self-start grid gap-6">
          <div className="border-t border-line pt-4">
            <div className="f-title">{t('category.manufacturer')}</div>
            <button className={optCls(maker === 0)} onClick={() => setMaker(0)}>
              <span>{t('category.allMakers')}</span>
            </button>
            {makers.map((m) => (
              <button key={m.id} className={optCls(maker === m.id)} onClick={() => setMaker(m.id)}>
                <span>{m.name}</span>
              </button>
            ))}
          </div>

          <div className="border-t border-line pt-4">
            <div className="f-title">{t('category.price')}</div>
            <div className="flex gap-1.5 mt-1">
              <input
                value={priceMin}
                onChange={(e) => setPriceMin(e.target.value)}
                placeholder="0"
                inputMode="decimal"
                className="mono w-full bg-surface border border-line rounded-lg px-2.5 h-[38px] text-sm focus:outline-none focus:border-primary"
              />
              <input
                value={priceMax}
                onChange={(e) => setPriceMax(e.target.value)}
                placeholder="9999"
                inputMode="decimal"
                className="mono w-full bg-surface border border-line rounded-lg px-2.5 h-[38px] text-sm focus:outline-none focus:border-primary"
              />
            </div>
            <label className="flex items-center gap-2 text-sm text-ink-muted mt-3 cursor-pointer hover:text-ink">
              <input type="checkbox" checked={inStock} onChange={(e) => setInStock(e.target.checked)} className="accent-[var(--color-primary)]" />
              {t('category.inStock')}
            </label>
          </div>

          <button
            onClick={() => { setMaker(0); setPriceMin(''); setPriceMax(''); setInStock(false) }}
            className="h-[34px] px-3.5 text-[13px] rounded-lg bg-surface border border-line font-semibold hover:border-ink-muted cursor-pointer transition-colors"
          >
            {t('category.reset')}
          </button>
        </aside>

        <div>
          {/* toolbar */}
          <div className="flex items-center justify-between gap-4 mb-5">
            <span className="text-[13.5px] text-ink-muted">
              <span className="mono font-semibold text-ink">{total}</span> {t('category.total', { total: '' })}
            </span>
            <div className="flex items-center gap-2.5">
              <label className="text-[13.5px] text-ink-muted">{t('category.sort')}</label>
              <select
                value={sort}
                onChange={(e) => setSort(e.target.value)}
                className="h-[38px] px-3 border border-line rounded-lg bg-surface text-[13.5px] cursor-pointer hover:border-ink-muted focus:outline-none"
              >
                <option value="default">{t('category.sortDefault')}</option>
                <option value="price_asc">{t('category.sortPriceAsc')}</option>
                <option value="price_desc">{t('category.sortPriceDesc')}</option>
                <option value="newest">{t('category.sortNewest')}</option>
                <option value="name">{t('category.sortName')}</option>
              </select>
            </div>
          </div>

          {items.length === 0 ? (
            <div className="text-center py-20 border border-dashed border-line rounded-[14px] text-ink-muted">{t('category.empty')}</div>
          ) : (
            <div className="grid grid-cols-2 md:grid-cols-3 gap-5">
              {items.map((p) => <ProductCard key={p.id} p={p} />)}
            </div>
          )}

          {total > PAGE && (
            <div className="flex justify-center gap-1.5 mt-8">
              {Array.from({ length: Math.ceil(total / PAGE) }, (_, i) => (
                <button
                  key={i}
                  onClick={() => setPage(i + 1)}
                  className={`mono w-9 h-9 rounded-lg border text-sm cursor-pointer transition-colors ${
                    page === i + 1
                      ? 'bg-ink text-surface border-ink'
                      : 'bg-surface border-line hover:border-ink-muted'
                  }`}
                >
                  {i + 1}
                </button>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
