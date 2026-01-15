package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/service"
)

type ConversationAPI struct {
	iflowService *service.IFlowService
}

func NewConversationAPI(iflowService *service.IFlowService) *ConversationAPI {
	return &ConversationAPI{
		iflowService: iflowService,
	}
}

// CreateSession godoc
// @Summary Create conversation session
// @Description Create a new conversation session
// @Tags conversation
// @Produce json
// @Success 200 {object} gin.H
// @Router /conversation/session [post]
func (api *ConversationAPI) CreateSession(c *gin.Context) {
	// 从上下文获取用户ID（如果有的话）
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default"
	}

	// 创建会话
	session := api.iflowService.CreateSession(userID)

	c.JSON(http.StatusOK, gin.H{
		"session_id": session.SessionID,
		"user_id":    session.UserID,
		"created_at": session.CreatedAt,
	})
}

// GetSession godoc
// @Summary Get conversation session
// @Description Get a conversation session by ID
// @Tags conversation
// @Produce json
// @Param session_id path string true "Session ID"
// @Success 200 {object} gin.H
// @Router /conversation/session/{session_id} [get]
func (api *ConversationAPI) GetSession(c *gin.Context) {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Session ID is required"})
		return
	}

	session, err := api.iflowService.GetSession(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id": session.SessionID,
		"user_id":    session.UserID,
		"messages":   session.GetMessages(0),
		"context":    session.GetContext(),
		"stats":      session.GetSessionStats(),
	})
}

// DeleteSession godoc
// @Summary Delete conversation session
// @Description Delete a conversation session
// @Tags conversation
// @Produce json
// @Param session_id path string true "Session ID"
// @Success 204
// @Router /conversation/session/{session_id} [delete]
func (api *ConversationAPI) DeleteSession(c *gin.Context) {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Session ID is required"})
		return
	}

	if err := api.iflowService.DeleteSession(sessionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetMessages godoc
// @Summary Get conversation messages
// @Description Get messages from a conversation session
// @Tags conversation
// @Produce json
// @Param session_id path string true "Session ID"
// @Param limit query int false "Limit messages" default(10)
// @Success 200 {object} gin.H
// @Router /conversation/session/{session_id}/messages [get]
func (api *ConversationAPI) GetMessages(c *gin.Context) {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Session ID is required"})
		return
	}

	session, err := api.iflowService.GetSession(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := c.GetInt("limit"); err == nil && l > 0 {
			limit = l
		}
	}

	messages := session.GetMessages(limit)

	c.JSON(http.StatusOK, gin.H{
		"session_id": sessionID,
		"messages":   messages,
		"total":      len(messages),
	})
}

// GetContext godoc
// @Summary Get conversation context
// @Description Get the context of a conversation session
// @Tags conversation
// @Produce json
// @Param session_id path string true "Session ID"
// @Success 200 {object} gin.H
// @Router /conversation/session/{session_id}/context [get]
func (api *ConversationAPI) GetContext(c *gin.Context) {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Session ID is required"})
		return
	}

	session, err := api.iflowService.GetSession(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	context := session.GetContext()

	c.JSON(http.StatusOK, gin.H{
		"session_id": sessionID,
		"context":    context,
	})
}

// ListSessions godoc
// @Summary List conversation sessions
// @Description List all conversation sessions
// @Tags conversation
// @Produce json
// @Param user_id query string false "Filter by user ID"
// @Success 200 {object} gin.H
// @Router /conversation/sessions [get]
func (api *ConversationAPI) ListSessions(c *gin.Context) {
	userID := c.Query("user_id")

	sessions := api.iflowService.ListSessions(userID)

	c.JSON(http.StatusOK, gin.H{
		"sessions": sessions,
		"total":    len(sessions),
	})
}

// ClearMessages godoc
// @Summary Clear conversation messages
// @Description Clear all messages from a conversation session
// @Tags conversation
// @Produce json
// @Param session_id path string true "Session ID"
// @Success 200 {object} gin.H
// @Router /conversation/session/{session_id}/clear [post]
func (api *ConversationAPI) ClearMessages(c *gin.Context) {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Session ID is required"})
		return
	}

	session, err := api.iflowService.GetSession(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	session.ClearMessages()

	c.JSON(http.StatusOK, gin.H{
		"session_id": sessionID,
		"message":    "Messages cleared",
	})
}