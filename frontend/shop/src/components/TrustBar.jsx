import { useTranslation } from 'react-i18next'
import { useStore } from '../store.jsx'

// Trust strip, prototype style: one hairline row, four equal cells with
// internal dividers — replaces the old staggered card grid.
export default function TrustBar() {
  const { t } = useTranslation()
  const { formatPrice } = useStore()
  const items = ['shipping', 'whatsapp', 'returns', 'quality']
  return (
    <section className="bg-surface border-y border-line" aria-label="Store guarantees">
      <div className="max-w-[1240px] mx-auto grid grid-cols-2 md:grid-cols-4">
        {items.map((k, i) => (
          <div
            key={k}
            className={[
              'flex gap-3 items-start px-5 py-[22px]',
              'border-t border-line',
              i % 2 === 1 && 'border-l',
              'md:border-t-0',
              i > 0 && 'md:border-l',
            ].filter(Boolean).join(' ')}
          >
            <TrustIcon kind={k} />
            <div>
              <div className="text-sm font-semibold font-display">
                {k === 'quality' ? t('trust.quality', { price: formatPrice(50) }) : t('trust.' + k)}
              </div>
              <div className="text-[12.5px] text-ink-muted mt-0.5">{t('trust.' + k + 'Sub')}</div>
            </div>
          </div>
        ))}
      </div>
    </section>
  )
}

function TrustIcon({ kind }) {
  const cls = 'w-[18px] h-[18px] shrink-0 mt-0.5'
  switch (kind) {
    case 'shipping':
      return (
        <svg className={cls} fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" viewBox="0 0 24 24">
          <path d="M21 8 12 3 3 8v8l9 5 9-5V8Z" /><path d="m3.3 8.5 8.7 5 8.7-5M12 13.5V21" />
        </svg>
      )
    case 'whatsapp':
      return (
        <svg className={cls} fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" viewBox="0 0 24 24">
          <path d="M3 12a9 9 0 1 0 3-6.7L3 8" /><path d="M3 3v5h5" /><path d="m9 12 2.5 2.5L16 10" />
        </svg>
      )
    case 'returns':
      return (
        <svg className={cls} fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" viewBox="0 0 24 24">
          <path d="M12 2 4 5v6c0 5 3.4 9.4 8 11 4.6-1.6 8-6 8-11V5l-8-3Z" /><path d="m9 12 2.5 2.5L16 10" />
        </svg>
      )
    case 'quality':
      return (
        <svg className={cls} fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" viewBox="0 0 24 24">
          <rect x="4" y="10" width="16" height="11" rx="2" /><path d="M8 10V7a4 4 0 0 1 8 0v3" />
        </svg>
      )
    default:
      return null
  }
}
