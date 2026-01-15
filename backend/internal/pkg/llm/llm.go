package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"
)

// LLMConfig LLM 配置
type LLMConfig struct {
	Name        string  `json:"name"`
	Provider    string  `json:"provider"`    // openai, dashscope, local
	APIKey      string  `json:"api_key"`
	APIBase     string  `json:"api_base"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
}

// LLMClient LLM 客户端
type LLMClient struct {
	cfg     *LLMConfig
	client  *http.Client
}

func NewLLMClient(cfg *LLMConfig) *LLMClient {
	return &LLMClient{
		cfg: cfg,
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// ChatMessage 聊天消息
type ChatMessage struct {
	Role    string `json:"role"`    // system, user, assistant
	Content string `json:"content"`
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// StreamChatResponse 流式聊天响应
type StreamChatResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
}

// Chat 发送聊天请求
func (llm *LLMClient) Chat(messages []ChatMessage) (string, error) {
	if llm.cfg.Provider == "local" {
		return llm.chatLocal(messages)
	}

	req := ChatRequest{
		Model:       llm.cfg.Name,
		Messages:    messages,
		MaxTokens:   llm.cfg.MaxTokens,
		Temperature: llm.cfg.Temperature,
		Stream:      false,
	}

	jsonBody, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/chat/completions", llm.cfg.APIBase)
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", llm.cfg.APIKey))

	resp, err := llm.client.Do(httpReq)
	if err != nil {
		zap.L().Error("LLM chat request failed", zap.Error(err))
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LLM API error: %s", string(body))
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return "", err
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// ChatStream 流式聊天
func (llm *LLMClient) ChatStream(messages []ChatMessage) (<-chan string, error) {
	if llm.cfg.Provider == "local" {
		return llm.chatStreamLocal(messages)
	}

	ch := make(chan string)

	req := ChatRequest{
		Model:       llm.cfg.Name,
		Messages:    messages,
		MaxTokens:   llm.cfg.MaxTokens,
		Temperature: llm.cfg.Temperature,
		Stream:      true,
	}

	jsonBody, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/chat/completions", llm.cfg.APIBase)
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", llm.cfg.APIKey))

	resp, err := llm.client.Do(httpReq)
	if err != nil {
		zap.L().Error("LLM stream request failed", zap.Error(err))
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("LLM API error: %s", string(body))
	}

	go func() {
		defer close(ch)
		defer resp.Body.Close()

		decoder := json.NewDecoder(resp.Body)
		for {
			var streamResp StreamChatResponse
			if err := decoder.Decode(&streamResp); err != nil {
				if err == io.EOF {
					break
				}
				zap.L().Error("Failed to decode stream response", zap.Error(err))
				break
			}

			if len(streamResp.Choices) > 0 {
				content := streamResp.Choices[0].Message.Content
				if content != "" {
					ch <- content
				}

				if streamResp.Choices[0].FinishReason != "" {
					break
				}
			}
		}
	}()

	return ch, nil
}

// chatLocal 本地规则引擎聊天
func (llm *LLMClient) chatLocal(messages []ChatMessage) (string, error) {
	// 获取最后一条用户消息
	if len(messages) == 0 {
		return "", fmt.Errorf("no messages")
	}

	lastMessage := messages[len(messages)-1]
	if lastMessage.Role != "user" {
		return "", fmt.Errorf("last message is not from user")
	}

	// 简单的本地规则处理
	response := llm.generateLocalResponse(lastMessage.Content)

	return response, nil
}

// chatStreamLocal 本地流式聊天
func (llm *LLMClient) chatStreamLocal(messages []ChatMessage) (<-chan string, error) {
	ch := make(chan string)

	go func() {
		defer close(ch)

		if len(messages) == 0 {
			return
		}

		lastMessage := messages[len(messages)-1]
		if lastMessage.Role != "user" {
			return
		}

		response := llm.generateLocalResponse(lastMessage.Content)

		// 模拟流式输出
		for _, char := range response {
			ch <- string(char)
			time.Sleep(10 * time.Millisecond)
		}
	}()

	return ch, nil
}

// generateLocalResponse 生成本地响应
func (llm *LLMClient) generateLocalResponse(message string) string {
	// 简单的关键词匹配和规则处理
	responses := map[string]string{
		"你好": "您好！我是智能助手，有什么可以帮助您的吗？",
		"hello": "Hello! How can I help you today?",
		"帮助": "我可以帮您：\n1. 查询系统指标和日志\n2. 分析性能问题\n3. 进行故障排查\n4. 提供优化建议",
		"cpu": "CPU 使用率查询功能需要连接到监控数据源。请确保数据源配置正确。",
		"内存": "内存使用情况需要连接到监控数据源。请确保数据源配置正确。",
		"错误": "错误日志分析功能需要连接到日志数据源。请确保数据源配置正确。",
	}

	// 简单的匹配逻辑
	for keyword, response := range responses {
		if containsIgnoreCase(message, keyword) {
			return response
		}
	}

	// 默认响应
	return "我收到了您的消息，但我是一个本地规则引擎，功能有限。建议配置 OpenAI 或通义千问模型以获得更好的体验。"
}

// containsIgnoreCase 不区分大小写的包含检查
func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
		 (len(substr) > 0 && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr)))
}