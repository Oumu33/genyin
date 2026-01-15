import { useState, useEffect } from 'react'
import { Card, Table, Tag, Button, Space, Modal, Form, Input, Select, message } from 'antd'
import { PlusOutlined, ReloadOutlined, DeleteOutlined, CheckCircleOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { alertsApi } from '../services/alerts'

const Alerts: React.FC = () => {
  const [alerts, setAlerts] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const [createVisible, setCreateVisible] = useState(false)
  const [form] = Form.useForm()

  useEffect(() => {
    loadAlerts()
  }, [])

  const loadAlerts = async () => {
    setLoading(true)
    try {
      const data = await alertsApi.list() as any
      setAlerts(data.alerts)
    } catch (error) {
      console.error('Failed to load alerts:', error)
      message.error('加载告警失败')
    }
    setLoading(false)
  }

  const handleCreate = async (values: any) => {
    try {
      await alertsApi.create(values)
      message.success('创建告警成功')
      setCreateVisible(false)
      form.resetFields()
      loadAlerts()
    } catch (error) {
      console.error('Failed to create alert:', error)
      message.error('创建告警失败')
    }
  }

  const handleDelete = async (id: string) => {
    try {
      await alertsApi.delete(id)
      message.success('删除告警成功')
      loadAlerts()
    } catch (error) {
      console.error('Failed to delete alert:', error)
      message.error('删除告警失败')
    }
  }

  const handleResolve = async (id: string) => {
    try {
      await alertsApi.update(id, { enabled: false })
      message.success('解决告警成功')
      loadAlerts()
    } catch (error) {
      console.error('Failed to resolve alert:', error)
      message.error('解决告警失败')
    }
  }

  const columns: ColumnsType<any> = [
    {
      title: '告警名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
    {
      title: '严重程度',
      dataIndex: 'severity',
      key: 'severity',
      render: (severity: string) => {
        const color = severity === 'critical' ? 'red' : severity === 'warning' ? 'orange' : 'blue'
        const text = severity === 'critical' ? '严重' : severity === 'warning' ? '警告' : '信息'
        return <Tag color={color}>{text}</Tag>
      },
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const color = status === 'firing' ? 'red' : status === 'resolved' ? 'green' : 'default'
        const text = status === 'firing' ? '触发中' : status === 'resolved' ? '已解决' : '已静默'
        return <Tag color={color}>{text}</Tag>
      },
    },
    {
      title: '开始时间',
      dataIndex: 'starts_at',
      key: 'starts_at',
      render: (time: string) => new Date(time).toLocaleString(),
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <Space size="small">
          {record.status === 'firing' && (
            <Button
              type="link"
              icon={<CheckCircleOutlined />}
              onClick={() => handleResolve(record.id)}
            >
              解决
            </Button>
          )}
          <Button
            type="link"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDelete(record.id)}
          >
            删除
          </Button>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <Card
        title="告警管理"
        bordered={false}
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={loadAlerts} loading={loading}>
              刷新
            </Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateVisible(true)}>
              创建告警
            </Button>
          </Space>
        }
      >
        <Table
          columns={columns}
          dataSource={alerts}
          loading={loading}
          rowKey="id"
          pagination={{
            pageSize: 20,
            showSizeChanger: true,
            showTotal: (total) => `共 ${total} 条告警`,
          }}
        />
      </Card>

      <Modal
        title="创建告警"
        open={createVisible}
        onCancel={() => setCreateVisible(false)}
        onOk={() => form.submit()}
        width={600}
      >
        <Form form={form} layout="vertical" onFinish={handleCreate}>
          <Form.Item
            name="name"
            label="告警名称"
            rules={[{ required: true, message: '请输入告警名称' }]}
          >
            <Input placeholder="输入告警名称" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="输入告警描述" rows={3} />
          </Form.Item>
          <Form.Item
            name="query"
            label="查询语句"
            rules={[{ required: true, message: '请输入查询语句' }]}
          >
            <Input placeholder="输入 Prometheus 查询语句" />
          </Form.Item>
          <Form.Item
            name="severity"
            label="严重程度"
            rules={[{ required: true, message: '请选择严重程度' }]}
          >
            <Select placeholder="选择严重程度">
              <Select.Option value="critical">严重</Select.Option>
              <Select.Option value="warning">警告</Select.Option>
              <Select.Option value="info">信息</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default Alerts