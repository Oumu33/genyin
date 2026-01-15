import { useState, useEffect } from 'react'
import { Card, Button, Space, Tag, Select, Input, Modal, Descriptions } from 'antd'
import { ReloadOutlined, SearchOutlined, InfoCircleOutlined } from '@ant-design/icons'
import ForceGraph2D from 'react-force-graph-2d'
import type { GraphData, NodeObject } from 'react-force-graph-2d'
import { topologyApi } from '../services/topology'

const Topology: React.FC = () => {
  const [graphData, setGraphData] = useState<GraphData>({ nodes: [], links: [] })
  const [loading, setLoading] = useState(false)
  const [selectedNode, setSelectedNode] = useState<any>(null)
  const [detailVisible, setDetailVisible] = useState(false)
  const [filter, setFilter] = useState<string>('')

  useEffect(() => {
    loadTopology()
  }, [])

  const loadTopology = async () => {
    setLoading(true)
    try {
      const data = await topologyApi.getGraph() as any
      const graphData: GraphData = {
        nodes: data.nodes.map((node: any) => ({
          id: node.id,
          name: node.name,
          type: node.type,
          tier: node.tier,
          status: node.status,
          ...node,
        })),
        links: data.edges.map((edge: any) => ({
          source: edge.source_id,
          target: edge.target_id,
          ...edge,
        })),
      }
      setGraphData(graphData)
    } catch (error) {
      console.error('Failed to load topology:', error)
    }
    setLoading(false)
  }

  const handleNodeClick = (node: NodeObject) => {
    setSelectedNode(node)
    setDetailVisible(true)
  }

  const handleDiscover = async () => {
    setLoading(true)
    try {
      await topologyApi.discover({ auto_discover: true })
      await loadTopology()
    } catch (error) {
      console.error('Failed to discover topology:', error)
    }
    setLoading(false)
  }

  const getNodeColor = (node: any) => {
    if (node.status === 'offline') return '#ff4d4f'
    if (node.status === 'degraded') return '#faad14'
    if (node.tier === 'core') return '#1890ff'
    if (node.tier === 'aggregation') return '#52c41a'
    return '#8c8c8c'
  }

  const filteredNodes = filter
    ? graphData.nodes.filter((node: any) =>
        node.name?.toLowerCase().includes(filter.toLowerCase())
      )
    : graphData.nodes

  const filteredLinks = filter
    ? graphData.links.filter((link: any) => {
        const sourceNode = graphData.nodes.find((n: any) => n.id === link.source)
        const targetNode = graphData.nodes.find((n: any) => n.id === link.target)
        return (
          sourceNode?.name?.toLowerCase().includes(filter.toLowerCase()) ||
          targetNode?.name?.toLowerCase().includes(filter.toLowerCase())
        )
      })
    : graphData.links

  return (
    <div>
      <Card
        title="网络拓扑"
        bordered={false}
        extra={
          <Space>
            <Input
              placeholder="搜索设备"
              prefix={<SearchOutlined />}
              style={{ width: 200 }}
              onChange={(e) => setFilter(e.target.value)}
            />
            <Select defaultValue="all" style={{ width: 120 }}>
              <Select.Option value="all">所有设备</Select.Option>
              <Select.Option value="core">核心层</Select.Option>
              <Select.Option value="aggregation">汇聚层</Select.Option>
              <Select.Option value="access">接入层</Select.Option>
            </Select>
            <Button icon={<ReloadOutlined />} onClick={loadTopology} loading={loading}>
              刷新
            </Button>
            <Button type="primary" onClick={handleDiscover} loading={loading}>
              自动发现
            </Button>
          </Space>
        }
      >
        <div style={{ height: 600, background: '#f5f5f5', borderRadius: 8 }}>
          <ForceGraph2D
            graphData={{ nodes: filteredNodes, links: filteredLinks }}
            nodeLabel="name"
            nodeColor={(node: any) => getNodeColor(node)}
            nodeCanvasObject={(node, ctx, globalScale) => {
              const label = node.name || node.id
              const fontSize = 12 / globalScale
              ctx.font = `${fontSize}px Sans-Serif`
              ctx.fillStyle = getNodeColor(node)
              ctx.beginPath()
              ctx.arc(node.x!, node.y!, 8, 0, 2 * Math.PI, false)
              ctx.fill()
              ctx.fillStyle = 'rgba(0,0,0,0.8)'
              ctx.textAlign = 'center'
              ctx.textBaseline = 'middle'
              ctx.fillText(label, node.x!, node.y! + 12)
            }}
            linkDirectionalArrowLength={3}
            linkDirectionalArrowRelPos={1}
            onNodeClick={handleNodeClick}
            width={800}
            height={600}
          />
        </div>
      </Card>

      <Modal
        title={
          <Space>
            <InfoCircleOutlined />
            设备详情
          </Space>
        }
        open={detailVisible}
        onCancel={() => setDetailVisible(false)}
        footer={null}
        width={600}
      >
        {selectedNode && (
          <Descriptions column={2} bordered>
            <Descriptions.Item label="设备名称">{selectedNode.name}</Descriptions.Item>
            <Descriptions.Item label="设备类型">{selectedNode.type}</Descriptions.Item>
            <Descriptions.Item label="设备层级">
              <Tag color={selectedNode.tier === 'core' ? 'blue' : 'green'}>
                {selectedNode.tier}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="IP 地址">{selectedNode.ip}</Descriptions.Item>
            <Descriptions.Item label="位置">{selectedNode.location}</Descriptions.Item>
            <Descriptions.Item label="状态">
              <Tag color={selectedNode.status === 'online' ? 'green' : 'red'}>
                {selectedNode.status}
              </Tag>
            </Descriptions.Item>
          </Descriptions>
        )}
      </Modal>
    </div>
  )
}

export default Topology