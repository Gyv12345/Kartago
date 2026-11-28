import { useEffect, useState } from 'react'
import { useParams, useSearchParams, Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api } from '../api.js'
import { useStore } from '../store.jsx'
import ReturnLine from '../components/ReturnLine.jsx'

export default function OrderDetail() {
  const { id } = useParams()
  const [sp] = useSearchParams()
  const { t } = useTranslation()
  const { lang, formatPrice } = useStore()
  const [data, setData] = useState(null)

  useEffect(() => {
    api('/account/orders/' + id + '?lang=' + lang).then(setData).catch(() => setData(undefined))
  }, [id, lang])

  if (!data) return <div className="text-ink-muted py-20 text-center">loading…</div>
  if (data === undefined) return <div className="text-ink-muted py-20 text-center">404</div>

  const o = data.order
  const created = sp.get('created') === '1'
  const statusMap = { 1: '待付款', 2: '处理中', 3: '已发货', 5: '已完成', 7: '已取消', 11: '已退款' }

  return (
    <div className="max-w-3xl mx-auto">
      {created && (
        <div className="bg-emerald-400/10 border border-emerald-400/40 text-emerald-600 rounded-lg p-4 mb-4">
          <div className="font-medium">🎉 {t('checkout.successTitle')}</div>
          <div className="text-sm mt-1">{t('checkout.successBody')}</div>
        </div>
      )}

      <div className="flex justify-between items-center mb-4">
        <h1 className="text-xl font-bold">{o.orderNo}</h1>
        <OrderStatusBadge status={o.orderStatusId} />
      </div>

      <div className="bg-surface border border-line rounded-lg p-4 text-sm space-y-1 mb-4">
        <div className="flex justify-between"><span className="text-ink-muted">{t('order.payment')}</span><span>{o.paymentMethod}</span></div>
        <div className="flex justify-between"><span className="text-ink-muted">{t('order.shipTo')}</span><span>{o.firstname} {o.lastname} · {o.telephone}</span></div>
        <div className="flex justify-between"><span className="text-ink-muted">{t('order.address')}</span><span className="text-right max-w-md">{o.shippingAddress}</span></div>
        {o.comment && <div className="flex justify-between"><span className="text-ink-muted">{t('order.comment')}</span><span>{o.comment}</span></div>}
      </div>

      <div className="bg-surface border border-line rounded-lg divide-y mb-4">
        {data.products.map((p) => (
          <div key={p.id} className="p-4 text-sm">
            <div className="flex justify-between">
              <div>
                {p.name} × {p.quantity}
                <div className="text-xs text-ink-muted">{p.model}</div>
              </div>
              <div className="font-medium">{formatPrice(p.total)}</div>
            </div>
            {o.orderStatusId !== 1 && o.orderStatusId !== 7 && (
              <div className="mt-2">
                <ReturnLine line={p} />
              </div>
            )}
          </div>
        ))}
      </div>

      <div className="bg-surface border border-line rounded-lg p-4 text-sm mb-4">
        {data.totals.map((row) => (
          <div key={row.code} className={`flex justify-between py-0.5 ${row.code === 'total' ? 'font-bold text-base' : ''} ${row.code === 'coupon' ? 'text-green-600' : ''}`}>
            <span>{row.title}</span>
            <span>{Number(row.value) < 0 ? '-' + formatPrice(-Number(row.value)) : formatPrice(row.value)}</span>
          </div>
        ))}
      </div>

      <div className="bg-surface border border-line rounded-lg p-4">
        <div className="font-medium text-sm mb-2">{t('order.history')}</div>
        <div className="space-y-2">
          {data.history.map((h) => (
            <div key={h.id} className="text-sm flex gap-3 items-baseline">
              <span className="text-xs text-ink-muted w-36">{new Date(h.dateAdded).toLocaleString()}</span>
              <StatusBadgeInline status={h.orderStatusId} />
              {h.comment && <span className="text-ink-muted text-xs">{h.comment}</span>}
            </div>
          ))}
        </div>
      </div>

      {o.orderStatusId === 1 && o.paymentCode === 'whatsapp' && <WhatsAppCTA order={o} />}

      {o.orderStatusId === 1 && (
        <div className="mt-4 flex gap-2">
          <button
            onClick={() => api('/orders/' + o.id + '/cancel', { method: 'POST' }).then(() => window.location.reload())}
            className="border border-line text-ink-muted px-5 py-2 rounded-md text-sm hover:bg-muted cursor-pointer"
          >
            {t('order.cancel')}
          </button>
          <Link to="/search" className="text-primary text-sm px-3 py-2">{t('home.shopNow')} →</Link>
        </div>
      )}
    </div>
  )
}

