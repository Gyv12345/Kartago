import { useEffect, useState } from 'react'
import { Button, Drawer, Form, Input, InputNumber, Popconfirm, Select, Space, Switch, Table, message } from 'antd'
import { api } from '../api.js'

export default function Categories() {
  const [cats, setCats] = useState([])
  const [editing, setEditing] = useState(null)
  const [form] = Form.useForm()
  // brand management (bilingual, same manufacturer descriptions pattern)
  const [makers, setMakers] = useState([])
  const [makerEditing, setMakerEditing] = useState(null)
  const [makerForm] = Form.useForm()

  function load() {
    api('/categories').then(setCats)
    api('/manufacturers').then(setMakers)
  }
  useEffect(load, [])

  async function saveMaker() {
    const v = await makerForm.validateFields()
    const body = { id: v.id || undefined, nameZh: v.nameZh, nameEn: v.nameEn || '' }
    if (v.id) {
      await api('/manufacturers/' + v.id, { method: 'PUT', body })
    } else {
      await api('/manufacturers', { method: 'POST', body })
    }
    message.success('品牌已保存')
    setMakerEditing(null)
    makerForm.resetFields()
    api('/manufacturers').then(setMakers)
  }

  async function removeMaker(id) {
    await api('/manufacturers/' + id, { method: 'DELETE' })
    message.success('品牌已删除')
    api('/manufacturers').then(setMakers)
  }

  function openMakerEditor(record) {
    if (record) {
      const zh = record.descriptions?.find((d) => d.languageId === 1)?.name || ''
      const en = record.descriptions?.find((d) => d.languageId === 2)?.name || ''
      makerForm.setFieldsValue({ id: record.id, nameZh: zh, nameEn: en })
    } else {
      makerForm.resetFields()
    }
    setMakerEditing(record || {})
  }

  async function save() {
    const values = await form.validateFields()
    const body = { ...values, parentId: values.parentId || null }
    if (values.id) {
      await api('/categories/' + values.id, { method: 'PUT', body })
    } else {
      await api('/categories', { method: 'POST', body })
    }
    message.success('已保存')
    setEditing(null)
    load()
  }

  async function remove(id) {
    await api('/categories/' + id, { method: 'DELETE' })
    message.success('已删除')
    load()
  }

  async function openEditor(record) {
    if (record) {
      const zh = record.descriptions.find((d) => d.languageId === 1) || {}
      const en = record.descriptions.find((d) => d.languageId === 2) || {}
      form.setFieldsValue({
        id: record.id, parentId: record.parentId, sortOrder: record.sortOrder,
        status: record.status, top: record.top,
        nameZh: zh.name, descriptionZh: zh.description,
        nameEn: en.name, descriptionEn: en.description,
        nameTw: record.descriptions.find((d) => d.languageId === 3)?.name || '',
        descriptionTw: record.descriptions.find((d) => d.languageId === 3)?.description || '',
      })
    } else {
      form.resetFields()
      form.setFieldsValue({ status: true, sortOrder: 0 })
    }
    setEditing(record || {})
  }

  // tree-ordered rows: parent first, its children right after, indented
  const zhName = (c) => c.descriptions?.find((d) => d.languageId === 1)?.name || String(c.id)
  const ordered = []
  for (const top of cats.filter((c) => !c.parentId)) {
    ordered.push(top)
    ordered.push(...cats.filter((c) => String(c.parentId) === String(top.id)))
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60, render: (v) => <span className="font-data">{v}</span> },
    { title: '名称', render: (_, r) => (
        <span className={r.parentId ? 'pl-6 text-gray-600' : 'font-medium'}>
          {r.parentId && <span className="text-gray-300 mr-1">└</span>}
          {zhName(r)}
        </span>
      ),
    },
    {
      title: 'English', render: (_, r) => (
        <span className={r.parentId ? 'pl-6 text-gray-500' : ''}>
          {r.descriptions?.find((d) => d.languageId === 2)?.name || '-'}
        </span>
      ),
    },
    { title: '排序', dataIndex: 'sortOrder', width: 70 },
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

  const parentOptions = [
    { value: null, label: '顶级分类' },
    ...cats.filter((c) => !c.parentId).map((c) => ({
      value: c.id,
      label: c.descriptions.find((d) => d.languageId === 1)?.name || String(c.id),
    })),
  ]

  return (
    <div>
      <div className="flex justify-between items-center mb-4">
        <Input.Search placeholder="搜索分类" className="w-64" onSearch={() => {}} />
        <Button type="primary" onClick={() => openEditor(null)}>新增分类</Button>
      </div>
      <Table rowKey="id" columns={columns} dataSource={ordered} pagination={false} />

      <Drawer
        title={editing?.id ? '编辑分类 #' + editing.id : '新增分类'}
        open={!!editing}
        onClose={() => setEditing(null)}
        width={480}
        extra={<Button type="primary" onClick={save}>保存</Button>}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="id" hidden><Input /></Form.Item>
          <Form.Item name="parentId" label="父分类">
            <Select allowClear options={parentOptions} placeholder="顶级分类" />
          </Form.Item>
          <Form.Item name="nameZh" label="名称(中文)" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="descriptionZh" label="描述(中文)"><Input.TextArea rows={2} /></Form.Item>
          <Form.Item name="nameEn" label="Name (EN)"><Input /></Form.Item>
          <Form.Item name="descriptionEn" label="Description (EN)"><Input.TextArea rows={2} /></Form.Item>
          <Form.Item name="nameTw" label="名稱(繁體)"><Input /></Form.Item>
          <Form.Item name="descriptionTw" label="描述(繁體)"><Input.TextArea rows={2} /></Form.Item>
          <div className="grid grid-cols-2 gap-3">
            <Form.Item name="sortOrder" label="排序"><InputNumber className="!w-full" /></Form.Item>
            <Form.Item name="status" label="启用" valuePropName="checked"><Switch /></Form.Item>
          </div>
        </Form>
      </Drawer>

      {/* brand management (bilingual, manufacturer_descriptions) */}
      <div className="mt-8">
        <div className="flex justify-between items-center mb-3">
          <div className="text-sm text-gray-500">品牌管理 — 中文站显示中文名，英文站显示原名</div>
          <Button onClick={() => openMakerEditor(null)}>新增品牌</Button>
        </div>
        <Table
          size="small"
          rowKey="id"
          pagination={false}
          columns={[
            { title: 'ID', dataIndex: 'id', width: 60, render: (v) => <span className="font-data">{v}</span> },
            { title: '品牌(中文)', render: (_, r) => r.descriptions?.find((d) => d.languageId === 1)?.name || '-' },
            { title: 'Brand (EN)', render: (_, r) => r.descriptions?.find((d) => d.languageId === 2)?.name || '-' },
            {
              title: '操作', width: 140,
              render: (_, r) => (
                <Space>
                  <a onClick={() => openMakerEditor(r)}>编辑</a>
                  <Popconfirm title="删除后商品将失去该品牌归属，确认?" onConfirm={() => removeMaker(r.id)}>
                    <a className="text-red-500">删除</a>
                  </Popconfirm>
                </Space>
              ),
            },
          ]}
          dataSource={makers}
        />
      </div>

      <Drawer
        title={makerEditing?.id ? '编辑品牌 #' + makerEditing.id : '新增品牌'}
        open={!!makerEditing}
        onClose={() => setMakerEditing(null)}
        width={420}
        extra={<Button type="primary" onClick={saveMaker}>保存</Button>}
      >
        <Form form={makerForm} layout="vertical">
          <Form.Item name="id" hidden><Input /></Form.Item>
          <Form.Item name="nameZh" label="品牌名称(中文)" rules={[{ required: true }]}><Input placeholder="摩德纳 · 意式" /></Form.Item>
          <Form.Item name="nameEn" label="Brand Name (EN)"><Input placeholder="Modena Italia" /></Form.Item>
        </Form>
      </Drawer>
    </div>
  )
}
