import { useEffect, useState } from 'react'
import { Button, Select, Space, Table, Tag, message } from 'antd'
import { api } from '../api.js'

const STATUS = { pending: '待审核', approved: '已同意', rejected: '已拒绝', refunded: '已退款', closed: '已关闭' }
const NEXT = {
  pending: [{ s: 'approved', c: 'blue' }, { s: 'rejected', c: 'red' }],
  approved: [{ s: 'refunded', c: 'green' }],
}

export default function Returns() {
  const [items, setItems] = useState([])
  const [status, setStatus] = useState('pending')

  function load() {
    api('/returns?status=' + (status || '')).then(setItems)
  }
  useEffect(load, [status])

  async function update(id, s) {
    await api('/returns/' + id + '/status', { method: 'POST', body: { status: s } })
    message.success('已更新为 ' + STATUS[s])
    load()
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '订单号', dataIndex: 'orderNo', width: 190 },
    { title: '商品', dataIndex: 'productName' },
    { title: '数量', dataIndex: 'quantity', width: 60 },
    { title: '原因', dataIndex: 'reason', width: 130 },
    { title: '备注', dataIndex: 'comment', ellipsis: true },
    {
      title: '状态', dataIndex: 'status', width: 90,
      render: (v) => <Tag color={v === 'pending' ? 'gold' : v === 'refunded' ? 'green' : v === 'rejected' ? 'red' : 'blue'}>{STATUS[v]}</Tag>,
    },
    {
      title: '操作', width: 200,
      render: (_, r) => (
        <Space>
          {(NEXT[r.status] || []).map(({ s, c }) => (
            <Button key={s} size="small" type={c === 'red' ? 'default' : 'primary'} danger={c === 'red'} onClick={() => update(r.id, s)}>
              {STATUS[s]}
            </Button>
          ))}
          {r.status === 'refunded' && <Tag color="green">完成</Tag>}
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div className="flex justify-between items-center mb-4">
        <div className="text-sm text-gray-500">退货状态机: pending → approved/rejected → refunded</div>
        <Select
          value={status || undefined}
          placeholder="全部"
          allowClear
          style={{ width: 140 }}
          onChange={(v) => setStatus(v || '')}
          options={Object.entries(STATUS).map(([k, label]) => ({ value: k, label }))}
        />
      </div>
      <Table rowKey="id" columns={columns} dataSource={items} pagination={false} />
    </div>
  )
}