// "Pay via WhatsApp": opens wa.me with a prefilled order summary.
function WhatsAppCTA({ order }) {
  const { t } = useTranslation()
  const { meta, formatPrice } = useStore()
  const number = (meta?.settings?.whatsapp_number || '').replace(/[^0-9]/g, '')
  if (!number) return null

  const text = encodeURIComponent(
    t('order.waMessage', {
      orderNo: order.orderNo,
      total: formatPrice(order.total),
      name: order.firstname + ' ' + order.lastname,
    }),
  )
  return (
    <a
      href={`https://wa.me/${number}?text=${text}`}
      target="_blank"
      rel="noopener noreferrer"
      className="mt-4 flex items-center justify-center gap-2 bg-[#25D366] text-white px-5 py-3 rounded-md font-medium hover:opacity-90 transition-opacity"
    >
      <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 24 24">
        <path d="M17.472 14.382c-.297-.149-1.758-.867-2.03-.967-.273-.099-.471-.148-.67.15-.197.297-.767.966-.94 1.164-.173.199-.347.223-.644.075-.297-.15-1.255-.463-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.298-.347.446-.52.149-.174.198-.298.298-.497.099-.198.05-.371-.025-.52-.075-.149-.669-1.612-.916-2.207-.242-.579-.487-.5-.669-.51-.173-.008-.371-.01-.57-.01-.198 0-.52.074-.792.372-.272.297-1.04 1.016-1.04 2.479 0 1.462 1.065 2.875 1.213 3.074.149.198 2.096 3.2 5.077 4.487.709.306 1.262.489 1.694.625.712.227 1.36.195 1.871.118.571-.085 1.758-.719 2.006-1.413.248-.694.248-1.289.173-1.413-.074-.124-.272-.198-.57-.347m-5.421 7.403h-.004a9.87 9.87 0 01-5.031-1.378l-.361-.214-3.741.982.998-3.648-.235-.374a9.86 9.86 0 01-1.51-5.26c.001-5.45 4.436-9.884 9.888-9.884 2.64 0 5.122 1.03 6.988 2.898a9.825 9.825 0 012.893 6.994c-.003 5.45-4.437 9.884-9.885 9.884m8.413-18.297A11.815 11.815 0 0012.05 0C5.495 0 .16 5.335.157 11.892c0 2.096.547 4.142 1.588 5.945L.057 24l6.305-1.654a11.882 11.882 0 005.683 1.448h.005c6.554 0 11.89-5.335 11.893-11.893a11.821 11.821 0 00-3.48-8.413z" />
      </svg>
      {t('order.contactWhatsApp')}
    </a>
  )
}

function OrderStatusBadge({ status }) {
  const { t } = useTranslation()
  const map = {
    1: 'bg-amber-400/15 text-amber-500',
    2: 'bg-primary-soft text-primary',
    3: 'bg-primary-soft text-primary',
    5: 'bg-emerald-400/15 text-emerald-600',
    7: 'bg-muted text-ink-muted',
    11: 'bg-accent/10 text-accent',
  }
  return <span className={`text-xs px-2 py-0.5 rounded-full ${map[status]}`}>{t('orderStatus.' + status)}</span>
}

function StatusBadgeInline({ status }) {
  const { t } = useTranslation()
  const names = { 1: 'orderStatus.1', 2: 'orderStatus.2', 3: 'orderStatus.3', 5: 'orderStatus.5', 7: 'orderStatus.7', 11: 'orderStatus.11' }
  return <span className="text-xs font-medium">{t(names[status] || status)}</span>
}
