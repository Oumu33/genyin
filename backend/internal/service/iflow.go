package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/genyin/genyin/internal/pkg/config"
	"github.com/genyin/genyin/internal/pkg/llm"
	"github.com/genyin/genyin/internal/pkg/conversation"
	"go.uber.org/zap"
)

type IFlowService struct {
	cfg                 *config.Config
	analyzerV2          *AnalyzerV2
	llmClients          map[string]*llm.LLMClient
	conversationManager *conversation.ConversationManager
	queryRewriter       *conversation.QueryRewriter
}

func NewiFlowService(cfg *config.Config, analyzerV2 *AnalyzerV2) *IFlowService {
	// 初始化 LLM 客户端
	llmClients := make(map[string]*llm.LLMClient)
	for _, modelCfg := range cfg.IFlow.NLP.Models {
		if modelCfg.Enabled {
			llmCfg := &llm.LLMConfig{
				Name:        modelCfg.Name,
				Provider:    modelCfg.Provider,
				APIKey:      modelCfg.APIKey,
				APIBase:     modelCfg.APIBase,
				MaxTokens:   modelCfg.MaxTokens,
				Temperature: modelCfg.Temperature,
			}
			llmClients[modelCfg.Name] = llm.NewLLMClient(llmCfg)
		}
	}

	// 初始化对话管理器
	conversationManager := conversation.NewConversationManager(10)

	// 初始化查询改写器
	queryRewriter := conversation.NewQueryRewriter(false) // 暂时禁用LLM改写

	return &IFlowService{
		cfg:                 cfg,
		analyzerV2:          analyzerV2,
		llmClients:          llmClients,
		conversationManager: conversationManager,
		queryRewriter:       queryRewriter,
	}
}

