import { useEffect, useRef, useState } from 'react'
import { Card, Col, Row, Select, Table } from 'antd'
import * as echarts from 'echarts'
import { api } from '../api.js'

export default function Reports() {
  const [days, setDays] = useState(30)
  const [sales, setSales] = useState([])
  const [viewed, setViewed] = useState([])
  const [lowStock, setLowStock] = useState([])
  const chartRef = useRef(null)

  useEffect(() => {
    api('/reports/sales?days=' + days).then(setSales)
  }, [days])

  useEffect(() => {
    api('/reports/viewed').then(setViewed)
    api('/reports/low-stock').then(setLowStock)
  }, [])

  useEffect(() => {
    if (!sales.length || !chartRef.current) return
    const chart = echarts.init(chartRef.current)
    chart.setOption({
      tooltip: { trigger: 'axis' },
      xAxis: { type: 'category', data: sales.map((r) => r.date.slice(5)) },
      yAxis: { type: 'value', name: '销售额' },
      series: [{ name: '销售额', type: 'bar', data: sales.map((r) => Number(r.sales)) }],
    })
    return () => chart.dispose()
  }, [sales])

  const viewedCols = [
    { title: '排名', width: 60, render: (_, __, i) => <span className="font-data">{i + 1}</span> },
    { title: '商品', dataIndex: 'name' },
    { title: '型号', dataIndex: 'model', width: 120 },
    { title: '浏览量', dataIndex: 'viewed', width: 100, align: 'right', render: (v) => <span className="font-data">{v}</span> },
    { title: '价格', dataIndex: 'price', width: 110, align: 'right', render: (v) => <span className="font-data">¥{Number(v).toFixed(2)}</span> },
  ]

  const lowStockCols = [
    { title: '商品', dataIndex: 'name' },
    { title: '型号', dataIndex: 'model', width: 120 },
    { title: '库存', dataIndex: 'quantity', width: 80, align: 'right', render: (v) => <span className="text-red-500 font-medium font-data">{v}</span> },
    { title: '价格', dataIndex: 'price', width: 110, align: 'right', render: (v) => <span className="font-data">¥{Number(v).toFixed(2)}</span> },
  ]

  return (
    <div className="space-y-4">
      <Card
        title="日销售额"
        extra={
          <Select value={days} onChange={setDays} style={{ width: 130 }} options={[
            { value: 7, label: '近7天' },
            { value: 30, label: '近30天' },
            { value: 90, label: '近90天' },
          ]} />
        }
      >
        <div ref={chartRef} style={{ height: 320 }} />
      </Card>

      <Row gutter={[16, 16]}>
        <Col span={12}>
          <Card title="商品浏览排行">
            <Table size="small" rowKey="productId" columns={viewedCols} dataSource={viewed} pagination={false} />
          </Card>
        </Col>
        <Col span={12}>
          <Card title="低库存预警">
            <Table size="small" rowKey="productId" columns={lowStockCols} dataSource={lowStock} pagination={false} />
          </Card>
        </Col>
      </Row>
    </div>
  )
}
