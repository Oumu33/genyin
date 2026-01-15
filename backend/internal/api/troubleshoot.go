package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/model"
	"github.com/genyin/genyin/internal/service"
)

type TroubleshootAPI struct {
	service *service.TroubleshootService
}

func NewTroubleshootAPI(service *service.TroubleshootService) *TroubleshootAPI {
	return &TroubleshootAPI{
		service: service,
	}
}

// Analyze godoc
// @Summary Analyze problem
// @Description Analyze a problem using metrics, logs, and topology
// @Tags troubleshoot
// @Accept json
// @Produce json
// @Param request body model.TroubleshootRequest true "Troubleshoot parameters"
// @Success 200 {object} model.TroubleshootResult
// @Router /troubleshoot/analyze [post]
func (api *TroubleshootAPI) Analyze(c *gin.Context) {
	var req model.TroubleshootRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := api.service.Analyze(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// RootCauseAnalysis godoc
// @Summary Root cause analysis
// @Description Perform root cause analysis
// @Tags troubleshoot
// @Accept json
// @Produce json
// @Param request body model.TroubleshootRequest true "Troubleshoot parameters"
// @Success 200 {object} model.RootCause
// @Router /troubleshoot/root-cause [post]
func (api *TroubleshootAPI) RootCauseAnalysis(c *gin.Context) {
	var req model.TroubleshootRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := api.service.RootCauseAnalysis(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// AutoFix godoc
// @Summary Auto fix problem
// @Description Automatically fix a problem
// @Tags troubleshoot
// @Accept json
// @Produce json
// @Param request body model.AutoFixRequest true "Auto-fix parameters"
// @Success 200 {object} model.AutoFixResult
// @Router /troubleshoot/auto-fix [post]
func (api *TroubleshootAPI) AutoFix(c *gin.Context) {
	var req model.AutoFixRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := api.service.AutoFix(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}