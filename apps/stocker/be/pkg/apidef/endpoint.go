// Package apidef defines the reusable description of an HTTP endpoint.
package apidef

import "github.com/gin-gonic/gin"

// Verb is the HTTP method of an endpoint.
type Verb string

const (
	GET    Verb = "GET"
	POST   Verb = "POST"
	PUT    Verb = "PUT"
	PATCH  Verb = "PATCH"
	DELETE Verb = "DELETE"
)

// EndpointSpec describes an endpoint and knows how to register it on a Gin router.
type EndpointSpec struct {
	Verb Verb
	Path string
}

// RegisterOn registers the handler with the specified HTTP verb.
func (s EndpointSpec) RegisterOn(r gin.IRoutes, handler gin.HandlerFunc) {
	switch s.Verb {
	case GET:
		r.GET(s.Path, handler)
	case POST:
		r.POST(s.Path, handler)
	case PUT:
		r.PUT(s.Path, handler)
	case PATCH:
		r.PATCH(s.Path, handler)
	case DELETE:
		r.DELETE(s.Path, handler)
	}
}
