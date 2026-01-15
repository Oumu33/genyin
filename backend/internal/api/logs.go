package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/model"
	"github.com/genyin/genyin/internal/service"
)

type LogsAPI struct {
	service *service.LogService
}

func NewLogsAPI(service *service.LogService) *LogsAPI {
	return &LogsAPI{
		service: service,
	}
}

// Query godoc
// @Summary Query logs
// @Description Query logs from Loki
// @Tags logs
// @Accept json
// @Produce json
// @Param query body model.LogQuery true "Query parameters"
// @Success 200 {object} model.LogQueryResult
// @Router /logs/query [post]
func (api *LogsAPI) Query(c *gin.Context) {
	var req model.LogQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认值
	if req.Limit == 0 {
		req.Limit = 100
	}

	result, err := api.service.Query(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Labels godoc
// @Summary Get log labels
// @Description Get labels for logs
// @Tags logs
// @Produce json
// @Param name query string true "Label name"
// @Success 200 {object} model.LogLabelResult
// @Router /logs/labels [get]
func (api *LogsAPI) Labels(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name parameter is required"})
		return
	}

// 	labels, err := api.service.Labels(c.Request.Context(), name)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

// 	c.JSON(http.StatusOK, model.LogLabelResult{
// 		Status: "success",
// 		Data:   labels,
// 	})
// }
// 
// Streams godoc
// @Summary Get log streams
// @Description Get streams for logs
// @Tags logs
// @Produce json
// @Param match[] query string true "Match patterns"
// @Param start query string true "Start time"
// @Param end query string true "End time"
// @Success 200 {object} model.LogStreamsResult
// @Router /logs/streams [get]
func (api *LogsAPI) Streams(c *gin.Context) {
	match := c.QueryArray("match[]")
	startStr := c.Query("start")
	endStr := c.Query("end")

	if len(match) == 0 || startStr == "" || endStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "match[], start, and end parameters are required"})
		return
	}

// 	start, err := parseTime(startStr)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start time format"})
// 		return
// 	}
// 
// 	end, err := parseTime(endStr)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end time format"})
// 		return
// 	}
// 
// 	streams, err := api.service.Streams(c.Request.Context(), match, start, end)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 
// 	c.JSON(http.StatusOK, model.LogStreamsResult{
// 		Status: "success",
// 		Data:   streams,
// 	})
}