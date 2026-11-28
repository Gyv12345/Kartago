import { useEffect, useState } from 'react'
import { Button, Drawer, Form, Input, InputNumber, Popconfirm, Select, Space, Switch, Table, TreeSelect, Upload, message } from 'antd'
import { UploadOutlined } from '@ant-design/icons'
import { api, upload } from '../api.js'

export default function Products() {
  const [data, setData] = useState({ items: [], total: 0 })
  const [page, setPage] = useState(1)
  const [kw, setKw] = useState('')
  const [editing, setEditing] = useState(null)
  const [form] = Form.useForm()
  const [cats, setCats] = useState([])
  const [makers, setMakers] = useState([])

  function load() {
    api('/products?page=' + page + '&limit=10&q=' + kw).then(setData)
  }
  useEffect(load, [page, kw])
  useEffect(() => {
    api('/categories').then((items) => setCats(items))
    api('/manufacturers').then(setMakers)
  }, [])

  // flat admin API → real tree for TreeSelect (parent expandable)
  const zhName = (c) => c.descriptions?.find((d) => d.languageId === 1)?.name || String(c.id)
  const catTree = cats
    .filter((c) => !c.parentId)
    .map((c) => ({
      value: c.id,
      title: zhName(c),
      children: cats
        .filter((k) => String(k.parentId) === String(c.id))
        .map((k) => ({ value: k.id, title: zhName(k) })),
    }))

  async function openEditor(record) {
    if (record) {
      const p = await api('/products/' + record.id)
      const zh = p.descriptions.find((d) => d.languageId === 1) || {}
      const en = p.descriptions.find((d) => d.languageId === 2) || {}
      form.setFieldsValue({
        id: p.id, model: p.model, quantity: p.quantity, price: Number(p.price),
        status: p.status, image: p.image, manufacturerId: p.manufacturerId,
        categoryIds: (p.categories || []).map((c) => c.id),
        nameZh: zh.name, descZh: zh.description, nameEn: en.name, descEn: en.description,
        nameTw: p.descriptions.find((d) => d.languageId === 3)?.name || '',
        descTw: p.descriptions.find((d) => d.languageId === 3)?.description || '',
      })
    } else {
      form.resetFields()
      form.setFieldsValue({ quantity: 0, status: true, categoryIds: [] })
    }
    setEditing(record || {})
  }

  async function save() {
    const values = await form.validateFields()
    const payload = { ...values, manufacturerId: values.manufacturerId || null }
    if (values.id) {
      await api('/products/' + values.id, { method: 'PUT', body: payload })
    } else {
      await api('/products', { method: 'POST', body: payload })
    }
    message.success('已保存')
    setEditing(null)
    load()
  }

  async function remove(id) {
    await api('/products/' + id, { method: 'DELETE' })
    message.success('已删除')
    load()
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    {
      title: '图片', dataIndex: 'image', width: 70,
      render: (img) => <img src={img} alt="" className="w-10 h-10 rounded object-cover" />,
    },
    {
      title: '名称', dataIndex: 'descriptions',
      render: (descs) => descs?.find((d) => d.languageId === 1)?.name || '-',
    },
    { title: '型号', dataIndex: 'model', width: 130 },
    { title: '价格', dataIndex: 'price', width: 110, align: 'right', render: (v) => <span className="font-data">¥{Number(v).toFixed(2)}</span> },
    { title: '库存', dataIndex: 'quantity', width: 80, align: 'right', render: (v) => <span className={`font-data ${v <= 5 ? 'text-red-500 font-medium' : ''}`}>{v}</span> },
    {
      title: '上架', dataIndex: 'status', width: 80,
      render: (v, r) => (
        <Switch
          size="small"
          checked={v}
          onChange={async (on) => {
            await api('/products/' + r.id, {
              method: 'PUT',
              body: {
                model: r.model,
                quantity: r.quantity,
                price: Number(r.price),
                status: on,
                image: r.image,
                manufacturerId: r.manufacturerId,
                categoryIds: (r.categories || []).map((c) => c.id),
                nameZh: r.descriptions.find((d) => d.languageId === 1)?.name || '',
                descZh: r.descriptions.find((d) => d.languageId === 1)?.description || '',
                nameEn: r.descriptions.find((d) => d.languageId === 2)?.name || '',
                descEn: r.descriptions.find((d) => d.languageId === 2)?.description || '',
                nameTw: r.descriptions.find((d) => d.languageId === 3)?.name || '',
                descTw: r.descriptions.find((d) => d.languageId === 3)?.description || '',
              },
            })
            load()
          }}
        />
      ),
    },
    {
      title: '操作', width: 140,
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
        <Input.Search placeholder="搜索名称/型号" onSearch={setKw} className="w-72" />
        <Button type="primary" onClick={() => openEditor(null)}>新增商品</Button>
      </div>
      <Table
        rowKey="id"
        columns={columns}
        dataSource={data.items}
        pagination={{ current: page, total: data.total, pageSize: 10, onChange: setPage }}
      />

      <Drawer
        title={editing?.id ? '编辑商品 #' + editing.id : '新增商品'}
        open={!!editing}
        onClose={() => setEditing(null)}
        width={560}
        extra={<Button type="primary" onClick={save}>保存</Button>}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="id" hidden><Input /></Form.Item>
          <Form.Item name="model" label="型号" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="nameZh" label="名称(中文)" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="descZh" label="描述(中文)"><Input.TextArea rows={3} /></Form.Item>
          <Form.Item name="nameEn" label="Name (EN)"><Input /></Form.Item>
          <Form.Item name="descEn" label="Description (EN)"><Input.TextArea rows={2} /></Form.Item>
          <Form.Item name="nameTw" label="名稱(繁體)"><Input /></Form.Item>
          <Form.Item name="descTw" label="描述(繁體)"><Input.TextArea rows={2} /></Form.Item>
          <div className="grid grid-cols-2 gap-3">
            <Form.Item name="price" label="价格" rules={[{ required: true }]}>
              <InputNumber className="!w-full" min={0} precision={2} />
            </Form.Item>
            <Form.Item name="quantity" label="库存">
              <InputNumber className="!w-full" min={0} />
            </Form.Item>
          </div>
          <Form.Item name="manufacturerId" label="品牌">
            <Select allowClear placeholder="选择品牌" options={makers.map((m) => ({
              value: m.id,
              label: m.descriptions?.find((d) => d.languageId === 1)?.name || m.name,
            }))} />
          </Form.Item>
          <Form.Item name="categoryIds" label="分类">
            <TreeSelect
              treeData={catTree}
              treeDefaultExpandAll
              multiple
              placeholder="选择分类（客厅 → 沙发…）"
            />
          </Form.Item>
          <Form.Item name="image" label="主图 URL"><Input placeholder="/uploads/catalog/xxx.png" /></Form.Item>
          <Form.Item label="上传图片">
            <Upload
              showUploadList={false}
              customRequest={async ({ file, onSuccess }) => {
                const d = await upload(file)
                form.setFieldsValue({ image: d.url })
                message.success('已上传: ' + d.url)
                onSuccess(d)
              }}
            >
              <Button icon={<UploadOutlined />}>上传图片</Button>
            </Upload>
          </Form.Item>
          <Form.Item name="status" label="上架" valuePropName="checked"><Switch /></Form.Item>
        </Form>
      </Drawer>
    </div>
  )
}
