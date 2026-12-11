package provider

import (
	"stocker/cmd/lambda/handler"

	ginadapter "github.com/awslabs/aws-lambda-go-api-proxy/gin"
	"github.com/caarlos0/env/v11"
)

type envConfig struct {
	GinMode     string `env:"GIN_MODE" envDefault:"release"`
	Environment string `env:"ENVIRONMENT" envDefault:"dev"`
}

// -----------------------------------------------------------------------------------
// Provider holds the Lambda's already-initialized dependencies.
// -----------------------------------------------------------------------------------
type Provider struct {
	env envConfig
	ApiProvider
}

// -----------------------------------------------------------------------------------
// NewProvisionedProvider reads the configuration and builds the dependency graph.
// -----------------------------------------------------------------------------------
func NewProvisionedProvider() *Provider {
	var e envConfig
	if err := env.Parse(&e); err != nil {
		panic(err)
	}

	p := &Provider{env: e}
	p.provisionApi()

	return p
}

// -----------------------------------------------------------------------------------
// Handler returns the Lambda handler with the router already configured.
// Output: handler ready for lambda.Start
// -----------------------------------------------------------------------------------
func (p *Provider) Handler() *handler.Handler {
	p.router.Setup(p.gin)

	return handler.New(ginadapter.NewV2(p.gin))
}
