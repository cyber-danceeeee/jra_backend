package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMutationRequiresSameOriginHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/save", requireMutation(), func(c *gin.Context) { c.Status(204) })
	cases := []struct {
		origin, header string
		want           int
	}{
		{"", "", 403},
		{"http://example.net", "1", 403},
		{"http://example.test", "1", 204},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodPost, "http://example.test/save", nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		if tc.header != "" {
			req.Header.Set("X-Admin-Request", tc.header)
		}
		response := httptest.NewRecorder()
		r.ServeHTTP(response, req)
		if response.Code != tc.want {
			t.Errorf("origin %q, header %q: got %d, want %d", tc.origin, tc.header, response.Code, tc.want)
		}
	}
}
