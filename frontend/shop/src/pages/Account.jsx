import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { api, setToken } from '../api.js'
import { useStore } from '../store.jsx'

export default function Account() {
  const { t } = useTranslation()
  const { user, setUser, lang, formatPrice } = useStore()
  const [profile, setProfile] = useState(null)
  const [addresses, setAddresses] = useState([])
  const [orders, setOrders] = useState([])
  const [tab, setTab] = useState('profile')
  const navigate = useNavigate()

  useEffect(() => {
    if (!user) {
      navigate('/login')
      return
    }
    api('/account').then((d) => {
      setProfile(d.customer)
      setAddresses(d.addresses || [])
    })
    api('/account/orders?lang=' + lang).then(setOrders)
  }, [user, lang])

  function logout() {
    setToken('')
    setUser(null)
    navigate('/')
  }

  if (!user) return null

  return (
    <div className="max-w-4xl mx-auto">
      <div className="flex items-center justify-between mb-4">
        <h1 className="text-xl font-bold">{t('account.title')}</h1>
        <button onClick={logout} className="text-sm text-ink-muted hover:text-accent">{t('nav.logout')}</button>
      </div>

      <div className="flex gap-2 mb-4 border-b">
        {[
          ['profile', t('account.profileTab')],
          ['addresses', t('account.addressTab')],
          ['orders', t('account.ordersTab')],
        ].map(([k, label]) => (
          <button
            key={k}
            onClick={() => setTab(k)}
            className={`px-4 py-2 text-sm border-b-2 ${tab === k ? 'border-primary text-primary' : 'border-transparent text-ink-muted hover:text-ink'}`}
          >
            {label}
          </button>
        ))}
      </div>

      {tab === 'profile' && profile && (
        <ProfileTab profile={profile} onSaved={setProfile} />
      )}
      {tab === 'addresses' && (
        <AddressTab addresses={addresses} onChanged={setAddresses} />
      )}
      {tab === 'orders' && (
        <div className="space-y-3">
          {orders.length === 0 && (
            <div className="bg-surface border border-line rounded-lg p-8 text-center text-ink-muted">{t('account.noOrders')}</div>
          )}
          {orders.map((o) => (
            <Link key={o.id} to={`/account/orders/${o.id}`} className="block bg-surface border border-line rounded-lg p-4 hover:border-primary">
              <div className="flex justify-between items-center">
                <div>
                  <div className="font-medium">{o.orderNo}</div>
                  <div className="text-xs text-ink-muted mt-0.5">{new Date(o.dateAdded).toLocaleString()}</div>
                </div>
                <div className="text-right">
                  <OrderStatusBadge status={o.orderStatusId} />
                  <div className="font-semibold mt-1">{formatPrice(o.total)}</div>
                </div>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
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
  return (
    <span className={`text-xs px-2 py-0.5 rounded-full ${map[status] || 'bg-muted'}`}>
      {t('orderStatus.' + status)}
    </span>
  )
}

function ProfileTab({ profile, onSaved }) {
  const { t } = useTranslation()
  const [form, setForm] = useState({
    firstname: profile.firstname, lastname: profile.lastname, telephone: profile.telephone,
  })
  const [saved, setSaved] = useState(false)

  function save(e) {
    e.preventDefault()
    api('/account', { method: 'PUT', body: JSON.stringify(form) }).then((d) => {
      onSaved(d.customer)
      setSaved(true)
      setTimeout(() => setSaved(false), 1500)
    })
  }

  const inputCls = 'w-full border rounded px-3 py-2 text-sm'
  return (
    <form onSubmit={save} className="bg-surface border border-line rounded-lg p-4 max-w-md space-y-3">
      <div className="text-sm text-ink-muted">{profile.email}</div>
      <input value={form.firstname} onChange={(e) => setForm({ ...form, firstname: e.target.value })} placeholder={t('account.firstname')} className={inputCls} />
      <input value={form.lastname} onChange={(e) => setForm({ ...form, lastname: e.target.value })} placeholder={t('account.lastname')} className={inputCls} />
      <input value={form.telephone} onChange={(e) => setForm({ ...form, telephone: e.target.value })} placeholder={t('account.phone')} className={inputCls} />
      <button className="bg-primary text-white px-6 py-2 rounded-md text-sm hover:bg-primary-dark cursor-pointer">{t('account.save')}</button>
      {saved && <span className="text-sm text-green-600 ml-2">{t('account.saved')}</span>}
    </form>
  )
}

function AddressTab({ addresses, onChanged }) {
  const { t } = useTranslation()
  const [form, setForm] = useState({ firstname: '', lastname: '', address1: '', city: '', province: '', postcode: '', country: '中国' })
  const inputCls = 'w-full border rounded px-3 py-2 text-sm'

  function add(e) {
    e.preventDefault()
    api('/account/addresses', { method: 'POST', body: JSON.stringify(form) }).then(() => {
      setForm({ firstname: '', lastname: '', address1: '', city: '', province: '', postcode: '', country: '中国' })
      api('/account').then((d) => onChanged(d.addresses || []))
    })
  }

  function remove(id) {
    api('/account/addresses/' + id, { method: 'DELETE' }).then(() => {
      api('/account').then((d) => onChanged(d.addresses || []))
    })
  }

  return (
    <div className="grid md:grid-cols-2 gap-4">
      <form onSubmit={add} className="bg-surface border border-line rounded-lg p-4 space-y-2">
        <div className="font-medium text-sm mb-1">{t('account.addAddress')}</div>
        <div className="grid grid-cols-2 gap-2">
          <input required value={form.firstname} onChange={(e) => setForm({ ...form, firstname: e.target.value })} placeholder={t('account.firstname')} className={inputCls} />
          <input required value={form.lastname} onChange={(e) => setForm({ ...form, lastname: e.target.value })} placeholder={t('account.lastname')} className={inputCls} />
        </div>
        <input required value={form.address1} onChange={(e) => setForm({ ...form, address1: e.target.value })} placeholder={t('checkout.address1')} className={inputCls} />
        <div className="grid grid-cols-3 gap-2">
          <input required value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} placeholder={t('checkout.city')} className={inputCls} />
          <input value={form.province} onChange={(e) => setForm({ ...form, province: e.target.value })} placeholder={t('checkout.province')} className={inputCls} />
          <input value={form.postcode} onChange={(e) => setForm({ ...form, postcode: e.target.value })} placeholder={t('checkout.postcode')} className={inputCls} />
        </div>
        <button className="w-full bg-primary text-white py-2 rounded-md text-sm hover:bg-primary-dark cursor-pointer">{t('account.addAddress')}</button>
      </form>

      <div className="space-y-2">
        {addresses.map((a) => (
          <div key={a.id} className="bg-surface border border-line rounded-lg p-4 text-sm flex justify-between items-start">
            <div>
              <div className="font-medium">{a.firstname} {a.lastname}</div>
              <div className="text-ink-muted mt-0.5">{a.address1}, {a.city} {a.province}</div>
            </div>
            <button onClick={() => remove(a.id)} className="text-ink-muted hover:text-accent">✕</button>
          </div>
        ))}
      </div>
    </div>
  )
}
