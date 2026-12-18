package provider

import (
	"stocker/internal/presentation/api"
	"stocker/internal/presentation/api/controller"

	"github.com/gin-gonic/gin"
)

// -----------------------------------------------------------------------------------
// ApiProvider groups the HTTP layer's dependencies.
// -----------------------------------------------------------------------------------
type ApiProvider struct {
	gin              *gin.Engine
	healthController *controller.HealthController
	router           *api.Router
}

func (p *Provider) provisionApi() {
	p.provisionControllers()
	p.provisionRouter()
	p.provisionGin()
}

func (p *Provider) provisionControllers() {
	p.healthController = controller.NewHealthController()
}

func (p *Provider) provisionRouter() {
	p.router = api.NewRouter(p.healthController)
}

func (p *Provider) provisionGin() {
	gin.SetMode(p.env.GinMode)

	p.gin = gin.New()
	p.gin.Use(gin.Recovery())
}
