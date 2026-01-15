package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/model"
	"github.com/genyin/genyin/internal/service"
)

type MetricsAPI struct {
	service *service.MetricsService
}

func NewMetricsAPI(service *service.MetricsService) *MetricsAPI {
	return &MetricsAPI{
		service: service,
	}
}

// Query godoc
// @Summary Query metrics
// @Description Query metrics from VictoriaMetrics
// @Tags metrics
// @Accept json
// @Produce json
// @Param query body model.MetricQuery true "Query parameters"
// @Success 200 {object} model.MetricData
// @Router /metrics/query [post]
func (api *MetricsAPI) Query(c *gin.Context) {
	var req model.MetricQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认值
	if req.Step == 0 {
		req.Step = time.Minute
	}

	result, err := api.service.Query(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// QueryRange godoc
// @Summary Query metrics range
// @Description Query metrics range from VictoriaMetrics
// @Tags metrics
// @Accept json
// @Produce json
// @Param query body model.MetricQuery true "Query parameters"
// @Success 200 {object} model.MetricData
// @Router /metrics/query_range [post]
func (api *MetricsAPI) QueryRange(c *gin.Context) {
	var req model.MetricQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := api.service.QueryRange(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Labels godoc
// @Summary Get metric labels
// @Description Get labels for a metric name
// @Tags metrics
// @Produce json
// @Param name query string true "Metric name"
// @Success 200 {object} model.LabelResponse
// @Router /metrics/labels [get]
func (api *MetricsAPI) Labels(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name parameter is required"})
		return
	}

	labels, err := api.service.Labels(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.LabelResponse{
		Status: "success",
		Data:   labels,
	})
}

// Series godoc
// @Summary Get metric series
// @Description Get series for metrics
// @Tags metrics
// @Produce json
// @Param match[] query string true "Match patterns"
// @Param start query string true "Start time"
// @Param end query string true "End time"
// @Success 200 {object} model.SeriesResponse
// @Router /metrics/series [get]
func (api *MetricsAPI) Series(c *gin.Context) {
	match := c.QueryArray("match[]")
	startStr := c.Query("start")
	endStr := c.Query("end")

	if len(match) == 0 || startStr == "" || endStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "match[], start, and end parameters are required"})
		return
	}

	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start time format"})
		return
	}

	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end time format"})
		return
	}

	series, err := api.service.Series(c.Request.Context(), match, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.SeriesResponse{
		Status: "success",
		Data:   series,
	})
}

// Analyze godoc
// @Summary Analyze metrics
// @Description Analyze metrics for anomalies
// @Tags metrics
// @Accept json
// @Produce json
// @Param query body model.MetricAnalysisRequest true "Analysis parameters"
// @Success 200 {object} model.MetricAnalysisResult
// @Router /metrics/analyze [post]
func (api *MetricsAPI) Analyze(c *gin.Context) {
	var req model.MetricAnalysisRequest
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