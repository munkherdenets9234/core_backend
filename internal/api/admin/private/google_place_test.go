package private

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eandstravel/tenantcore/internal/middleware"
	"github.com/eandstravel/tenantcore/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// The service is built on a nil repository: every case here must be refused
// before storage is touched, so a regression would panic rather than pass.
func putGooglePlace(id, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(middleware.ErrorHandler(zap.NewNop(), false))
	Register(e.Group("/admin"), Deps{Tenant: service.NewTenantService(nil)})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/admin/tenants/"+id+"/google-place", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	e.ServeHTTP(w, req)
	return w
}

func TestGooglePlaceRouteRejectsBadInput(t *testing.T) {
	good := "507f1f77bcf86cd799439011"
	cases := map[string][2]string{
		"not json":       {good, `place_id=x`},
		"bad place id":   {good, `{"place_id":"not a place id"}`},
		"too short":      {good, `{"place_id":"abc"}`},
		"invalid tenant": {"nope", `{"place_id":"ChIJN1t_tDeuEmsRUsoyG83frY4"}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if w := putGooglePlace(c[0], c[1]); w.Code != http.StatusBadRequest {
				t.Fatalf("got %d, want 400: %s", w.Code, w.Body.String())
			}
		})
	}
}
