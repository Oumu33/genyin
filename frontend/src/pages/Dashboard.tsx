import { Row, Col, Card, Statistic, Progress } from 'antd'
import { ArrowUpOutlined, ArrowDownOutlined } from '@ant-design/icons'
import ReactECharts from 'echarts-for-react'

const Dashboard: React.FC = () => {
  // Mock data
  const chartOption = {
    title: {
      text: '系统指标趋势',
    },
    tooltip: {
      trigger: 'axis',
    },
    legend: {
      data: ['CPU 使用率', '内存使用率', '网络流量'],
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
        name: 'CPU 使用率',
        type: 'line',
        data: [20, 32, 45, 60, 55, 40, 35],
        smooth: true,
      },
      {
        name: '内存使用率',
        type: 'line',
        data: [40, 45, 50, 55, 60, 55, 50],
        smooth: true,
      },
      {
        name: '网络流量',
        type: 'line',
        data: [10, 15, 20, 35, 30, 25, 20],
        smooth: true,
      },
    ],
  }

  return (
    <div>
      <Row gutter={[16, 16]}>
        <Col span={6}>
          <Card>
            <Statistic
              title="设备总数"
              value={156}
              prefix={<ArrowUpOutlined />}
              suffix="台"
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="在线设备"
              value={148}
              valueStyle={{ color: '#3f8600' }}
              prefix={<ArrowUpOutlined />}
              suffix="台"
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="告警数量"
              value={12}
              valueStyle={{ color: '#cf1322' }}
              prefix={<ArrowDownOutlined />}
              suffix="个"
            />
          </Card>
        </Col>
        <Col span={6}>
          <Card>
            <Statistic
              title="系统健康度"
              value={95}
              suffix="%"
              valueStyle={{ color: '#3f8600' }}
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col span={16}>
          <Card title="系统指标趋势" bordered={false}>
            <ReactECharts option={chartOption} style={{ height: 400 }} />
          </Card>
        </Col>
        <Col span={8}>
          <Card title="资源使用率" bordered={false}>
            <div style={{ marginBottom: 24 }}>
              <div style={{ marginBottom: 8 }}>CPU 使用率</div>
              <Progress percent={60} status="active" />
            </div>
            <div style={{ marginBottom: 24 }}>
              <div style={{ marginBottom: 8 }}>内存使用率</div>
              <Progress percent={75} status="active" />
            </div>
            <div style={{ marginBottom: 24 }}>
              <div style={{ marginBottom: 8 }}>磁盘使用率</div>
              <Progress percent={45} status="active" />
            </div>
            <div>
              <div style={{ marginBottom: 8 }}>网络带宽</div>
              <Progress percent={30} status="active" />
            </div>
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col span={12}>
          <Card title="最近告警" bordered={false}>
            <div>
              <div style={{ padding: '8px 0', borderBottom: '1px solid #f0f0f0' }}>
                <span style={{ color: '#cf1322', marginRight: 8 }}>[严重]</span>
                <span>Core-Switch-01 CPU 使用率过高</span>
                <span style={{ float: 'right', color: '#999' }}>5分钟前</span>
              </div>
              <div style={{ padding: '8px 0', borderBottom: '1px solid #f0f0f0' }}>
                <span style={{ color: '#faad14', marginRight: 8 }}>[警告]</span>
                <span>Server-01 磁盘使用率超过 80%</span>
                <span style={{ float: 'right', color: '#999' }}>10分钟前</span>
              </div>
              <div style={{ padding: '8px 0', borderBottom: '1px solid #f0f0f0' }}>
                <span style={{ color: '#faad14', marginRight: 8 }}>[警告]</span>
                <span>Access-Switch-02 网络延迟增加</span>
                <span style={{ float: 'right', color: '#999' }}>15分钟前</span>
              </div>
            </div>
          </Card>
        </Col>
        <Col span={12}>
          <Card title="拓扑概览" bordered={false}>
            <div style={{ textAlign: 'center', padding: '40px 0' }}>
              <div style={{ fontSize: 48, color: '#1890ff', marginBottom: 16 }}>
                156
              </div>
              <div style={{ fontSize: 16, color: '#666' }}>设备总数</div>
              <div style={{ marginTop: 24, display: 'flex', justifyContent: 'center', gap: 40 }}>
                <div>
                  <div style={{ fontSize: 24, color: '#52c41a', marginBottom: 8 }}>3</div>
                  <div style={{ fontSize: 14, color: '#666' }}>核心层</div>
                </div>
                <div>
                  <div style={{ fontSize: 24, color: '#1890ff', marginBottom: 8 }}>12</div>
                  <div style={{ fontSize: 14, color: '#666' }}>汇聚层</div>
                </div>
                <div>
                  <div style={{ fontSize: 24, color: '#faad14', marginBottom: 8 }}>141</div>
                  <div style={{ fontSize: 14, color: '#666' }}>接入层</div>
                </div>
              </div>
            </div>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

export default Dashboard