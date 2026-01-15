package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/model"
	"github.com/genyin/genyin/internal/service"
)

type AlertAPI struct {
	service *service.AlertService
}

func NewAlertAPI(service *service.AlertService) *AlertAPI {
	return &AlertAPI{
		service: service,
	}
}

// List godoc
// @Summary List alerts
// @Description List all alerts
// @Tags alerts
// @Produce json
// @Param status query string false "Filter by status"
// @Success 200 {object} model.AlertListResponse
// @Router /alerts [get]
func (api *AlertAPI) List(c *gin.Context) {
	status := c.Query("status")

	result, err := api.service.List(c.Request.Context(), status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Get godoc
// @Summary Get alert
// @Description Get a specific alert by ID
// @Tags alerts
// @Produce json
// @Param id path string true "Alert ID"
// @Success 200 {object} model.Alert
// @Router /alerts/{id} [get]
func (api *AlertAPI) Get(c *gin.Context) {
	id := c.Param("id")

	alert, err := api.service.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, alert)
}

// Create godoc
// @Summary Create alert
// @Description Create a new alert
// @Tags alerts
// @Accept json
// @Produce json
// @Param request body model.CreateAlertRequest true "Alert data"
// @Success 200 {object} model.Alert
// @Router /alerts [post]
func (api *AlertAPI) Create(c *gin.Context) {
	var req model.CreateAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	alert, err := api.service.Create(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, alert)
}

// Update godoc
// @Summary Update alert
// @Description Update an existing alert
// @Tags alerts
// @Accept json
// @Produce json
// @Param id path string true "Alert ID"
// @Param request body model.UpdateAlertRequest true "Alert data"
// @Success 200 {object} model.Alert
// @Router /alerts/{id} [put]
func (api *AlertAPI) Update(c *gin.Context) {
	id := c.Param("id")

	var req model.UpdateAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	alert, err := api.service.Update(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, alert)
}

// Delete godoc
// @Summary Delete alert
// @Description Delete an alert
// @Tags alerts
// @Produce json
// @Param id path string true "Alert ID"
// @Success 200 {object} map[string]string
// @Router /alerts/{id} [delete]
func (api *AlertAPI) Delete(c *gin.Context) {
	id := c.Param("id")

	err := api.service.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Alert deleted successfully"})
}