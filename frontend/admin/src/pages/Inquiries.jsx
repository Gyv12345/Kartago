import { useEffect, useState } from 'react'
import { Button, Input, Select, Space, Table, Tag, message } from 'antd'
import { api } from '../api.js'

const STATUS_COLORS = { new: 'orange', contacted: 'blue', won: 'green', closed: 'default' }

export default function Inquiries() {
  const [items, setItems] = useState([])
  const [status, setStatus] = useState('')

  function load() {
    api('/inquiries' + (status ? '?status=' + status : '')).then(setItems)
  }
  useEffect(load, [status])

  async function change(id, v) {
    await api('/inquiries/' + id + '/status', { method: 'POST', body: { status: v } })
    message.success('已更新')
    load()
  }

  // expanded row: follow-up timeline + note composer
  function ExpandedRow({ record }) {
    const [notes, setNotes] = useState(null)
    const [draft, setDraft] = useState('')
    const [sending, setSending] = useState(false)

    function loadNotes() {
      api('/inquiries/' + record.id + '/notes').then(setNotes).catch(() => setNotes([]))
    }
    useEffect(loadNotes, [record.id])

    async function addNote() {
      if (!draft.trim()) return
      setSending(true)
      try {
        await api('/inquiries/' + record.id + '/notes', {
          method: 'POST',
          body: { author: 'admin', body: draft.trim() },
        })
        setDraft('')
        loadNotes()
        message.success('跟进已记录')
      } catch (e) {
        message.error(e.message)
      } finally {
        setSending(false)
      }
    }

    return (
      <div className="max-w-3xl py-1">
        <div className="text-xs text-gray-500 mb-2">
          需求原文：{record.message || '（无）'}
        </div>
        {notes === null ? (
          <div className="text-xs text-gray-400">加载跟进…</div>
        ) : notes.length === 0 ? (
          <div className="text-xs text-gray-400 mb-2">还没有跟进记录 —— 每次联系后记一笔，线索不会丢。</div>
        ) : (
          <div className="mb-2 space-y-1.5">
            {notes.map((n) => (
              <div key={n.id} className="border border-gray-200 rounded p-2 text-sm">
                <div className="flex justify-between text-xs text-gray-400 mb-0.5">
                  <span className={n.author === 'ai' ? 'text-violet-500 font-medium' : 'font-medium text-gray-600'}>
                    {n.author === 'ai' ? '🤖 AI 自动回复' : n.author}
                  </span>
                  <span className="font-data">{String(n.createdAt || '').slice(0, 16).replace('T', ' ')}</span>
                </div>
                <div className="whitespace-pre-wrap text-gray-700">{n.body}</div>
              </div>
            ))}
          </div>
        )}
        <div className="flex gap-2">
          <Input
            size="small"
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onPressEnter={addNote}
            placeholder="记录这次沟通：联系方式、聊了什么、下一步…"
          />
          <Button size="small" type="primary" loading={sending} onClick={addNote}>
            记录跟进
          </Button>
        </div>
      </div>
    )
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60, render: (v) => <span className="font-data">{v}</span> },
    { title: '称呼', dataIndex: 'name', width: 120 },
    { title: '联系方式', dataIndex: 'contact', width: 180 },
    { title: '关联案例', dataIndex: 'productId', width: 90, render: (v) => (v ? <span className="font-data">#{v}</span> : '-') },
    { title: '时间', dataIndex: 'createdAt', width: 150, render: (v) => <span className="font-data text-gray-500">{String(v || '').slice(0, 16).replace('T', ' ')}</span> },
    {
      title: '状态', width: 130,
      render: (_, r) => (
        <Select
          size="small"
          value={r.status}
          onChange={(v) => change(r.id, v)}
          options={[
            { value: 'new', label: '新线索' },
            { value: 'contacted', label: '已联系' },
            { value: 'won', label: '已成交' },
            { value: 'closed', label: '已关闭' },
          ]}
        />
      ),
    },
  ]

  return (
    <div>
      <div className="flex justify-between items-center mb-4">
        <Space>
          <Select
            value={status}
            onChange={setStatus}
            className="w-48"
            allowClear
            placeholder="全部状态"
            options={[
              { value: 'new', label: '新线索' },
              { value: 'contacted', label: '已联系' },
              { value: 'won', label: '已成交' },
              { value: 'closed', label: '已关闭' },
            ]}
          />
          <Tag color="volcano">点击行展开跟进时间线</Tag>
        </Space>
        <span className="text-sm text-gray-500">共 {items.length} 条</span>
      </div>
      <Table
        rowKey="id"
        columns={columns}
        dataSource={items}
        pagination={false}
        expandable={{
          expandedRowRender: (record) => <ExpandedRow record={record} />,
          rowExpandable: () => true,
        }}
      />
    </div>
  )
}
