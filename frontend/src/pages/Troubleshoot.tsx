import { useState } from 'react'
import { Card, Form, Input, DatePicker, Button, Steps, Result, Alert, Space, Descriptions, Tag } from 'antd'
import { SearchOutlined, CheckCircleOutlined, ExclamationCircleOutlined } from '@ant-design/icons'
import dayjs from 'dayjs'
import { troubleshootApi } from '../services/troubleshoot'

const { Step } = Steps

const Troubleshoot: React.FC = () => {
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  const [currentStep, setCurrentStep] = useState(0)
  const [result, setResult] = useState<any>(null)

  const handleAnalyze = async (values: any) => {
    setLoading(true)
    try {
      const data = await troubleshootApi.analyze({
        start_time: values.timeRange[0].toISOString(),
        end_time: values.timeRange[1].toISOString(),
        device_id: values.deviceId,
        query: values.query,
        auto_analyze: true,
      })
      setResult(data)
      setCurrentStep(1)
    } catch (error) {
      console.error('Failed to analyze:', error)
    }
    setLoading(false)
  }

  const handleAutoFix = async () => {
    setLoading(true)
    try {
      await troubleshootApi.autoFix({
        root_cause_id: result.root_cause?.device_id,
        confirm: true,
      })
      setCurrentStep(2)
    } catch (error) {
      console.error('Failed to auto fix:', error)
    }
    setLoading(false)
  }

  return (
    <div>
      <Card title="智能故障排查" bordered={false}>
        <Steps current={currentStep} style={{ marginBottom: 24 }}>
          <Step title="问题分析" description="分析指标、日志和拓扑" />
          <Step title="根因定位" description="定位问题根源" />
          <Step title="自动修复" description="自动执行修复操作" />
        </Steps>

        {currentStep === 0 && (
          <Card type="inner" title="分析参数">
            <Form
              form={form}
              layout="vertical"
              onFinish={handleAnalyze}
              initialValues={{
                timeRange: [dayjs().subtract(1, 'hour'), dayjs()],
              }}
            >
              <Form.Item
                name="timeRange"
                label="时间范围"
                rules={[{ required: true, message: '请选择时间范围' }]}
              >
                <DatePicker.RangePicker showTime style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="deviceId" label="设备 ID">
                <Input placeholder="输入设备 ID" />
              </Form.Item>
              <Form.Item name="query" label="查询语句">
                <Input placeholder="输入查询语句" />
              </Form.Item>
              <Form.Item>
                <Button type="primary" htmlType="submit" icon={<SearchOutlined />} loading={loading}>
                  开始分析
                </Button>
              </Form.Item>
            </Form>
          </Card>
        )}

        {currentStep === 1 && result && (
          <div>
            {result.problem_detected ? (
              <Alert
                message="检测到问题"
                description={result.problem_type}
                type="error"
                showIcon
                icon={<ExclamationCircleOutlined />}
                style={{ marginBottom: 16 }}
              />
            ) : (
              <Alert
                message="未检测到问题"
                description="系统运行正常"
                type="success"
                showIcon
                icon={<CheckCircleOutlined />}
                style={{ marginBottom: 16 }}
              />
            )}

            {result.root_cause && (
              <Card type="inner" title="根因分析" style={{ marginBottom: 16 }}>
                <Descriptions column={2} bordered>
                  <Descriptions.Item label="设备 ID">{result.root_cause.device_id}</Descriptions.Item>
                  <Descriptions.Item label="设备名称">{result.root_cause.device_name}</Descriptions.Item>
                  <Descriptions.Item label="问题" span={2}>{result.root_cause.problem}</Descriptions.Item>
                  <Descriptions.Item label="置信度">
                    <Tag color="blue">{(result.root_cause.confidence * 100).toFixed(0)}%</Tag>
                  </Descriptions.Item>
                  <Descriptions.Item label="影响设备数">{result.root_cause.affected_count}</Descriptions.Item>
                  <Descriptions.Item label="证据" span={2}>
                    {result.root_cause.evidence.map((e: string, i: number) => (
                      <Tag key={i} color="orange">{e}</Tag>
                    ))}
                  </Descriptions.Item>
                </Descriptions>
              </Card>
            )}

            {result.recommendations.length > 0 && (
              <Card type="inner" title="修复建议" style={{ marginBottom: 16 }}>
                {result.recommendations.map((rec: any, index: number) => (
                  <Card key={index} type="inner" size="small" style={{ marginBottom: 8 }}>
                    <Space direction="vertical" style={{ width: '100%' }}>
                      <div>
                        <Tag color={rec.priority === 'high' ? 'red' : 'blue'}>{rec.priority}</Tag>
                        <strong>{rec.title}</strong>
                      </div>
                      <div>{rec.description}</div>
                      <div>
                        <strong>步骤：</strong>
                        <ol>
                          {rec.steps.map((step: string, i: number) => (
                            <li key={i}>{step}</li>
                          ))}
                        </ol>
                      </div>
                      {rec.auto_fixable && (
                        <Button type="primary" size="small" onClick={handleAutoFix} loading={loading}>
                          自动修复
                        </Button>
                      )}
                    </Space>
                  </Card>
                ))}
              </Card>
            )}

            <Space>
              <Button onClick={() => setCurrentStep(0)}>返回</Button>
              {result.root_cause && (
                <Button type="primary" onClick={handleAutoFix} loading={loading}>
                  自动修复
                </Button>
              )}
            </Space>
          </div>
        )}

        {currentStep === 2 && (
          <Result
            status="success"
            title="修复完成"
            subTitle="问题已成功修复，系统恢复正常"
            extra={[
              <Button type="primary" key="console" onClick={() => setCurrentStep(0)}>
                返回
              </Button>,
            ]}
          />
        )}
      </Card>
    </div>
  )
}

export default Troubleshoot