import { useState, useEffect, useRef } from 'react'
import { Card, Input, Button, List, Avatar, Typography, Space, message, Spin, Select, Tag } from 'antd'
import { SendOutlined, UserOutlined, RobotOutlined, ThunderboltOutlined } from '@ant-design/icons'
import type { ChatMessage } from '../types'
import { getModels, setModel } from '../services/api'

const { TextArea } = Input
const { Text } = Typography

const Chat: React.FC = () => {
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [inputValue, setInputValue] = useState('')
  const [loading, /* eslint-disable-line @typescript-eslint/no-unused-vars */] = useState(false)
  const [streaming, setStreaming] = useState(false)
  const [models, setModels] = useState<any[]>([])
  const [selectedModel, setSelectedModel] = useState<string>('')
  const [loadingModels, setLoadingModels] = useState(false)
  const messagesEndRef = useRef<HTMLDivElement>(null)

  // 加载模型列表
  useEffect(() => {
    loadModels()
  }, [])

  const loadModels = async () => {
    setLoadingModels(true)
    try {
      const response = await getModels()
      setModels(response.models)
      // 设置默认模型
      const defaultModel = response.models.find((m: any) => m.is_default)
      if (defaultModel) {
        setSelectedModel(defaultModel.name)
      }
    } catch (error) {
      message.error('加载模型列表失败')
    } finally {
      setLoadingModels(false)
    }
  }

  const handleModelChange = async (model: string) => {
    setSelectedModel(model)
    try {
      await setModel(model)
      message.success(`已切换到模型: ${model}`)
    } catch (error) {
      message.error('切换模型失败')
    }
  }

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }

  useEffect(() => {
    scrollToBottom()
  }, [messages])

  const handleStreamSend = async () => {
    if (!inputValue.trim()) return

    const userMessage: ChatMessage = {
      role: 'user',
      content: inputValue,
      timestamp: new Date().toISOString(),
    }

    setMessages(prev => [...prev, userMessage])
    setInputValue('')
    setStreaming(true)

    try {
      const response = await fetch('/api/v1/iflow/chat/stream', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('token')}`,
        },
        body: JSON.stringify({
          message: inputValue,
          model: selectedModel
        }),
      })

      if (!response.ok) {
        throw new Error('Failed to connect to stream')
      }

      const reader = response.body?.getReader()
      if (!reader) {
        throw new Error('No reader available')
      }

      const assistantMessage: ChatMessage = {
        role: 'assistant',
        content: '',
        timestamp: new Date().toISOString(),
      }

      setMessages(prev => [...prev, assistantMessage])

      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break

        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() || ''

        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const data = line.slice(6)
            if (data === '[DONE]') continue

            try {
              const json = JSON.parse(data)
              if (json.message) {
                setMessages(prev => {
                  const newMessages = [...prev]
                  const lastMessage = newMessages[newMessages.length - 1]
                  if (lastMessage && lastMessage.role === 'assistant') {
                    lastMessage.content += json.message
                  }
                  return newMessages
                })
              }
            } catch (e) {
              // Ignore parse errors
            }
          }
        }
      }
    } catch (error) {
      message.error('流式连接失败')
      console.error(error)
    } finally {
      setStreaming(false)
    }
  }

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleStreamSend()
    }
  }

  return (
    <div style={{ height: 'calc(100vh - 120px)', display: 'flex', flexDirection: 'column' }}>
      <Card
        title={
          <Space>
            <span>智能助手</span>
            <Select
              value={selectedModel}
              onChange={handleModelChange}
              loading={loadingModels}
              style={{ width: 200 }}
              placeholder="选择模型"
              suffixIcon={<ThunderboltOutlined />}
            >
              {models.map((model) => (
                <Select.Option key={model.name} value={model.name}>
                  <Space>
                    <span>{model.name}</span>
                    {model.provider === 'local' && (
                      <Tag color="green" style={{ marginLeft: 8 }}>本地</Tag>
                    )}
                    {model.provider === 'openai' && (
                      <Tag color="blue" style={{ marginLeft: 8 }}>OpenAI</Tag>
                    )}
                    {model.provider === 'dashscope' && (
                      <Tag color="orange" style={{ marginLeft: 8 }}>通义</Tag>
                    )}
                  </Space>
                </Select.Option>
              ))}
            </Select>
          </Space>
        }
        bordered={false}
        style={{ flex: 1, display: 'flex', flexDirection: 'column' }}
        bodyStyle={{ flex: 1, display: 'flex', flexDirection: 'column', padding: 0 }}
      >
        <div
          style={{
            flex: 1,
            overflowY: 'auto',
            padding: '16px',
            backgroundColor: '#f5f5f5',
          }}
        >
          <List
            dataSource={messages}
            renderItem={(msg, index) => (
              <List.Item
                key={index}
                style={{
                  justifyContent: msg.role === 'user' ? 'flex-end' : 'flex-start',
                  padding: '8px 0',
                }}
              >
                <Space align="start" style={{ maxWidth: '70%' }}>
                  {msg.role === 'assistant' && (
                    <Avatar icon={<RobotOutlined />} style={{ backgroundColor: '#1890ff' }} />
                  )}
                  <div
                    style={{
                      backgroundColor: msg.role === 'user' ? '#1890ff' : '#fff',
                      color: msg.role === 'user' ? '#fff' : '#000',
                      padding: '12px 16px',
                      borderRadius: '8px',
                      boxShadow: '0 1px 2px rgba(0,0,0,0.1)',
                    }}
                  >
                    <Text style={{ color: msg.role === 'user' ? '#fff' : '#000' }}>
                      {msg.content}
                    </Text>
                    {msg.confidence !== undefined && (
                      <div style={{ marginTop: 8, fontSize: 12, opacity: 0.7 }}>
                        置信度: {(msg.confidence * 100).toFixed(0)}%
                      </div>
                    )}
                  </div>
                  {msg.role === 'user' && (
                    <Avatar icon={<UserOutlined />} style={{ backgroundColor: '#52c41a' }} />
                  )}
                </Space>
              </List.Item>
            )}
          />
          {loading && (
            <div style={{ textAlign: 'center', padding: '16px' }}>
              <Spin tip="正在思考..." />
            </div>
          )}
          <div ref={messagesEndRef} />
        </div>

        <div style={{ padding: '16px', borderTop: '1px solid #f0f0f0' }}>
          <Space.Compact style={{ width: '100%' }}>
            <TextArea
              value={inputValue}
              onChange={(e) => setInputValue(e.target.value)}
              onKeyPress={handleKeyPress}
              placeholder="输入您的问题... (Shift+Enter 换行)"
              autoSize={{ minRows: 1, maxRows: 4 }}
              disabled={loading || streaming}
            />
            <Button
              type="primary"
              icon={<SendOutlined />}
              onClick={handleStreamSend}
              loading={loading || streaming}
              disabled={!inputValue.trim()}
            >
              发送
            </Button>
          </Space.Compact>
        </div>
      </Card>
    </div>
  )
}

export default Chat