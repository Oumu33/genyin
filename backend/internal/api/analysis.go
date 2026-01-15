package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/service"
)

type AnalysisAPI struct {
	analyzer *service.Analyzer
}

func NewAnalysisAPI(analyzer *service.Analyzer) *AnalysisAPI {
	return &AnalysisAPI{
		analyzer: analyzer,
	}
}

// AnalyzeQuestion godoc
// @Summary Analyze question
// @Description Analyze a natural language question and provide intelligent analysis
// @Tags analysis
// @Accept json
// @Produce json
// @Param request body service.AnalysisRequest true "Analysis request"
// @Success 200 {object} service.AnalysisResult
// @Router /analysis/question [post]
func (api *AnalysisAPI) AnalyzeQuestion(c *gin.Context) {
	var req service.AnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := api.analyzer.AnalyzeQuestion(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}