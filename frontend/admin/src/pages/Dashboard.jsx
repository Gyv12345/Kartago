import { useEffect, useState } from 'react'
import { Card, Col, Row, Statistic } from 'antd'
import {
  DollarOutlined, ShoppingOutlined, UserOutlined, ClockCircleOutlined,
  ArrowUpOutlined,
} from '@ant-design/icons'
import * as echarts from 'echarts'
import { api } from '../api.js'

// KPI card with icon chip + tabular numerals
function KpiCard({ icon, tint, title, value, precision, prefix, sub }) {
  return (
    <Card styles={{ body: { padding: 14 } }}>
      <div className="flex items-start gap-3">
        <div className={`w-10 h-10 rounded flex items-center justify-center text-lg ${tint}`}>{icon}</div>
        <div className="flex-1 min-w-0">
          <div className="text-xs text-gray-500">{title}</div>
          <div className="font-data text-xl font-semibold text-gray-800 leading-tight">
            {prefix}{typeof value === 'number' ? value.toLocaleString('en-US', { minimumFractionDigits: precision || 0, maximumFractionDigits: precision || 0 }) : value}
          </div>
          {sub && <div className="text-xs text-gray-400 mt-0.5">{sub}</div>}
        </div>
      </div>
    </Card>
  )
}

export default function Dashboard() {
  const [data, setData] = useState(null)

  useEffect(() => {
    api('/dashboard').then(setData)
  }, [])

  useEffect(() => {
    if (!data?.trend) return
    const chart = echarts.init(document.getElementById('trend-chart'))
    chart.setOption({
      tooltip: { trigger: 'axis' },
      grid: { left: 48, right: 16, top: 28, bottom: 24 },
      xAxis: { type: 'category', data: data.trend.map((r) => r.date.slice(5)) },
      yAxis: [
        { type: 'value', name: '销售额', splitLine: { lineStyle: { color: '#eef2f7' } } },
        { type: 'value', name: '订单数', minInterval: 1, splitLine: { show: false } },
      ],
      series: [
        {
          name: '销售额', type: 'line', smooth: true, symbol: 'circle', symbolSize: 5,
          data: data.trend.map((r) => Number(r.sales)),
          lineStyle: { width: 2.5, color: '#1E40AF' },
          itemStyle: { color: '#1E40AF' },
          areaStyle: { color: 'rgba(30,64,175,0.08)' },
        },
        { name: '订单数', type: 'bar', yAxisIndex: 1, barWidth: 14, data: data.trend.map((r) => r.orders), itemStyle: { color: '#D97706', borderRadius: [2, 2, 0, 0] } },
      ],
    })
    const onResize = () => chart.resize()
    window.addEventListener('resize', onResize)
    return () => {
      window.removeEventListener('resize', onResize)
      chart.dispose()
    }
  }, [data])

  if (!data) return <div className="text-gray-400 py-20 text-center">loading…</div>

  return (
    <div>
      <Row gutter={[12, 12]}>
        <Col span={6}>
          <KpiCard
            icon={<DollarOutlined />} tint="bg-blue-50 text-blue-800"
            title="总销售额 (30天)" value={Number(data.totalSales)} precision={2} prefix="¥"
            sub={<><ArrowUpOutlined className="text-emerald-500" /> 持续增长中</>}
          />
        </Col>
        <Col span={6}>
          <KpiCard
            icon={<ShoppingOutlined />} tint="bg-amber-50 text-amber-700"
            title="总订单" value={data.totalOrders}
            sub={`今日 ${data.ordersToday} 单`}
          />
        </Col>
        <Col span={6}>
          <KpiCard
            icon={<UserOutlined />} tint="bg-emerald-50 text-emerald-700"
            title="注册客户" value={data.totalCustomers}
            sub="累计"
          />
        </Col>
        <Col span={6}>
          <KpiCard
            icon={<ClockCircleOutlined />} tint="bg-violet-50 text-violet-700"
            title="今日订单" value={data.ordersToday}
            sub="实时统计"
          />
        </Col>
      </Row>

      <Row gutter={[12, 12]} className="mt-3">
        <Col span={16}>
          <Card title="近 30 天销售趋势" styles={{ body: { padding: '8px 12px' } }}>
            <div id="trend-chart" style={{ height: 320 }} />
          </Card>
        </Col>
        <Col span={8}>
          <Card title="待办事项" styles={{ body: { padding: 12 } }}>
            <div className="space-y-2 text-sm">
              {[
                { label: '待处理退换货', count: data.pendingReturns, href: '/returns', tone: 'bg-amber-50 text-amber-700' },
                { label: '待审核评价', count: data.pendingReviews, href: '/reviews', tone: 'bg-blue-50 text-blue-700' },
              ].map(({ label, count, href, tone }) => (
                <a key={href} href={href} className="flex justify-between items-center p-3 rounded hover:opacity-80 transition-opacity cursor-pointer">
                  <span className={`${tone} px-2 py-0.5 rounded text-xs font-medium`}>{label}</span>
                  <span className={`font-data text-lg font-semibold ${count > 0 ? 'text-red-500' : 'text-gray-300'}`}>{count}</span>
                </a>
              ))}
              <div className="flex justify-between items-center p-3">
                <span className="bg-red-50 text-red-600 px-2 py-0.5 rounded text-xs font-medium">低库存预警</span>
                <a href="/reports" className="text-xs text-blue-700 hover:underline">查看报表 →</a>
              </div>
            </div>
          </Card>
        </Col>
      </Row>
    </div>
  )
}
