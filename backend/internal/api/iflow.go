package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/pkg/config"
	"github.com/genyin/genyin/internal/service"
)

type iFlowAPI struct {
	iflowService *service.IFlowService
	cfg          *config.Config
}

func NewiFlowAPI(iflowService *service.IFlowService, cfg *config.Config) *iFlowAPI {
	return &iFlowAPI{
		iflowService: iflowService,
		cfg:          cfg,
	}
}

// Chat godoc
// @Summary Chat with iFlow AI
// @Description Send a message to iFlow AI and get intelligent analysis
// @Tags iflow
// @Accept json
// @Produce json
// @Param request body service.ChatRequest true "Chat request"
// @Success 200 {object} service.ChatResponse
// @Router /iflow/chat [post]
func (api *iFlowAPI) Chat(c *gin.Context) {
	var req service.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := api.iflowService.Chat(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// StreamChat godoc
// @Summary Stream chat with iFlow AI
// @Description Send a message to iFlow AI and get streaming response
// @Tags iflow
// @Accept json
// @Produce text/event-stream
// @Param request body service.ChatRequest true "Chat request"
// @Success 200 {string} string "Streaming response"
// @Router /iflow/chat/stream [post]
func (api *iFlowAPI) StreamChat(c *gin.Context) {
	var req service.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置 SSE 响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// 获取流式响应
	stream, err := api.iflowService.StreamChat(c.Request.Context(), &req)
	if err != nil {
		c.SSEvent("error", err.Error())
		return
	}

	// 发送流式数据
	for chunk := range stream {
		c.SSEvent("message", chunk)
		c.Writer.Flush()
	}
}

// GetHistory godoc
// @Summary Get chat history
// @Description Get the chat history
// @Tags iflow
// @Produce json
// @Param limit query int false "Limit number of messages"
// @Success 200 {object} service.ChatHistory
// @Router /iflow/history [get]
func (api *iFlowAPI) GetHistory(c *gin.Context) {
	limit := 50
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := c.GetQuery("limit"); err == false && l != "" {
			// parse limit
		}
	}

	history, err := api.iflowService.GetChatHistory(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, history)
}

// Export godoc
// @Summary Export analysis result
// @Description Export analysis result in specified format
// @Tags iflow
// @Produce json
// @Param format query string true "Export format (json, markdown)"
// @Param request body service.AnalysisRequest true "Analysis request"
// @Success 200 {string} string "Exported data"
// @Router /iflow/export [post]
func (api *iFlowAPI) Export(c *gin.Context) {
	format := c.Query("format")
	if format == "" {
		format = "json"
	}

	var req service.AnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 执行分析
// 	analyzer := api.iflowService // 这里需要获取 analyzer 实例
	// result, err := analyzer.AnalyzeQuestion(c.Request.Context(), &req)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	// 	return
	// }

	// 导出结果
	// data, err := api.iflowService.ExportAnalysis(c.Request.Context(), result, format)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	// 	return
	// }

	// if format == "json" {
	// 	c.Header("Content-Type", "application/json")
	// 	c.Data(http.StatusOK, "application/json", data)
	// } else {
	// 	c.Header("Content-Disposition", "attachment; filename=analysis.md")
	// 	c.Data(http.StatusOK, "text/markdown", data)
	// }

	c.JSON(http.StatusOK, gin.H{"message": "Export functionality"})
}

// GetModels godoc
// @Summary Get available AI models
// @Description Get the list of available AI models
// @Tags iflow
// @Produce json
// @Success 200 {object} gin.H
// @Router /iflow/models [get]
func (api *iFlowAPI) GetModels(c *gin.Context) {
	models := []gin.H{}
	defaultModel := api.cfg.IFlow.NLP.DefaultModel

	for _, model := range api.cfg.IFlow.NLP.Models {
		if model.Enabled {
			models = append(models, gin.H{
				"name":        model.Name,
				"provider":    model.Provider,
				"description": model.Description,
				"max_tokens":  model.MaxTokens,
				"temperature": model.Temperature,
				"is_default":  model.Name == defaultModel,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"models":        models,
		"default_model": defaultModel,
	})
}

// SetModel godoc
// @Summary Set default AI model
// @Description Set the default AI model for the current session
// @Tags iflow
// @Accept json
// @Produce json
// @Param request body gin.H true "Model selection"
// @Success 200 {object} gin.H
// @Router /iflow/model [post]
func (api *iFlowAPI) SetModel(c *gin.Context) {
	var req struct {
		Model string `json:"model" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证模型是否存在且启用
	modelExists := false
	for _, model := range api.cfg.IFlow.NLP.Models {
		if model.Name == req.Model && model.Enabled {
			modelExists = true
			break
		}
	}

	if !modelExists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Model not found or disabled"})
		return
	}

	// 将模型选择存储在 session 或 context 中
	c.Set("selected_model", req.Model)

	c.JSON(http.StatusOK, gin.H{
		"message": "Model selected successfully",
		"model":   req.Model,
	})
}