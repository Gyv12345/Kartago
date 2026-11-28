import { useEffect, useState } from 'react'
import { Button, Drawer, Form, Input, InputNumber, Popconfirm, Select, Space, Switch, Table, message } from 'antd'
import { api } from '../api.js'

export default function Coupons() {
  const [items, setItems] = useState([])
  const [editing, setEditing] = useState(null)
  const [form] = Form.useForm()

  function load() {
    api('/coupons').then(setItems)
  }
  useEffect(load, [])

  async function save() {
    const values = await form.validateFields()
    const body = { ...values, id: values.id || undefined }
    if (values.id) {
      await api('/coupons/' + values.id, { method: 'PUT', body })
    } else {
      await api('/coupons', { method: 'POST', body })
    }
    message.success('已保存')
    setEditing(null)
    load()
  }

  async function remove(id) {
    await api('/coupons/' + id, { method: 'DELETE' })
    message.success('已删除')
    load()
  }

  function openEditor(record) {
    if (record) {
      form.setFieldsValue({
        id: record.id, name: record.name, code: record.code,
        type: record.type, discount: Number(record.discount),
        total: Number(record.total), logged: record.logged,
        shipping: record.shipping, status: record.status, validDays: 30,
      })
    } else {
      form.resetFields()
      form.setFieldsValue({ type: 'percent', status: true, validDays: 30, total: 0 })
    }
    setEditing(record || {})
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '名称', dataIndex: 'name' },
    { title: '兑换码', dataIndex: 'code', width: 120, render: (v) => <code className="bg-gray-100 px-2 py-0.5 rounded">{v}</code> },
    {
      title: '类型', dataIndex: 'type', width: 110,
      render: (v, r) => v === 'percent' ? r.discount + '%' : '减 ¥' + Number(r.discount).toFixed(0),
    },
    { title: '门槛', dataIndex: 'total', width: 100, render: (v) => '满 ¥' + Number(v).toFixed(0) },
    { title: '需登录', dataIndex: 'logged', width: 80, render: (v) => (v ? '是' : '否') },
    { title: '已用', dataIndex: 'totalUsed', width: 70 },
    { title: '启用', dataIndex: 'status', width: 80, render: (v) => <Switch size="small" checked={v} disabled /> },
    {
      title: '操作',
      render: (_, r) => (
        <Space>
          <a onClick={() => openEditor(r)}>编辑</a>
          <Popconfirm title="确认删除?" onConfirm={() => remove(r.id)}>
            <a className="text-red-500">删除</a>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div className="flex justify-between items-center mb-4">
        <div className="text-sm text-gray-500">OpenCart coupon 语义：percent/fixed + 满减门槛 + 需登录限制</div>
        <Button type="primary" onClick={() => openEditor(null)}>新增优惠券</Button>
      </div>
      <Table rowKey="id" columns={columns} dataSource={items} pagination={false} />

      <Drawer
        title={editing?.id ? '编辑优惠券 #' + editing.id : '新增优惠券'}
        open={!!editing}
        onClose={() => setEditing(null)}
        width={480}
        extra={<Button type="primary" onClick={save}>保存</Button>}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="id" hidden><Input /></Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="code" label="兑换码" rules={[{ required: true }]}><Input placeholder="NEW10" /></Form.Item>
          <div className="grid grid-cols-2 gap-3">
            <Form.Item name="type" label="类型" rules={[{ required: true }]}>
              <Select options={[{ value: 'percent', label: '百分比' }, { value: 'fixed', label: '固定金额' }]} />
            </Form.Item>
            <Form.Item name="discount" label="优惠值" rules={[{ required: true }]}>
              <InputNumber className="!w-full" min={0} />
            </Form.Item>
          </div>
          <Form.Item name="total" label="最低订单金额"><InputNumber className="!w-full" min={0} /></Form.Item>
          <Form.Item name="validDays" label="有效期(天)"><InputNumber className="!w-full" min={1} /></Form.Item>
          <div className="grid grid-cols-2 gap-3">
            <Form.Item name="logged" label="仅登录可用" valuePropName="checked"><Switch /></Form.Item>
            <Form.Item name="status" label="启用" valuePropName="checked"><Switch /></Form.Item>
          </div>
        </Form>
      </Drawer>
    </div>
  )
}
