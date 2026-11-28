import { useState } from 'react'
import { Button, Card, Form, Input, message } from 'antd'
import { api, setToken } from '../api.js'

export default function Login() {
  const [loading, setLoading] = useState(false)

  async function onFinish(values) {
    setLoading(true)
    try {
      const d = await api('/login', { method: 'POST', body: values })
      setToken(d.token)
      window.location.href = '/'
    } catch (e) {
      message.error(e.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-[#0f172a]">
      <div className="w-full max-w-sm px-4">
        <div className="text-center mb-6">
          <div className="inline-flex items-center justify-center gap-2 text-white mb-2">
            <div className="w-9 h-9 bg-[#D97706] flex items-center justify-center font-bold">G</div>
            <span className="text-xl font-bold tracking-wide">Kartago Console</span>
          </div>
          <div className="text-xs text-white/40 tracking-widest">AI STUDIO OPERATIONS</div>
        </div>
        <Card className="shadow-xl" styles={{ body: { padding: 20 } }}>
          <Form onFinish={onFinish} layout="vertical" size="middle">
            <Form.Item name="username" label="用户名" rules={[{ required: true }]}>
              <Input placeholder="admin" />
            </Form.Item>
            <Form.Item name="password" label="密码" rules={[{ required: true }]}>
              <Input.Password placeholder="••••••••" />
            </Form.Item>
            <Button type="primary" htmlType="submit" block loading={loading}>
              登录
            </Button>
          </Form>
          <div className="text-xs text-gray-400 mt-3 text-center">演示账号 admin / admin123</div>
        </Card>
      </div>
    </div>
  )
}
