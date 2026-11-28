import { useEffect, useState } from 'react'
import { Button, Card, Col, Form, Input, InputNumber, Modal, Popconfirm, Row, Switch, Table, message } from 'antd'
import { api } from '../api.js'

export default function Settings() {
  const [settings, setSettings] = useState({})
  const [form] = Form.useForm()
  const [currencies, setCurrencies] = useState([])
  const [users, setUsers] = useState([])
  const [addUserOpen, setAddUserOpen] = useState(false)
  const [userForm] = Form.useForm()
  const [theme, setTheme] = useState('blue')
  const [subscribers, setSubscribers] = useState([])

  // OpenCart-style storefront themes; keys match the shop's [data-theme] values
  const THEMES = [
    { key: 'lv', name: '极简奢华 LV', colors: ['#ffffff', '#1a1a1a', '#9a7b2d'] },
    { key: 'blue', name: '海洋蓝', colors: ['#2563eb', '#eff6ff', '#111827'] },
    { key: 'green', name: '新鲜绿', colors: ['#059669', '#ecfdf5', '#0f172a'] },
    { key: 'dark', name: '暗夜黑', colors: ['#0f172a', '#1e293b', '#60a5fa'] },
    { key: 'warm', name: '活力橙', colors: ['#ea580c', '#fff7ed', '#1c1917'] },
  ]

  function load() {
    api('/settings').then((s) => {
      setSettings(s)
      setTheme(s.config_theme || 'blue')
      form.setFieldsValue({
        config_name: s.config_name,
        config_meta_title: s.config_meta_title,
        whatsapp_number: s.whatsapp_number || '',
        shipping_flat_rate: Number(s.shipping_flat_rate),
        shipping_free_threshold: Number(s.shipping_free_threshold),
        report_low_stock_threshold: Number(s.report_low_stock_threshold),
      })
    })
    api('/currencies').then(setCurrencies)
    api('/users').then(setUsers)
    api('/subscribers').then(setSubscribers)
  }
  useEffect(load, [])

  async function saveSettings() {
    const v = form.getFieldsValue()
    await api('/settings', {
      method: 'PUT',
      body: {
        config_name: v.config_name || '',
        config_meta_title: v.config_meta_title || '',
        config_theme: theme,
        whatsapp_number: (v.whatsapp_number || '').replace(/[^0-9]/g, ''),
        shipping_flat_rate: String(v.shipping_flat_rate ?? ''),
        shipping_free_threshold: String(v.shipping_free_threshold ?? ''),
        report_low_stock_threshold: String(v.report_low_stock_threshold ?? ''),
      },
    })
    message.success('已保存，商城刷新后生效')
    load()
  }

  async function switchTheme(key) {
    setTheme(key)
    await api('/settings', { method: 'PUT', body: { config_theme: key } })
    message.success('主题已切换，商城刷新后生效')
  }

  async function saveRate(id, value) {
    await api('/currencies/' + id, { method: 'PUT', body: { value } })
    message.success('汇率已更新')
    load()
  }

  async function addUser() {
    const v = await userForm.validateFields()
    await api('/users', { method: 'POST', body: v })
    message.success('管理员已创建')
    setAddUserOpen(false)
    userForm.resetFields()
    load()
  }

  const editableRate = (r) => (
    <InputNumber
      size="small"
      defaultValue={Number(r.value)}
      precision={4}
      style={{ width: 110 }}
      onBlur={(e) => {
        const v = Number(e.target.value)
        if (v > 0 && v !== Number(r.value)) saveRate(r.id, v)
      }}
    />
  )

  return (
    <Row gutter={[16, 16]}>
      <Col span={24}>
        <Card title="商城主题（保存后前台刷新生效）" className="mb-4">
          <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
            {THEMES.map((th) => (
              <button
                key={th.key}
                onClick={() => switchTheme(th.key)}
                className={`border-2 rounded-lg p-3 text-left cursor-pointer transition-all ${theme === th.key ? 'border-blue-500 ring-2 ring-blue-200' : 'border-gray-200 hover:border-gray-400'}`}
              >
                <div className="flex gap-1 mb-2">
                  {th.colors.map((c) => (
                    <span key={c} className="w-8 h-8 rounded" style={{ background: c }} />
                  ))}
                </div>
                <div className="text-sm font-medium">{th.name}</div>
                <div className="text-xs text-gray-400">data-theme="{th.key}"</div>
                {theme === th.key && <div className="text-xs text-blue-500 font-medium mt-1">✓ 当前主题</div>}
              </button>
            ))}
          </div>
        </Card>
      </Col>
      <Col span={12}>
        <Card title="店铺设置" className="mb-4">
          <Form form={form} layout="vertical" onFinish={saveSettings}>
            <Form.Item name="config_name" label="店铺名称"><Input /></Form.Item>
            <Form.Item name="config_meta_title" label="SEO 标题"><Input /></Form.Item>
            <Form.Item
              name="whatsapp_number"
              label="WhatsApp 客服号码（国际格式，仅数字，如 8613800000000）"
              extra="买家选择 WhatsApp 支付后，订单页将引导跳转 wa.me 该号码"
            >
              <Input placeholder="8613800000000" />
            </Form.Item>
            <div className="grid grid-cols-3 gap-3">
              <Form.Item name="shipping_flat_rate" label="固定运费"><InputNumber className="!w-full" min={0} /></Form.Item>
              <Form.Item name="shipping_free_threshold" label="免邮门槛"><InputNumber className="!w-full" min={0} /></Form.Item>
              <Form.Item name="report_low_stock_threshold" label="低库存阈值"><InputNumber className="!w-full" min={0} /></Form.Item>
            </div>
            <Button type="primary" htmlType="submit">保存设置</Button>
          </Form>
        </Card>

        <PaymentMethodsCard />

        <Card title="管理员账号">
          <div className="flex justify-end mb-2">
            <Button size="small" onClick={() => setAddUserOpen(true)}>新增管理员</Button>
          </div>
          <Table
            size="small"
            rowKey="id"
            pagination={false}
            columns={[
              { title: 'ID', dataIndex: 'id', width: 50 },
              { title: '用户名', dataIndex: 'username' },
              { title: '邮箱', dataIndex: 'email' },
            ]}
            dataSource={users}
          />
        </Card>
      </Col>

      <Col span={12}>
        <Card title="币种与汇率（OpenCart currencies 表，展示换算用）" className="mb-4">
          <Table
            size="small"
            rowKey="id"
            pagination={false}
            columns={[
              { title: '币种', dataIndex: 'code', width: 70 },
              { title: '名称', dataIndex: 'title' },
              { title: '汇率', render: editableRate },
              { title: '默认', dataIndex: 'isDefault', width: 70, render: (v) => (v ? '✓' : '') },
            ]}
            dataSource={currencies}
          />
        </Card>

        <LanguagesCard />

        <Card title={`营销订阅（最近 ${subscribers.length} 条）`}>
          <Table
            size="small"
            rowKey="id"
            pagination={false}
            columns={[
              { title: '邮箱', dataIndex: 'email', render: (v) => v || '-' },
              { title: '手机', dataIndex: 'phone', render: (v) => v || '-' },
              { title: '来源', dataIndex: 'source', width: 70 },
              { title: '时间', dataIndex: 'createdAt', width: 150, render: (v) => new Date(v).toLocaleString() },
            ]}
            dataSource={subscribers}
          />
        </Card>
      </Col>

      <Modal
        title="新增管理员"
        open={addUserOpen}
        onOk={addUser}
        onCancel={() => setAddUserOpen(false)}
      >
        <Form form={userForm} layout="vertical">
          <Form.Item name="username" label="用户名" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="password" label="密码" rules={[{ required: true, min: 6 }]}><Input.Password /></Form.Item>
          <Form.Item name="email" label="邮箱"><Input /></Form.Item>
        </Form>
      </Modal>
    </Row>
  )
}

