package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"stocker/pkg/apidef"

	"github.com/gin-gonic/gin"
)

type stubController struct{}

func (stubController) Register(r gin.IRoutes) {
	apidef.EndpointSpec{Verb: apidef.GET, Path: "/health"}.RegisterOn(r, func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

func TestRouter_SetupRegistersEndpointsUnderAPIPrefix(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	NewRouter(stubController{}).Setup(r)

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}

	if got, want := w.Body.String(), `{"status":"ok"}`; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}
