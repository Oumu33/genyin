package conversation

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// ConversationManager 对话管理器
type ConversationManager struct {
	sessions map[string]*ConversationSession
	mu       sync.RWMutex
	maxHistory int
}

// ConversationSession 对话会话
type ConversationSession struct {
	SessionID   string           `json:"session_id"`
	UserID      string           `json:"user_id"`
	Messages    []Message        `json:"messages"`
	Context     *ConversationContext `json:"context"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	mu          sync.RWMutex
}

// Message 消息
type Message struct {
	ID        string                 `json:"id"`
	Role      string                 `json:"role"`      // user, assistant, system
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata"`
	Timestamp time.Time              `json:"timestamp"`
}

// ConversationContext 对话上下文
type ConversationContext struct {
	Entities       map[string]interface{} `json:"entities"`        // 提取的实体
	Intent         string                 `json:"intent"`          // 当前意图
	PreviousIntent string                 `json:"previous_intent"` // 上一个意图
	Topics         []string               `json:"topics"`          // 讨论的话题
	DeviceID       string                 `json:"device_id"`       // 当前关注的设备
	TimeRange      *TimeRange             `json:"time_range"`      // 当前时间范围
	QueryHistory   []string               `json:"query_history"`   // 查询历史
}

// TimeRange 时间范围
type TimeRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// NewConversationManager 创建对话管理器
func NewConversationManager(maxHistory int) *ConversationManager {
	if maxHistory <= 0 {
		maxHistory = 10
	}

	return &ConversationManager{
		sessions:   make(map[string]*ConversationSession),
		maxHistory: maxHistory,
	}
}

// CreateSession 创建新的对话会话
func (cm *ConversationManager) CreateSession(userID string) *ConversationSession {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	sessionID := fmt.Sprintf("%s-%d", userID, time.Now().Unix())

	session := &ConversationSession{
		SessionID: sessionID,
		UserID:    userID,
		Messages:  make([]Message, 0),
		Context: &ConversationContext{
			Entities:     make(map[string]interface{}),
			Topics:       make([]string, 0),
			QueryHistory: make([]string, 0),
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	cm.sessions[sessionID] = session
	return session
}

// GetSession 获取对话会话
func (cm *ConversationManager) GetSession(sessionID string) (*ConversationSession, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	session, exists := cm.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}

	return session, nil
}

// DeleteSession 删除对话会话
func (cm *ConversationManager) DeleteSession(sessionID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, exists := cm.sessions[sessionID]; !exists {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	delete(cm.sessions, sessionID)
	return nil
}

// AddMessage 添加消息到会话
func (s *ConversationSession) AddMessage(role, content string, metadata map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	message := Message{
		ID:        fmt.Sprintf("%s-%d", s.SessionID, len(s.Messages)),
		Role:      role,
		Content:   content,
		Metadata:  metadata,
		Timestamp: time.Now(),
	}

	s.Messages = append(s.Messages, message)
	s.UpdatedAt = time.Now()

	// 限制历史消息数量
	if len(s.Messages) > 20 {
		s.Messages = s.Messages[len(s.Messages)-20:]
	}

	// 更新上下文
	s.updateContext(message)

	return nil
}

// updateContext 更新对话上下文
func (s *ConversationSession) updateContext(message Message) {
	if s.Context == nil {
		s.Context = &ConversationContext{
			Entities:     make(map[string]interface{}),
			Topics:       make([]string, 0),
			QueryHistory: make([]string, 0),
		}
	}

	// 保存上一个意图
	s.Context.PreviousIntent = s.Context.Intent

	// 如果是用户消息，添加到查询历史
	if message.Role == "user" {
		s.Context.QueryHistory = append(s.Context.QueryHistory, message.Content)
		if len(s.Context.QueryHistory) > 10 {
			s.Context.QueryHistory = s.Context.QueryHistory[len(s.Context.QueryHistory)-10:]
		}
	}

	// 提取元数据中的实体
	if message.Metadata != nil {
		if deviceID, ok := message.Metadata["device_id"].(string); ok {
			s.Context.DeviceID = deviceID
			s.Context.Entities["device_id"] = deviceID
		}
		if timeRange, ok := message.Metadata["time_range"].(map[string]string); ok {
			s.Context.TimeRange = &TimeRange{
				Start: timeRange["start"],
				End:   timeRange["end"],
			}
		}
		if intent, ok := message.Metadata["intent"].(string); ok {
			s.Context.Intent = intent
		}
	}
}

// GetMessages 获取消息历史
func (s *ConversationSession) GetMessages(limit int) []Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 || limit > len(s.Messages) {
		limit = len(s.Messages)
	}

	return s.Messages[len(s.Messages)-limit:]
}

// GetContext 获取对话上下文
func (s *ConversationSession) GetContext() *ConversationContext {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 返回上下文的副本
	if s.Context == nil {
		return &ConversationContext{
			Entities:     make(map[string]interface{}),
			Topics:       make([]string, 0),
			QueryHistory: make([]string, 0),
		}
	}

	return &ConversationContext{
		Entities:       copyMap(s.Context.Entities),
		Intent:         s.Context.Intent,
		PreviousIntent: s.Context.PreviousIntent,
		Topics:         copySlice(s.Context.Topics),
		DeviceID:       s.Context.DeviceID,
		TimeRange:      copyTimeRange(s.Context.TimeRange),
		QueryHistory:   copySlice(s.Context.QueryHistory),
	}
}

// ClearMessages 清空消息历史
func (s *ConversationSession) ClearMessages() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Messages = make([]Message, 0)
	s.UpdatedAt = time.Now()
}

