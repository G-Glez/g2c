// Package api configures the application's HTTP router.
package api

import "github.com/gin-gonic/gin"

// -----------------------------------------------------------------------------------
// Controller registers its endpoints on the API group.
// -----------------------------------------------------------------------------------
type Controller interface {
	Register(r gin.IRoutes)
}

// -----------------------------------------------------------------------------------
// Router registers all controllers under the /api prefix.
// -----------------------------------------------------------------------------------
type Router struct {
	controllers []Controller
}

// -----------------------------------------------------------------------------------
// NewRouter creates a Router with the specified controllers.
// -----------------------------------------------------------------------------------
func NewRouter(controllers ...Controller) *Router {
	return &Router{controllers: controllers}
}

// -----------------------------------------------------------------------------------
// Setup mounts the controllers on the Gin engine.
// -----------------------------------------------------------------------------------
func (rt *Router) Setup(r *gin.Engine) {
	group := r.Group("/api")

	for _, c := range rt.controllers {
		c.Register(group)
	}
}
