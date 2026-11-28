import { useEffect, useState } from 'react'
import { Drawer, Input, Table } from 'antd'
import { api } from '../api.js'

const STATUS = { 1: '待付款', 2: '处理中', 3: '已发货', 5: '已完成', 7: '已取消', 11: '已退款' }

export default function Customers() {
  const [data, setData] = useState({ items: [], total: 0 })
  const [page, setPage] = useState(1)
  const [kw, setKw] = useState('')
  const [detail, setDetail] = useState(null)

  function load() {
    api('/customers?page=' + page + '&limit=10&q=' + kw).then(setData)
  }
  useEffect(load, [page, kw])

  async function openDetail(id) {
    setDetail(await api('/customers/' + id))
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '姓名', dataIndex: 'firstname', render: (_, r) => r.firstname + ' ' + r.lastname },
    { title: '邮箱', dataIndex: 'email' },
    { title: '电话', dataIndex: 'telephone', width: 130 },
    { title: '订单数', dataIndex: 'orderCount', width: 80 },
    { title: '注册时间', dataIndex: 'createdAt', width: 170, render: (v) => new Date(v).toLocaleString() },
    { title: '操作', render: (_, r) => <a onClick={() => openDetail(r.id)}>详情</a> },
  ]

  return (
    <div>
      <Input.Search placeholder="搜索邮箱/姓名" onSearch={setKw} className="w-72 mb-4" />
      <Table rowKey="id" columns={columns} dataSource={data.items} pagination={{ current: page, total: data.total, pageSize: 10, onChange: setPage }} />

      <Drawer title={detail ? detail.customer.email : ''} open={!!detail} onClose={() => setDetail(null)} width={560}>
        {detail && (
          <div className="space-y-4 text-sm">
            <div className="grid grid-cols-2 gap-2">
              <div>姓名: {detail.customer.firstname} {detail.customer.lastname}</div>
              <div>电话: {detail.customer.telephone || '-'}</div>
              <div>注册: {new Date(detail.customer.createdAt).toLocaleString()}</div>
              <div>状态: {detail.customer.status ? '正常' : '禁用'}</div>
            </div>
            <div>
              <div className="font-medium mb-2">地址簿 ({detail.addresses.length})</div>
              {detail.addresses.map((a) => (
                <div key={a.id} className="bg-gray-50 rounded p-2 mb-1">
                  {a.firstname} {a.lastname} · {a.address1}, {a.city}
                </div>
              ))}
              {detail.addresses.length === 0 && <div className="text-gray-400">无地址</div>}
            </div>
            <div>
              <div className="font-medium mb-2">最近订单</div>
              {detail.orders.map((o) => (
                <div key={o.id} className="flex justify-between py-1 border-b last:border-0">
                  <span>{o.orderNo}</span>
                  <span>{STATUS[o.orderStatusId]}</span>
                  <span>¥{Number(o.total).toFixed(2)}</span>
                </div>
              ))}
              {detail.orders.length === 0 && <div className="text-gray-400">无订单</div>}
            </div>
          </div>
        )}
      </Drawer>
    </div>
  )
}
