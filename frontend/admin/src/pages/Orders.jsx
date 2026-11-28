import { useEffect, useState } from 'react'
import { Drawer, Input, Select, Table, message } from 'antd'
import { api } from '../api.js'

export default function Orders() {
  const [data, setData] = useState({ items: [], total: 0 })
  const [page, setPage] = useState(1)
  const [status, setStatus] = useState('')
  const [kw, setKw] = useState('')
  const [detail, setDetail] = useState(null)

  function load() {
    api('/orders?page=' + page + '&limit=10&status=' + status + '&q=' + kw).then(setData)
  }
  useEffect(load, [page, status, kw])

  const STATUS = { 1: '待付款', 2: '处理中', 3: '已发货', 5: '已完成', 7: '已取消', 11: '已退款' }
  const STATUS_COLOR = {
    1: 'gold', 2: 'blue', 3: 'geekblue', 5: 'green', 7: 'default', 11: 'purple',
  }

  async function openDetail(id) {
    setDetail(await api('/orders/' + id))
  }

  async function changeStatus(id, statusId) {
    await api('/orders/' + id + '/status', { method: 'POST', body: { statusId, comment: '后台更新' } })
    message.success('状态已更新')
    setDetail(null)
    load()
  }

  const columns = [
    { title: '订单号', dataIndex: 'orderNo', width: 190 },
    { title: '客户', dataIndex: 'email', width: 180 },
    { title: '总额', dataIndex: 'total', width: 110, align: 'right', render: (v) => <span className="font-data">¥{Number(v).toFixed(2)}</span> },
    {
      title: '状态', dataIndex: 'orderStatusId', width: 100,
      render: (v) => <Select
        size="small"
        value={v}
        style={{ width: 90 }}
        onChange={(s) => changeStatus(r.id, s)}
        options={Object.entries(STATUS).map(([k, label]) => ({ value: Number(k), label }))}
      />,
    },
    { title: '下单时间', dataIndex: 'dateAdded', width: 170, render: (v) => new Date(v).toLocaleString() },
    { title: '操作', render: (_, r) => <a onClick={() => openDetail(r.id)}>详情</a> },
  ]

  return (
    <div>
      <div className="flex gap-3 mb-4">
        <Input.Search placeholder="订单号/邮箱/客户" onSearch={setKw} className="w-72" />
        <Select
          value={status || undefined}
          placeholder="全部状态"
          allowClear
          style={{ width: 140 }}
          onChange={setStatus}
          options={Object.entries(STATUS).map(([k, label]) => ({ value: String(k), label }))}
        />
      </div>
      <Table rowKey="id" columns={columns} dataSource={data.items} pagination={{ current: page, total: data.total, pageSize: 10, onChange: setPage }} />

      <Drawer title={detail ? detail.order.orderNo : ''} open={!!detail} onClose={() => setDetail(null)} width={640}>
        {detail && (
          <div className="space-y-4 text-sm">
            <div className="grid grid-cols-2 gap-2">
              <div>客户: {detail.order.firstname} {detail.order.lastname}</div>
              <div>电话: {detail.order.telephone}</div>
              <div>支付: {detail.order.paymentMethod}</div>
              <div>状态: {STATUS[detail.order.orderStatusId]}</div>
            </div>
            <div className="bg-gray-50 rounded p-3">
              <div className="text-gray-500 mb-1">收货地址</div>
              {detail.order.shippingAddress}
            </div>
            <Table
              size="small"
              rowKey="id"
              pagination={false}
              columns={[
                { title: '商品', render: (_, r) => <div>{r.name} {r.options?.length > 0 && <span className="text-gray-400">({r.options.map((o) => o.name + ':' + o.value).join(', ')})</span>}</div> },
                { title: '单价', dataIndex: 'price', width: 90, align: 'right', render: (v) => <span className="font-data">¥{Number(v).toFixed(2)}</span> },
                { title: '数量', dataIndex: 'quantity', width: 70, align: 'right' },
                { title: '小计', dataIndex: 'total', width: 100, align: 'right', render: (v) => <span className="font-data">¥{Number(v).toFixed(2)}</span> },
              ]}
              dataSource={detail.products}
            />
            <div className="bg-gray-50 rounded p-3">
              {detail.totals.map((t) => (
                <div key={t.code} className={`flex justify-between py-0.5 ${t.code === 'total' ? 'font-bold' : ''} ${Number(t.value) < 0 ? 'text-green-600' : ''}`}>
                  <span>{t.title}</span>
                  <span className="font-data">{Number(t.value) < 0 ? '-' : ''}¥{Math.abs(Number(t.value)).toFixed(2)}</span>
                </div>
              ))}
            </div>
            <div>
              <div className="text-gray-500 mb-1">状态流水</div>
              <div className="space-y-1">
                {detail.history.map((h) => (
                  <div key={h.id} className="flex gap-2 text-xs">
                    <span className="text-gray-400">{new Date(h.dateAdded).toLocaleString()}</span>
                    <span className="font-medium">{STATUS[h.orderStatusId]}</span>
                    <span className="text-gray-500">{h.comment}</span>
                  </div>
                ))}
              </div>
            </div>
            <div className="flex gap-2 border-t pt-3">
              <span>变更状态:</span>
              <Select
                size="small"
                style={{ width: 120 }}
                placeholder="选择状态"
                onChange={(s) => changeStatus(detail.order.id, s)}
                options={Object.entries(STATUS).map(([k, label]) => ({ value: Number(k), label }))}
              />
            </div>
          </div>
        )}
      </Drawer>
    </div>
  )
}
