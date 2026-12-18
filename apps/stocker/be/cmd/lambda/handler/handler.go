package handler

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	ginadapter "github.com/awslabs/aws-lambda-go-api-proxy/gin"
)

// -----------------------------------------------------------------------------------
// Handler adapts API Gateway HTTP API v2 requests to the Gin router.
// -----------------------------------------------------------------------------------
type Handler struct {
	adapter *ginadapter.GinLambdaV2
}

// -----------------------------------------------------------------------------------
// New creates a Handler from the Gin adapter.
// -----------------------------------------------------------------------------------
func New(adapter *ginadapter.GinLambdaV2) *Handler {
	return &Handler{adapter: adapter}
}

// -----------------------------------------------------------------------------------
// HandleRequest processes an API Gateway request and returns its response.
// -----------------------------------------------------------------------------------
func (h *Handler) HandleRequest(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {
	return h.adapter.ProxyWithContext(ctx, req)
}