// Editable payment-method list: settings key "payment_methods", enforced
// at order placement (disabled codes are rejected server-side).
function PaymentMethodsCard() {
  const [list, setList] = useState([])
  const [addOpen, setAddOpen] = useState(false)
  const [code, setCode] = useState('')

  useEffect(() => { api('/payment_methods').then(setList) }, [])

  function patch(i, k, v) {
    setList((l) => l.map((m, j) => (j === i ? { ...m, [k]: v } : m)))
  }

  async function save() {
    const saved = await api('/payment_methods', { method: 'PUT', body: list })
    setList(saved)
    message.success('支付方式已保存')
  }

  function addMethod() {
    const c = code.trim().toLowerCase().replace(/[^a-z0-9_]/g, '')
    if (!c) return
    if (list.some((m) => m.code === c)) { message.warning('代码已存在'); return }
    setList([...list, { code: c, enabled: true, sort: list.length + 1, nameZh: c, nameEn: c, descZh: '', descEn: '' }])
    setCode('')
    setAddOpen(false)
  }

  return (
    <Card
      title="支付方式（结算页展示，停用后下单校验一并拦截）"
      className="mb-4"
      extra={
        <div className="flex gap-2">
          <Button size="small" onClick={() => setAddOpen(true)}>新增</Button>
          <Button size="small" type="primary" onClick={save}>保存</Button>
        </div>
      }
    >
      <Table
        size="small"
        rowKey="code"
        pagination={false}
        dataSource={list}
        columns={[
          { title: '排序', width: 64, render: (_, r, i) => (
            <InputNumber size="small" min={1} value={r.sort} onChange={(v) => patch(i, 'sort', v || 1)} /> ) },
          { title: '启用', width: 56, render: (_, r, i) => (
            <Switch size="small" checked={r.enabled} onChange={(v) => patch(i, 'enabled', v)} /> ) },
          { title: '代码', dataIndex: 'code', width: 110, render: (v) => <code className="text-xs">{v}</code> },
          { title: '名称（中 / EN）', render: (_, r, i) => (
            <div className="grid grid-cols-2 gap-1">
              <Input size="small" value={r.nameZh} onChange={(e) => patch(i, 'nameZh', e.target.value)} placeholder="中文名" />
              <Input size="small" value={r.nameEn} onChange={(e) => patch(i, 'nameEn', e.target.value)} placeholder="English" />
            </div> ) },
          { title: '说明（中 / EN）', render: (_, r, i) => (
            <div className="grid grid-cols-2 gap-1">
              <Input size="small" value={r.descZh} onChange={(e) => patch(i, 'descZh', e.target.value)} placeholder="结算页说明" />
              <Input size="small" value={r.descEn} onChange={(e) => patch(i, 'descEn', e.target.value)} placeholder="Checkout note" />
            </div> ) },
        ]}
      />
      <Modal title="新增支付方式" open={addOpen} onOk={addMethod} onCancel={() => setAddOpen(false)}>
        <Input value={code} onChange={(e) => setCode(e.target.value)} placeholder="代码，如 stripe / paypal（下单时 paymentCode）" />
        <div className="text-xs text-gray-400 mt-2">保存前可继续在表格里填写中英文名称与说明。</div>
      </Modal>
    </Card>
  )
}

