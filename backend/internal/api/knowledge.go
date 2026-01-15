package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/service"
)

type KnowledgeAPI struct {
	knowledge *service.KnowledgeBase
}

func NewKnowledgeAPI(knowledge *service.KnowledgeBase) *KnowledgeAPI {
	return &KnowledgeAPI{
		knowledge: knowledge,
	}
}

// GetKnowledge godoc
// @Summary Get knowledge item
// @Description Get a knowledge item by ID
// @Tags knowledge
// @Produce json
// @Param id path string true "Knowledge item ID"
// @Success 200 {object} service.KnowledgeItem
// @Router /knowledge/{id} [get]
func (api *KnowledgeAPI) GetKnowledge(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID is required"})
		return
	}

	item, err := api.knowledge.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, item)
}

// ListKnowledge godoc
// @Summary List knowledge items
// @Description List all knowledge items, optionally filtered by category
// @Tags knowledge
// @Produce json
// @Param category query string false "Filter by category"
// @Success 200 {object} gin.H
// @Router /knowledge [get]
func (api *KnowledgeAPI) ListKnowledge(c *gin.Context) {
	category := c.Query("category")
	items := api.knowledge.List(category)

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

// SearchKnowledge godoc
// @Summary Search knowledge
// @Description Search knowledge items by query
// @Tags knowledge
// @Produce json
// @Param q query string true "Search query"
// @Param limit query int false "Limit results" default(10)
// @Success 200 {object} gin.H
// @Router /knowledge/search [get]
func (api *KnowledgeAPI) SearchKnowledge(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query is required"})
		return
	}

	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	matches := api.knowledge.Search(query, limit)

	c.JSON(http.StatusOK, gin.H{
		"query":   query,
		"matches": matches,
		"total":   len(matches),
	})
}

// SemanticSearchKnowledge godoc
// @Summary Semantic search knowledge
// @Description Search knowledge items by semantic similarity
// @Tags knowledge
// @Produce json
// @Param q query string true "Search query"
// @Param limit query int false "Limit results" default(10)
// @Success 200 {object} gin.H
// @Router /knowledge/semantic-search [get]
func (api *KnowledgeAPI) SemanticSearchKnowledge(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query is required"})
		return
	}

	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	matches, err := api.knowledge.SemanticSearch(query, limit)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Semantic search not available",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"query":   query,
		"matches": matches,
		"total":   len(matches),
		"search_type": "semantic",
	})
}

// HybridSearchKnowledge godoc
// @Summary Hybrid search knowledge
// @Description Search knowledge items using hybrid approach (keyword + semantic)
// @Tags knowledge
// @Produce json
// @Param q query string true "Search query"
// @Param limit query int false "Limit results" default(10)
// @Success 200 {object} gin.H
// @Router /knowledge/hybrid-search [get]
func (api *KnowledgeAPI) HybridSearchKnowledge(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query is required"})
		return
	}

	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	matches, err := api.knowledge.HybridSearch(query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Hybrid search failed",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"query":   query,
		"matches": matches,
		"total":   len(matches),
		"search_type": "hybrid",
	})
}

// RerankSearchKnowledge godoc
// @Summary Rerank search knowledge
// @Description Search knowledge items with reranking for better relevance
// @Tags knowledge
// @Produce json
// @Param q query string true "Search query"
// @Param limit query int false "Limit results" default(10)
// @Success 200 {object} gin.H
// @Router /knowledge/rerank-search [get]
func (api *KnowledgeAPI) RerankSearchKnowledge(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query is required"})
		return
	}

	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	matches, err := api.knowledge.RerankSearch(query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Rerank search failed",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"query":   query,
		"matches": matches,
		"total":   len(matches),
		"search_type": "rerank",
	})
}

// CreateKnowledge godoc
// @Summary Create knowledge item
// @Description Create a new knowledge item
// @Tags knowledge
// @Accept json
// @Produce json
// @Param request body service.KnowledgeItem true "Knowledge item"
// @Success 201 {object} service.KnowledgeItem
// @Router /knowledge [post]
func (api *KnowledgeAPI) CreateKnowledge(c *gin.Context) {
	var item service.KnowledgeItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := api.knowledge.Add(&item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// UpdateKnowledge godoc
// @Summary Update knowledge item
// @Description Update an existing knowledge item
// @Tags knowledge
// @Accept json
// @Produce json
// @Param id path string true "Knowledge item ID"
// @Param request body service.KnowledgeItem true "Knowledge item"
// @Success 200 {object} service.KnowledgeItem
// @Router /knowledge/{id} [put]
func (api *KnowledgeAPI) UpdateKnowledge(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID is required"})
		return
	}

	var item service.KnowledgeItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item.ID = id
	if err := api.knowledge.Update(&item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, item)
}

// DeleteKnowledge godoc
// @Summary Delete knowledge item
// @Description Delete a knowledge item
// @Tags knowledge
// @Produce json
// @Param id path string true "Knowledge item ID"
// @Success 204
// @Router /knowledge/{id} [delete]
func (api *KnowledgeAPI) DeleteKnowledge(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID is required"})
		return
	}

	if err := api.knowledge.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetCategories godoc
// @Summary Get knowledge categories
// @Description Get all knowledge categories
// @Tags knowledge
// @Produce json
// @Success 200 {object} gin.H
// @Router /knowledge/categories [get]
func (api *KnowledgeAPI) GetCategories(c *gin.Context) {
	categories := api.knowledge.GetCategories()

	c.JSON(http.StatusOK, gin.H{
		"categories": categories,
		"total":      len(categories),
	})
}

// GetStats godoc
// @Summary Get knowledge statistics
// @Description Get knowledge base statistics
// @Tags knowledge
// @Produce json
// @Success 200 {object} gin.H
// @Router /knowledge/stats [get]
func (api *KnowledgeAPI) GetStats(c *gin.Context) {
	stats := api.knowledge.Stats()
	permissionStats := api.knowledge.GetPermissionStats()

	// 合并统计信息
	combinedStats := make(map[string]interface{})
	for k, v := range stats {
		combinedStats[k] = v
	}
	for k, v := range permissionStats {
		combinedStats[k] = v
	}

	c.JSON(http.StatusOK, combinedStats)
}

// GrantPermission godoc
// @Summary Grant permission
// @Description Grant permission to a user for a knowledge item
// @Tags knowledge
// @Produce json
// @Param id path string true "Knowledge item ID"
// @Param user_id query string true "User ID"
// @Param permission query string true "Permission (read, write, delete, admin)"
// @Success 200 {object} gin.H
// @Router /knowledge/{id}/permission [post]
func (api *KnowledgeAPI) GrantPermission(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID is required"})
		return
	}

	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	permissionStr := c.Query("permission")
	if permissionStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Permission is required"})
		return
	}

	permission := service.Permission(permissionStr)
	if err := api.knowledge.GrantPermission(id, userID, permission); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Permission granted",
	})
}

