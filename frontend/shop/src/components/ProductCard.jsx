import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useStore } from '../store.jsx'

// Product card, prototype style: uniform studio tile (aspect-square),
// hairline border that darkens on hover, tabular-mono price. Variant
// aware: configurable cases show "from ¥X" + multi-option hint.
export default function ProductCard({ p }) {
  const { formatPrice } = useStore()
  const { t } = useTranslation()
  const special = Number(p.specialPrice) > 0 && Number(p.specialPrice) < Number(p.price)
  const discount = special ? Math.round((1 - Number(p.specialPrice) / Number(p.price)) * 100) : 0
  const configurable = p.hasOptions
  return (
    <Link
      to={`/product/${p.id}`}
      className="group relative flex flex-col bg-surface border border-line rounded-[14px] overflow-hidden transition-all duration-200 hover:border-line-strong hover:-translate-y-0.5"
    >
      <div className="relative bg-tile aspect-square overflow-hidden">
        <img
          src={p.image}
          alt={p.name}
          className="w-full h-full object-cover group-hover:scale-[1.03] transition-transform duration-300"
          loading="lazy"
        />
        {discount > 0 && (
          <span className="mono absolute top-3 left-3 text-[11px] font-semibold uppercase tracking-wide px-2 py-1 rounded-full bg-surface border border-line">
            -{discount}%
          </span>
        )}
      </div>
      <div className="p-4 pb-[18px] flex flex-col gap-1.5 flex-1">
        <div className="text-[15.5px] font-semibold font-display leading-snug line-clamp-2">{p.name}</div>
        {p.description && <div className="text-[13px] text-ink-muted leading-relaxed line-clamp-2 flex-1">{p.description}</div>}
        <div className="mt-auto pt-2.5 flex items-center justify-between gap-2">
          <span className="mono text-[15.5px] font-semibold">
            {configurable && <span className="text-xs text-ink-muted font-normal mr-0.5">{t('product.from')}</span>}
            <span className={special ? 'text-accent' : ''}>{formatPrice(special ? p.specialPrice : p.price)}</span>
          </span>
          {special && <span className="mono text-xs text-ink-muted line-through">{formatPrice(p.price)}</span>}
        </div>
        {configurable && <div className="text-xs text-ink-muted">{t('product.configurable')}</div>}
      </div>
    </Link>
  )
}