type ChatRequest struct {
	Message   string `json:"message" binding:"required"`
	Model     string `json:"model"`
	SessionID string `json:"session_id"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	DeviceID  string `json:"device_id"`
}

type ChatResponse struct {
	Message    string                 `json:"message"`
	Type       string                 `json:"type"` // text, analysis, recommendation
	Data       map[string]interface{} `json:"data,omitempty"`
	Confidence float64                `json:"confidence"`
	Timestamp  time.Time              `json:"timestamp"`
}

type ChatHistory struct {
	Messages []ChatMessage `json:"messages"`
}

type ChatMessage struct {
	Role      string    `json:"role"` // user, assistant
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// Chat 处理用户聊天消息
func (ifs *IFlowService) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	zap.L().Info("Processing chat message", zap.String("message", req.Message), zap.String("model", req.Model), zap.String("session_id", req.SessionID))

	// 获取或创建会话
	var session *conversation.ConversationSession
	var err error

	if req.SessionID != "" {
		session, err = ifs.conversationManager.GetSession(req.SessionID)
		if err != nil {
			zap.L().Warn("Session not found, creating new session", zap.String("session_id", req.SessionID))
			session = ifs.conversationManager.CreateSession("default")
		}
	} else {
		session = ifs.conversationManager.CreateSession("default")
	}

	// 添加用户消息到会话
	metadata := map[string]interface{}{
		"device_id": req.DeviceID,
		"time_range": map[string]string{
			"start": ifs.parseTime(req.StartTime, "1h"),
			"end":   ifs.parseTime(req.EndTime, "now"),
		},
		"intent": ifs.parseIntent(req.Message).Type,
	}

	if err := session.AddMessage("user", req.Message, metadata); err != nil {
		zap.L().Error("Failed to add message to session", zap.Error(err))
	}

	// 获取对话上下文
	context := session.GetContext()

	// 应用查询改写
	rewrittenQuery, rewriteInfo := ifs.queryRewriter.RewriteQuery(req.Message, context)
	zap.L().Info("Query rewritten",
		zap.String("original", req.Message),
		zap.String("rewritten", rewrittenQuery),
		zap.String("rewrite_type", rewriteInfo.RewriteType),
		zap.String("reason", rewriteInfo.Reason))

	// 构建分析请求
	analysisReq := &AnalysisRequest{
		Question:  rewrittenQuery,
		StartTime: ifs.parseTime(req.StartTime, "1h"),
		EndTime:   ifs.parseTime(req.EndTime, "now"),
		DeviceID:  req.DeviceID,
	}

	// 使用增强版分析器执行分析
	result, err := ifs.analyzerV2.AnalyzeQuestionV2(ctx, analysisReq)
	if err != nil {
		zap.L().Error("Analysis failed", zap.Error(err))
		response, _ := ifs.handleGeneral(ctx, req)

		// 添加助手消息到会话
		session.AddMessage("assistant", response.Message, map[string]interface{}{
			"type": "text",
			"confidence": response.Confidence,
		})

		return response, nil
	}

	// 添加助手消息到会话
	session.AddMessage("assistant", result.Answer, map[string]interface{}{
		"type": "analysis",
		"confidence": result.Confidence,
		"rewrite_info": rewriteInfo,
	})

	return &ChatResponse{
		Message:    result.Answer,
		Type:       "analysis",
		Data: map[string]interface{}{
			"analysis": result,
			"session_id": session.SessionID,
			"rewrite_info": rewriteInfo,
		},
		Confidence: result.Confidence,
		Timestamp:  time.Now(),
	}, nil
}

// parseIntent 解析用户意图
func (ifs *IFlowService) parseIntent(message string) *Intent {
	intent := &Intent{
		Type:     "general",
		Entities: make(map[string]string),
	}

	// 查询意图
	if contains(message, []string{"查询", "query", "show", "显示", "看看"}) {
		intent.Type = "query"
	}

	// 分析意图
	if contains(message, []string{"分析", "analyze", "为什么", "why", "怎么回事"}) {
		intent.Type = "analysis"
	}

	// 故障排查意图
	if contains(message, []string{"故障", "问题", "error", "error", "fail", "异常"}) {
		intent.Type = "troubleshoot"
	}

	// 推荐意图
	if contains(message, []string{"推荐", "建议", "recommend", "suggest", "应该"}) {
		intent.Type = "recommendation"
	}

	// 提取实体（设备、时间等）
	intent.Entities = ifs.extractEntities(message)

	return intent
}

type Intent struct {
	Type     string            `json:"type"`
	Entities map[string]string `json:"entities"`
}

// extractEntities 提取实体
func (ifs *IFlowService) extractEntities(message string) map[string]string {
	entities := make(map[string]string)

	// 提取设备 ID
	if strings.Contains(message, "device-") {
		parts := strings.Fields(message)
		for _, part := range parts {
			if strings.HasPrefix(part, "device-") {
				entities["device_id"] = part
				break
			}
		}
	}

	// 提取时间关键词
	if contains(message, []string{"最近", "recent", "now"}) {
		entities["time_range"] = "1h"
	}

	return entities
}

// handleQuery 处理查询请求
func (ifs *IFlowService) handleQuery(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	// 构建分析请求
	analysisReq := &AnalysisRequest{
		Question:  req.Message,
		StartTime: ifs.parseTime(req.StartTime, "1h"),
		EndTime:   ifs.parseTime(req.EndTime, "now"),
		DeviceID:  req.DeviceID,
	}

	// 执行分析
	result, err := ifs.analyzerV2.AnalyzeQuestionV2(ctx, analysisReq)
	if err != nil {
		return nil, err
	}

	return &ChatResponse{
		Message:    result.Answer,
		Type:       "analysis",
		Data:       map[string]interface{}{"analysis": result},
		Confidence: result.Confidence,
		Timestamp:  time.Now(),
	}, nil
}

// handleAnalysis 处理分析请求
func (ifs *IFlowService) handleAnalysis(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	// 构建分析请求
	analysisReq := &AnalysisRequest{
		Question:  req.Message,
		StartTime: ifs.parseTime(req.StartTime, "1h"),
		EndTime:   ifs.parseTime(req.EndTime, "now"),
		DeviceID:  req.DeviceID,
	}

	// 执行分析
	result, err := ifs.analyzerV2.AnalyzeQuestionV2(ctx, analysisReq)
	if err != nil {
		return nil, err
	}

	// 生成详细的分析报告
	report := ifs.generateAnalysisReport(result)

	return &ChatResponse{
		Message:    report,
		Type:       "analysis",
		Data:       map[string]interface{}{"analysis": result},
		Confidence: result.Confidence,
		Timestamp:  time.Now(),
	}, nil
}

// handleTroubleshoot 处理故障排查请求
func (ifs *IFlowService) handleTroubleshoot(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	// 构建分析请求
	analysisReq := &AnalysisRequest{
		Question:  req.Message,
		StartTime: ifs.parseTime(req.StartTime, "2h"),
		EndTime:   ifs.parseTime(req.EndTime, "now"),
		DeviceID:  req.DeviceID,
	}

	// 执行分析
	result, err := ifs.analyzerV2.AnalyzeQuestionV2(ctx, analysisReq)
	if err != nil {
		return nil, err
	}

	// 生成故障排查报告
	report := ifs.generateTroubleshootReport(result)

	// 如果有根因，提供修复建议
	if result.RootCause != nil {
		recommendations := ifs.generateRecommendations(result)
		report += fmt.Sprintf("\n\n修复建议：\n%s", recommendations)
	}

	return &ChatResponse{
		Message:    report,
		Type:       "analysis",
		Data:       map[string]interface{}{"analysis": result},
		Confidence: result.Confidence,
		Timestamp:  time.Now(),
	}, nil
}

// handleRecommendation 处理推荐请求
func (ifs *IFlowService) handleRecommendation(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	// 构建分析请求
	analysisReq := &AnalysisRequest{
		Question:  req.Message,
		StartTime: ifs.parseTime(req.StartTime, "1h"),
		EndTime:   ifs.parseTime(req.EndTime, "now"),
		DeviceID:  req.DeviceID,
	}

	// 执行分析
	result, err := ifs.analyzerV2.AnalyzeQuestionV2(ctx, analysisReq)
	if err != nil {
		return nil, err
	}

	// 生成推荐
	recommendations := ifs.generateRecommendations(result)

	return &ChatResponse{
		Message:    recommendations,
		Type:       "recommendation",
		Data:       map[string]interface{}{"analysis": result},
		Confidence: result.Confidence,
		Timestamp:  time.Now(),
	}, nil
}

// handleGeneral 处理一般聊天请求
func (ifs *IFlowService) handleGeneral(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	// 生成一般回复
	response := ifs.generateGeneralResponse(req.Message)

	return &ChatResponse{
		Message:    response,
		Type:       "text",
		Confidence: 0.5,
		Timestamp:  time.Now(),
	}, nil
}

// generateAnalysisReport 生成分析报告
func (ifs *IFlowService) generateAnalysisReport(result *AnalysisResult) string {
	report := fmt.Sprintf("## 分析报告\n\n")
	report += fmt.Sprintf("**问题**: %s\n\n", result.Question)
	report += fmt.Sprintf("**置信度**: %.0f%%\n\n", result.Confidence*100)
	report += fmt.Sprintf("**使用的数据源**: %s\n\n", strings.Join(result.Datasources, ", "))

	if len(result.Metrics) > 0 {
		report += "**指标分析**:\n"
		for _, m := range result.Metrics {
			status := "正常"
			if m.Anomaly {
				status = "异常"
			}
			report += fmt.Sprintf("- %s: %.2f (趋势: %s) [%s]\n", m.Query, m.Value, m.Trend, status)
		}
		report += "\n"
	}

	if len(result.Logs) > 0 {
		report += "**日志分析**:\n"
		for _, l := range result.Logs {
			report += fmt.Sprintf("- 错误数: %d, 警告数: %d\n", l.ErrorCount, l.WarnCount)
		}
		report += "\n"
	}

	if result.RootCause != nil {
		report += fmt.Sprintf("**根因**: %s\n", result.RootCause.Problem)
		report += fmt.Sprintf("- 设备: %s\n", result.RootCause.DeviceName)
		report += fmt.Sprintf("- 影响设备数: %d\n", result.RootCause.AffectedCount)
		report += fmt.Sprintf("- 证据: %s\n", strings.Join(result.RootCause.Evidence, "; "))
	}

	return report
}

// generateTroubleshootReport 生成故障排查报告
func (ifs *IFlowService) generateTroubleshootReport(result *AnalysisResult) string {
	report := fmt.Sprintf("## 故障排查报告\n\n")
	report += fmt.Sprintf("**问题**: %s\n\n", result.Question)
	report += fmt.Sprintf("**置信度**: %.0f%%\n\n", result.Confidence*100)

	if result.RootCause != nil {
		report += fmt.Sprintf("### 根因分析\n\n")
		report += fmt.Sprintf("**问题**: %s\n\n", result.RootCause.Problem)
		report += fmt.Sprintf("**设备**: %s (%s)\n\n", result.RootCause.DeviceName, result.RootCause.DeviceID)
		report += fmt.Sprintf("**影响范围**: %d 台设备\n\n", result.RootCause.AffectedCount)
		report += fmt.Sprintf("**证据**:\n")
		for i, evidence := range result.RootCause.Evidence {
			report += fmt.Sprintf("%d. %s\n", i+1, evidence)
		}
	} else {
		report += "未检测到明显问题，系统运行正常。\n"
	}

	return report
}

// generateRecommendations 生成推荐建议
func (ifs *IFlowService) generateRecommendations(result *AnalysisResult) string {
	recommendations := ""

	if result.RootCause != nil {
		recommendations += fmt.Sprintf("1. **立即处理**: %s\n", result.RootCause.Problem)
		recommendations += fmt.Sprintf("   - 检查设备 %s 的状态\n", result.RootCause.DeviceName)
		recommendations += fmt.Sprintf("   - 查看相关日志和指标\n")
		recommendations += fmt.Sprintf("   - 考虑重启相关服务\n\n")

		recommendations += "2. **预防措施**:\n"
		recommendations += "   - 设置告警阈值\n"
		recommendations += "   - 增加监控频率\n"
		recommendations += "   - 定期检查系统健康状态\n"
	} else {
		recommendations += "系统运行正常，建议继续监控。\n"
	}

	return recommendations
}

// generateGeneralResponse 生成一般回复
func (ifs *IFlowService) generateGeneralResponse(message string) string {
	responses := []string{
		"您好！我是 Genyin 智能助手，可以帮您分析系统问题、查询指标和日志、进行故障排查。",
		"您可以问我类似这样的问题：\n- '为什么 CPU 使用率这么高？'\n- '查询最近 1 小时的错误日志'\n- '分析 device-001 的网络问题'",
		"我会自动从多个数据源获取信息，并进行智能分析。",
	}

	// 简单的关键词匹配
	if contains(message, []string{"你好", "hello", "hi"}) {
		return "您好！我是 Genyin 智能助手，有什么可以帮助您的吗？"
	}

	if contains(message, []string{"帮助", "help", "怎么用"}) {
		return responses[1]
	}

	return responses[0]
}

// parseTime 解析时间
func (ifs *IFlowService) parseTime(timeStr, defaultStr string) string {
	if timeStr == "" {
		return defaultStr
	}
	return timeStr
}

// GetChatHistory 获取聊天历史
func (ifs *IFlowService) GetChatHistory(ctx context.Context, limit int) (*ChatHistory, error) {
	// 这里应该从数据库或缓存中获取历史记录
	// 暂时返回空历史
	return &ChatHistory{
		Messages: []ChatMessage{},
	}, nil
}

// StreamChat 流式聊天（用于实时响应）
func (ifs *IFlowService) StreamChat(ctx context.Context, req *ChatRequest) (<-chan string, error) {
	// 确定使用的模型
	modelName := req.Model
	if modelName == "" {
		modelName = ifs.cfg.IFlow.NLP.DefaultModel
	}

	// 获取 LLM 客户端
	llmClient, exists := ifs.llmClients[modelName]
	if !exists {
		// 如果指定的模型不存在，使用默认模型
		llmClient = ifs.llmClients[ifs.cfg.IFlow.NLP.DefaultModel]
		if llmClient == nil {
			// 回退到原来的实现
			return ifs.streamChatFallback(ctx, req)
		}
	}

	// 构建消息列表
	messages := []llm.ChatMessage{
		{
			Role:    "system",
			Content: "你是一个智能运维助手，专门帮助用户分析系统问题、查询指标和日志、进行故障排查。请用简洁、专业的语言回答问题。",
		},
		{
			Role:    "user",
			Content: req.Message,
		},
	}

	// 调用 LLM 流式 API
	return llmClient.ChatStream(messages)
}

// streamChatFallback 回退的流式聊天实现
func (ifs *IFlowService) streamChatFallback(ctx context.Context, req *ChatRequest) (<-chan string, error) {
	ch := make(chan string)

	go func() {
		defer close(ch)

		// 处理请求
		response, err := ifs.handleGeneral(ctx, req)
		if err != nil {
			ch <- fmt.Sprintf("Error: %v", err)
			return
		}

		// 分批发送消息
		words := strings.Split(response.Message, "")
		for _, word := range words {
			select {
			case <-ctx.Done():
				return
			case ch <- word:
				time.Sleep(10 * time.Millisecond) // 模拟打字效果
			}
		}
	}()

	return ch, nil
}

// ExportAnalysis 导出分析结果
func (ifs *IFlowService) ExportAnalysis(ctx context.Context, result *AnalysisResult, format string) ([]byte, error) {
	switch format {
	case "json":
		return json.MarshalIndent(result, "", "  ")
	case "markdown":
		return []byte(ifs.generateAnalysisReport(result)), nil
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}

// CreateSession 创建对话会话
func (ifs *IFlowService) CreateSession(userID string) *conversation.ConversationSession {
	return ifs.conversationManager.CreateSession(userID)
}

// GetSession 获取对话会话
func (ifs *IFlowService) GetSession(sessionID string) (*conversation.ConversationSession, error) {
	return ifs.conversationManager.GetSession(sessionID)
}

// DeleteSession 删除对话会话
func (ifs *IFlowService) DeleteSession(sessionID string) error {
	return ifs.conversationManager.DeleteSession(sessionID)
}

// ListSessions 列出对话会话
func (ifs *IFlowService) ListSessions(userID string) []*conversation.ConversationSession {
	return ifs.conversationManager.GetSessionList(userID)
}

// CleanupOldSessions 清理旧会话
func (ifs *IFlowService) CleanupOldSessions(maxAge time.Duration) int {
	return ifs.conversationManager.CleanupOldSessions(maxAge)
}