// RevokePermission godoc
// @Summary Revoke permission
// @Description Revoke permission from a user for a knowledge item
// @Tags knowledge
// @Produce json
// @Param id path string true "Knowledge item ID"
// @Param user_id query string true "User ID"
// @Param permission query string true "Permission (read, write, delete, admin)"
// @Success 200 {object} gin.H
// @Router /knowledge/{id}/permission [delete]
func (api *KnowledgeAPI) RevokePermission(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID is required"})
		return
	}

	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	permissionStr := c.Query("permission")
	if permissionStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Permission is required"})
		return
	}

	permission := service.Permission(permissionStr)
	if err := api.knowledge.RevokePermission(id, userID, permission); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Permission revoked",
	})
}

// GetUserPermissions godoc
// @Summary Get user permissions
// @Description Get permissions for a user on a knowledge item
// @Tags knowledge
// @Produce json
// @Param id path string true "Knowledge item ID"
// @Param user_id query string true "User ID"
// @Success 200 {object} gin.H
// @Router /knowledge/{id}/permissions [get]
func (api *KnowledgeAPI) GetUserPermissions(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID is required"})
		return
	}

	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	permissions, err := api.knowledge.GetUserPermissions(id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"knowledge_id": id,
		"user_id":      userID,
		"permissions":  permissions,
	})
}

// SetPublic godoc
// @Summary Set knowledge public status
// @Description Set whether a knowledge item is public or private
// @Tags knowledge
// @Produce json
// @Param id path string true "Knowledge item ID"
// @Param public query bool true "Public status"
// @Success 200 {object} gin.H
// @Router /knowledge/{id}/public [put]
func (api *KnowledgeAPI) SetPublic(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID is required"})
		return
	}

	publicStr := c.Query("public")
	if publicStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Public status is required"})
		return
	}

	public := publicStr == "true"
	if err := api.knowledge.SetPublic(id, public); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Knowledge set to %s", map[bool]string{true: "public", false: "private"}[public]),
	})
}

// RecordSearchFeedback godoc
// @Summary Record search feedback
// @Description Record feedback for a search result
// @Tags knowledge
// @Produce json
// @Param request body service.SearchFeedback true "Search feedback"
// @Success 200 {object} gin.H
// @Router /knowledge/search/feedback [post]
func (api *KnowledgeAPI) RecordSearchFeedback(c *gin.Context) {
	var feedback service.SearchFeedback
	if err := c.ShouldBindJSON(&feedback); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	api.knowledge.RecordSearchFeedback(&feedback)

	c.JSON(http.StatusOK, gin.H{
		"message": "Feedback recorded",
	})
}

// GetSearchMetrics godoc
// @Summary Get search metrics
// @Description Get metrics for a specific query
// @Tags knowledge
// @Produce json
// @Param query query string true "Query"
// @Success 200 {object} gin.H
// @Router /knowledge/search/metrics [get]
func (api *KnowledgeAPI) GetSearchMetrics(c *gin.Context) {
	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query is required"})
		return
	}

	metrics, err := api.knowledge.GetSearchMetrics(query)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, metrics)
}

// GetTopQueries godoc
// @Summary Get top queries
// @Description Get top searched queries
// @Tags knowledge
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Success 200 {object} gin.H
// @Router /knowledge/search/top [get]
func (api *KnowledgeAPI) GetTopQueries(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	queries := api.knowledge.GetTopQueries(limit)

	c.JSON(http.StatusOK, gin.H{
		"queries": queries,
		"total":   len(queries),
	})
}

// GetFailedQueries godoc
// @Summary Get failed queries
// @Description Get queries with high failure rate
// @Tags knowledge
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Success 200 {object} gin.H
// @Router /knowledge/search/failed [get]
func (api *KnowledgeAPI) GetFailedQueries(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	queries := api.knowledge.GetFailedQueries(limit)

	c.JSON(http.StatusOK, gin.H{
		"queries": queries,
		"total":   len(queries),
	})
}

// EvaluateSearchQuality godoc
// @Summary Evaluate search quality
// @Description Evaluate the quality of search for a query
// @Tags knowledge
// @Produce json
// @Param query query string true "Query"
// @Success 200 {object} gin.H
// @Router /knowledge/search/quality [get]
func (api *KnowledgeAPI) EvaluateSearchQuality(c *gin.Context) {
	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query is required"})
		return
	}

	report, err := api.knowledge.EvaluateSearchQuality(query)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, report)
}