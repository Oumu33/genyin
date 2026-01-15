package api

import (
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

	c.JSON(http.StatusOK, stats)
}