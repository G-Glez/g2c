// Package controller contains the API's HTTP handlers.
package controller

import (
	"net/http"

	"stocker/pkg/apidef"

	"github.com/gin-gonic/gin"
)

// -----------------------------------------------------------------------------------
// HealthController exposes the health check endpoint.
// -----------------------------------------------------------------------------------
type HealthController struct{}

// -----------------------------------------------------------------------------------
// NewHealthController creates a HealthController.
// -----------------------------------------------------------------------------------
func NewHealthController() *HealthController {
	return &HealthController{}
}

// -----------------------------------------------------------------------------------
// Register mounts GET /api/health.
// -----------------------------------------------------------------------------------
func (c *HealthController) Register(r gin.IRoutes) {
	apidef.EndpointSpec{Verb: apidef.GET, Path: "/health"}.RegisterOn(r, c.Health)
}

// -----------------------------------------------------------------------------------
// Health responds with the service status.
// -----------------------------------------------------------------------------------
func (c *HealthController) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}
