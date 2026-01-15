package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/service"
)

type GrafanaAPI struct {
	service *service.GrafanaService
}

func NewGrafanaAPI(service *service.GrafanaService) *GrafanaAPI {
	return &GrafanaAPI{
		service: service,
	}
}

// ListDataSources godoc
// @Summary List Grafana datasources
// @Description List all Grafana datasources
// @Tags grafana
// @Produce json
// @Success 200 {array} service.DataSource
// @Router /grafana/datasources [get]
func (api *GrafanaAPI) ListDataSources(c *gin.Context) {
	datasources, err := api.service.ListDataSources(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, datasources)
}

// CreateDataSource godoc
// @Summary Create Grafana datasource
// @Description Create a new Grafana datasource
// @Tags grafana
// @Accept json
// @Produce json
// @Param datasource body service.DataSource true "Datasource data"
// @Success 200 {object} service.DataSource
// @Router /grafana/datasources [post]
func (api *GrafanaAPI) CreateDataSource(c *gin.Context) {
	var ds service.DataSource
	if err := c.ShouldBindJSON(&ds); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := api.service.CreateDataSource(c.Request.Context(), &ds)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ListDashboards godoc
// @Summary List Grafana dashboards
// @Description List all Grafana dashboards
// @Tags grafana
// @Produce json
// @Success 200 {array} service.Dashboard
// @Router /grafana/dashboards [get]
func (api *GrafanaAPI) ListDashboards(c *gin.Context) {
// 	dashboards, err := api.service.ListDashboards(c.Request.Context())
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 
// 	c.JSON(http.StatusOK, dashboards)
}

// Query godoc
// @Summary Query Grafana
// @Description Query data through Grafana
// @Tags grafana
// @Produce json
// @Param query query string true "Query string"
// @Param start query string true "Start time"
// @Param end query string true "End time"
// @Success 200 {object} map[string]interface{}
// @Router /grafana/query [get]
func (api *GrafanaAPI) Query(c *gin.Context) {
	query := c.Query("query")
	startStr := c.Query("start")
	endStr := c.Query("end")

	if query == "" || startStr == "" || endStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query, start, and end parameters are required"})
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
// // 	result, err := api.service.Query(c.Request.Context(), query, start, end)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 
// 	c.JSON(http.StatusOK, result)
}