import { useState } from 'react'
import { Card, Form, Input, Button, DatePicker, Select, Table, Tag, Space } from 'antd'
import { SearchOutlined, FilterOutlined } from '@ant-design/icons'
import dayjs from 'dayjs'
import type { ColumnsType } from 'antd/es/table'

const Logs: React.FC = () => {
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  const [logs, setLogs] = useState<any[]>([])

  const handleQuery = async (values: any) => {
    setLoading(true)
    // TODO: Call API to query logs
    console.log('Query logs:', values)

    // Mock data
    const mockLogs = [
      {
        key: '1',
        timestamp: '2024-01-15 10:30:15',
        level: 'ERROR',
        message: 'Connection timeout to database',
        labels: { service: 'api', instance: 'server-01' },
      },
      {
        key: '2',
        timestamp: '2024-01-15 10:30:10',
        level: 'WARN',
        message: 'High memory usage detected',
        labels: { service: 'api', instance: 'server-01' },
      },
      {
        key: '3',
        timestamp: '2024-01-15 10:30:05',
        level: 'INFO',
        message: 'Request processed successfully',
        labels: { service: 'api', instance: 'server-01' },
      },
      {
        key: '4',
        timestamp: '2024-01-15 10:30:00',
        level: 'ERROR',
        message: 'Failed to connect to external service',
        labels: { service: 'worker', instance: 'server-02' },
      },
    ]

    setLogs(mockLogs)
    setLoading(false)
  }

  const columns: ColumnsType<any> = [
    {
      title: '时间',
      dataIndex: 'timestamp',
      key: 'timestamp',
      width: 180,
    },
    {
      title: '级别',
      dataIndex: 'level',
      key: 'level',
      width: 100,
      render: (level: string) => {
        const color = level === 'ERROR' ? 'red' : level === 'WARN' ? 'orange' : 'green'
        return <Tag color={color}>{level}</Tag>
      },
    },
    {
      title: '消息',
      dataIndex: 'message',
      key: 'message',
      ellipsis: true,
    },
    {
      title: '标签',
      dataIndex: 'labels',
      key: 'labels',
      render: (labels: Record<string, string>) => (
        <Space size={[0, 8]} wrap>
          {Object.entries(labels).map(([key, value]) => (
            <Tag key={key} color="blue">
              {key}={value}
            </Tag>
          ))}
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Card title="日志查询" bordered={false} style={{ marginBottom: 16 }}>
        <Form
          form={form}
          layout="inline"
          onFinish={handleQuery}
          initialValues={{
            query: '{job="api"}',
            timeRange: [dayjs().subtract(1, 'hour'), dayjs()],
          }}
        >
          <Form.Item name="query" label="查询语句">
            <Input
              placeholder="输入 LogQL 查询语句"
              style={{ width: 300 }}
            />
          </Form.Item>
          <Form.Item name="timeRange" label="时间范围">
            <DatePicker.RangePicker showTime style={{ width: 300 }} />
          </Form.Item>
          <Form.Item name="limit" label="限制">
            <Select style={{ width: 120 }} defaultValue="100">
              <Select.Option value="50">50 条</Select.Option>
              <Select.Option value="100">100 条</Select.Option>
              <Select.Option value="500">500 条</Select.Option>
              <Select.Option value="1000">1000 条</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" icon={<SearchOutlined />} loading={loading}>
              查询
            </Button>
          </Form.Item>
          <Form.Item>
            <Button icon={<FilterOutlined />}>高级过滤</Button>
          </Form.Item>
        </Form>
      </Card>

      <Card title="日志结果" bordered={false}>
        <Table
          columns={columns}
          dataSource={logs}
          loading={loading}
          pagination={{
            pageSize: 20,
            showSizeChanger: true,
            showTotal: (total) => `共 ${total} 条日志`,
          }}
        />
      </Card>
    </div>
  )
}

export default Logs