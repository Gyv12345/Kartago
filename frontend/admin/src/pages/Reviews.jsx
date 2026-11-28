import { useEffect, useState } from 'react'
import { Button, Select, Space, Table, Tag, message } from 'antd'
import { api } from '../api.js'

export default function Reviews() {
  const [items, setItems] = useState([])
  const [pending, setPending] = useState('1')

  function load() {
    api('/reviews?pending=' + pending).then(setItems)
  }
  useEffect(load, [pending])

  async function update(id, approved) {
    await api('/reviews/' + id + '/status', { method: 'POST', body: { approved } })
    message.success(approved ? '已通过' : '已拒绝')
    load()
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '商品ID', dataIndex: 'productId', width: 80 },
    { title: '评价人', dataIndex: 'author', width: 120 },
    { title: '内容', dataIndex: 'text', ellipsis: true },
    {
      title: '评分', dataIndex: 'rating', width: 110,
      render: (v) => <span className="text-amber-500">{'★'.repeat(v)}{'☆'.repeat(5 - v)}</span>,
    },
    {
      title: '状态', dataIndex: 'status', width: 90,
      render: (v) => <Tag color={v ? 'green' : 'gold'}>{v ? '已通过' : '待审核'}</Tag>,
    },
    {
      title: '操作', width: 160,
      render: (_, r) =>
        r.status ? (
          <Button size="small" onClick={() => update(r.id, false)}>下架</Button>
        ) : (
          <Space>
            <Button size="small" type="primary" onClick={() => update(r.id, true)}>通过</Button>
            <Button size="small" danger onClick={() => update(r.id, false)}>拒绝</Button>
          </Space>
        ),
    },
  ]

  return (
    <div>
      <div className="flex justify-between items-center mb-4">
        <div className="text-sm text-gray-500">OpenCart 评价默认进审核队列，通过后前台可见</div>
        <Select
          value={pending}
          style={{ width: 130 }}
          onChange={setPending}
          options={[
            { value: '1', label: '待审核' },
            { value: '0', label: '全部' },
          ]}
        />
      </div>
      <Table rowKey="id" columns={columns} dataSource={items} pagination={false} />
    </div>
  )
}
