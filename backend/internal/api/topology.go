package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/model"
	"github.com/genyin/genyin/internal/service"
)

type TopologyAPI struct {
	service *service.TopologyService
}

func NewTopologyAPI(service *service.TopologyService) *TopologyAPI {
	return &TopologyAPI{
		service: service,
	}
}

// GetGraph godoc
// @Summary Get topology graph
// @Description Get the network topology graph
// @Tags topology
// @Produce json
// @Success 200 {object} model.TopologyGraph
// @Router /topology/graph [get]
func (api *TopologyAPI) GetGraph(c *gin.Context) {
	graph, err := api.service.GetGraph(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, graph)
}

// GetDevices godoc
// @Summary Get devices
// @Description Get all devices in the topology
// @Tags topology
// @Produce json
// @Success 200 {array} model.Device
// @Router /topology/devices [get]
func (api *TopologyAPI) GetDevices(c *gin.Context) {
	devices, err := api.service.GetDevices(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, devices)
}

// GetConnections godoc
// @Summary Get connections
// @Description Get all connections in the topology
// @Tags topology
// @Produce json
// @Success 200 {array} model.Connection
// @Router /topology/connections [get]
func (api *TopologyAPI) GetConnections(c *gin.Context) {
	connections, err := api.service.GetConnections(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, connections)
}

// Discover godoc
// @Summary Discover topology
// @Description Auto-discover network topology
// @Tags topology
// @Accept json
// @Produce json
// @Param request body model.TopologyDiscoveryRequest true "Discovery parameters"
// @Success 200 {object} model.TopologyDiscoveryResult
// @Router /topology/discover [post]
func (api *TopologyAPI) Discover(c *gin.Context) {
	var req model.TopologyDiscoveryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := api.service.Discover(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}