// GetSessionStats 获取会话统计信息
func (s *ConversationSession) GetSessionStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userMsgCount := 0
	assistantMsgCount := 0

	for _, msg := range s.Messages {
		if msg.Role == "user" {
			userMsgCount++
		} else if msg.Role == "assistant" {
			assistantMsgCount++
		}
	}

	return map[string]interface{}{
		"session_id":            s.SessionID,
		"user_id":               s.UserID,
		"message_count":         len(s.Messages),
		"user_message_count":    userMsgCount,
		"assistant_message_count": assistantMsgCount,
		"created_at":            s.CreatedAt,
		"updated_at":            s.UpdatedAt,
		"has_context":           s.Context != nil,
	}
}

// GetSessionList 获取所有会话列表
func (cm *ConversationManager) GetSessionList(userID string) []*ConversationSession {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	sessions := make([]*ConversationSession, 0)
	for _, session := range cm.sessions {
		if userID == "" || session.UserID == userID {
			sessions = append(sessions, session)
		}
	}

	return sessions
}

// CleanupOldSessions 清理旧会话
func (cm *ConversationManager) CleanupOldSessions(maxAge time.Duration) int {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	threshold := time.Now().Add(-maxAge)
	deleted := 0

	for sessionID, session := range cm.sessions {
		if session.UpdatedAt.Before(threshold) {
			delete(cm.sessions, sessionID)
			deleted++
		}
	}

	return deleted
}

// ExportSession 导出会话
func (s *ConversationSession) ExportSession() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data := map[string]interface{}{
		"session_id": s.SessionID,
		"user_id":    s.UserID,
		"messages":   s.Messages,
		"context":    s.Context,
		"created_at": s.CreatedAt,
		"updated_at": s.UpdatedAt,
	}

	return json.MarshalIndent(data, "", "  ")
}

// ImportSession 导入会话
func (cm *ConversationManager) ImportSession(data []byte) (*ConversationSession, error) {
	var session ConversationSession
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.sessions[session.SessionID] = &session
	return &session, nil
}

// 辅助函数
func copyMap(m map[string]interface{}) map[string]interface{} {
	if m == nil {
		return make(map[string]interface{})
	}
	copy := make(map[string]interface{})
	for k, v := range m {
		copy[k] = v
	}
	return copy
}

func copySlice(s []string) []string {
	if s == nil {
		return make([]string, 0)
	}
	copy := make([]string, len(s))
	for i, v := range s {
		copy[i] = v
	}
	return copy
}

func copyTimeRange(tr *TimeRange) *TimeRange {
	if tr == nil {
		return nil
	}
	return &TimeRange{
		Start: tr.Start,
		End:   tr.End,
	}
}