// Language management: enable/disable changes what the storefront boot
// payload (/api/v1/meta) exposes — disabling hides it from the language
// selector. Languages are never deleted (descriptions reference ids).
function LanguagesCard() {
  const [list, setList] = useState([])
  const [addOpen, setAddOpen] = useState(false)
  const [form] = Form.useForm()

  function load() { api('/languages').then(setList) }
  useEffect(load, [])

  async function toggle(r, status) {
    await api('/languages/' + r.id, { method: 'PUT', body: { ...r, status } })
    message.success(status ? `已启用 ${r.name}` : `已停用 ${r.name}（前台语言选择器不再显示）`)
    load()
  }

  async function addLanguage() {
    const v = await form.validateFields()
    try {
      await api('/languages', { method: 'POST', body: { ...v, status: true, sortOrder: list.length + 1 } })
      message.success('语言已添加（新语言需在商品/分类里补充对应译文）')
      setAddOpen(false)
      form.resetFields()
      load()
    } catch (e) { message.error(e.message) }
  }

  return (
    <Card
      title="多语言（启用后前台语言选择器可见）"
      className="mb-4"
      extra={<Button size="small" onClick={() => setAddOpen(true)}>新增语言</Button>}
    >
      <Table
        size="small"
        rowKey="id"
        pagination={false}
        dataSource={list}
        columns={[
          { title: 'ID', dataIndex: 'id', width: 50 },
          { title: '代码', dataIndex: 'code', width: 90, render: (v) => <code className="text-xs">{v}</code> },
          { title: '名称', dataIndex: 'name' },
          { title: '默认', dataIndex: 'isDefault', width: 60, render: (v) => (v ? '✓' : '') },
          { title: '启用', dataIndex: 'status', width: 60, render: (_, r) => (
            <Switch size="small" checked={r.status} onChange={(v) => toggle(r, v)} /> ) },
        ]}
      />
      <Modal title="新增语言" open={addOpen} onOk={addLanguage} onCancel={() => setAddOpen(false)}>
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="路由代码（如 ja-jp）" rules={[{ required: true }]}><Input placeholder="ja-jp" /></Form.Item>
          <Form.Item name="name" label="显示名称（如 日本語）" rules={[{ required: true }]}><Input placeholder="日本語" /></Form.Item>
          <Form.Item name="locale" label="Locale（如 ja_JP，可留空）"><Input placeholder="ja_JP" /></Form.Item>
        </Form>
      </Modal>
    </Card>
  )
}
