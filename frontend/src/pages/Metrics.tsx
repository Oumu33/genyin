import { useState } from 'react'
import { Card, Form, Input, Button, DatePicker, Select, Table, Tag } from 'antd'
import { SearchOutlined } from '@ant-design/icons'
import ReactECharts from 'echarts-for-react'
import dayjs from 'dayjs'
import type { ColumnsType } from 'antd/es/table'

const Metrics: React.FC = () => {
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  const [chartData, setChartData] = useState<any>(null)

  const handleQuery = async (values: any) => {
    setLoading(true)
    // TODO: Call API to query metrics
    console.log('Query metrics:', values)

    // Mock data
    const mockData = {
      title: {
        text: values.query || 'CPU 使用率',
      },
      tooltip: {
        trigger: 'axis',
      },
      xAxis: {
        type: 'category',
        data: ['00:00', '04:00', '08:00', '12:00', '16:00', '20:00', '24:00'],
      },
      yAxis: {
        type: 'value',
      },
      series: [
        {
          name: values.query || 'CPU 使用率',
          type: 'line',
          data: [20, 32, 45, 60, 55, 40, 35],
          smooth: true,
        },
      ],
    }

    setChartData(mockData)
    setLoading(false)
  }

  const columns: ColumnsType<any> = [
    {
      title: '标签',
      dataIndex: 'labels',
      key: 'labels',
      render: (labels: Record<string, string>) => (
        <>
          {Object.entries(labels).map(([key, value]) => (
            <Tag key={key} color="blue">
              {key}={value}
            </Tag>
          ))}
        </>
      ),
    },
    {
      title: '当前值',
      dataIndex: 'value',
      key: 'value',
      render: (value: number) => <Tag color="green">{value}%</Tag>,
    },
    {
      title: '趋势',
      dataIndex: 'trend',
      key: 'trend',
      render: (trend: string) => (
        <Tag color={trend === 'up' ? 'red' : trend === 'down' ? 'green' : 'default'}>
          {trend === 'up' ? '上升' : trend === 'down' ? '下降' : '稳定'}
        </Tag>
      ),
    },
  ]

  return (
    <div>
      <Card title="指标查询" bordered={false} style={{ marginBottom: 16 }}>
        <Form
          form={form}
          layout="inline"
          onFinish={handleQuery}
          initialValues={{
            query: 'cpu_usage',
            timeRange: [dayjs().subtract(1, 'hour'), dayjs()],
          }}
        >
          <Form.Item name="query" label="查询语句">
            <Input
              placeholder="输入 Prometheus 查询语句"
              style={{ width: 300 }}
            />
          </Form.Item>
          <Form.Item name="timeRange" label="时间范围">
            <DatePicker.RangePicker showTime style={{ width: 300 }} />
          </Form.Item>
          <Form.Item name="step" label="步长">
            <Select style={{ width: 120 }} defaultValue="1m">
              <Select.Option value="1m">1 分钟</Select.Option>
              <Select.Option value="5m">5 分钟</Select.Option>
              <Select.Option value="15m">15 分钟</Select.Option>
              <Select.Option value="1h">1 小时</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" icon={<SearchOutlined />} loading={loading}>
              查询
            </Button>
          </Form.Item>
        </Form>
      </Card>

      {chartData && (
        <Card title="指标图表" bordered={false} style={{ marginBottom: 16 }}>
          <ReactECharts option={chartData} style={{ height: 400 }} />
        </Card>
      )}

      <Card title="指标详情" bordered={false}>
        <Table
          columns={columns}
          dataSource={[
            { key: '1', labels: { instance: 'server-01', job: 'node-exporter' }, value: 75, trend: 'up' },
            { key: '2', labels: { instance: 'server-02', job: 'node-exporter' }, value: 45, trend: 'down' },
            { key: '3', labels: { instance: 'server-03', job: 'node-exporter' }, value: 60, trend: 'stable' },
          ]}
          pagination={false}
        />
      </Card>
    </div>
  )
}

export default Metrics