package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/service"
)

type DatasourceAPI struct {
	datasourceMgr *service.DatasourceManager
}

func NewDatasourceAPI(datasourceMgr *service.DatasourceManager) *DatasourceAPI {
	return &DatasourceAPI{
		datasourceMgr: datasourceMgr,
	}
}

// GetStatus godoc
// @Summary Get datasource status
// @Description Get status of all configured datasources
// @Tags datasources
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /datasources/status [get]
func (api *DatasourceAPI) GetStatus(c *gin.Context) {
	status := api.datasourceMgr.GetDatasourceStatus()
	c.JSON(http.StatusOK, status)
}

// Query godoc
// @Summary Query specific datasource
// @Description Query data from a specific datasource
// @Tags datasources
// @Accept json
// @Produce json
// @Param request body service.QueryRequest true "Query request"
// @Success 200 {object} service.QueryResult
// @Router /datasources/query [post]
func (api *DatasourceAPI) Query(c *gin.Context) {
	var req service.QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := api.datasourceMgr.Query(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// QueryAll godoc
// @Summary Query all datasources
// @Description Query data from all configured datasources
// @Tags datasources
// @Accept json
// @Produce json
// @Param request body service.QueryRequest true "Query request"
// @Success 200 {array} service.QueryResult
// @Router /datasources/query-all [post]
func (api *DatasourceAPI) QueryAll(c *gin.Context) {
	var req service.QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := api.datasourceMgr.QueryAll(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}