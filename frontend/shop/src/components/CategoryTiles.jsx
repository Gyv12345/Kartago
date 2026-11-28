import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../api.js'
import { useStore } from '../store.jsx'

// Category tiles, prototype style: studio-tile art on top (the first
// case cover of each category), name + children + "explore" below,
// hairline border lifting on hover.
export default function CategoryTiles({ cats }) {
  const { t } = useTranslation()
  const { lang } = useStore()
  const tops = (cats || []).filter((c) => !c.parentId)
  const [covers, setCovers] = useState({})

  useEffect(() => {
    let alive = true
    Promise.all(
      tops.map((c) =>
        api(`/products?category=${c.id}&limit=1&lang=${lang}`)
          .then((d) => [c.id, d.items?.[0]?.image || ''])
          .catch(() => [c.id, '']),
      ),
    ).then((pairs) => {
      if (alive) setCovers(Object.fromEntries(pairs))
    })
    return () => { alive = false }
  }, [tops.map((c) => c.id).join(','), lang]) // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
      {tops.map((c) => (
        <div key={c.id} className="relative flex flex-col bg-surface border border-line rounded-[14px] overflow-hidden transition-all hover:border-line-strong hover:-translate-y-0.5">
          <div className="bg-tile aspect-[4/3] overflow-hidden">
            {covers[c.id] && (
              <img src={covers[c.id]} alt="" className="w-full h-full object-cover" loading="lazy" />
            )}
          </div>
          <div className="p-4 pt-3.5">
            <div className="font-semibold text-[14.5px] font-display">{c.name}</div>
            {(c.children || []).length > 0 && (
              <div className="text-[12.5px] text-ink-muted mt-0.5 line-clamp-1">{c.children.map((x) => x.name).join(' · ')}</div>
            )}
            <span className="mt-2.5 inline-flex items-center gap-1 text-[13px] font-semibold text-primary">
              {t('home.cats.cta')} <span aria-hidden="true">→</span>
            </span>
          </div>
          <Link to={`/category/${c.id}`} aria-label={c.name} className="absolute inset-0 z-[1]" />
        </div>
      ))}
    </div>
  )
}
