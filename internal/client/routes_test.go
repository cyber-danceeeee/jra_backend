package client

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBusinessQueries(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	group := router.Group("/api/v1/client")
	group.GET("/catalog", catalog)
	group.POST("/odds/query", oddsQuery)
	group.POST("/bets/odds/quote", quoteOdds)
	group.POST("/bets/win5/quote", quoteWin5)
	cases := []struct {
		path, body string
		status     int
		contains   string
	}{
		{"/api/v1/client/catalog", "", 200, `"placeHorses"`},
		{"/api/v1/client/odds/query", `{"selectionMode":"popular","betType":"4"}`, 200, `"rows"`},
		{"/api/v1/client/odds/query", `{"selectionMode":"horses","betType":"1","horses":[1,2,3]}`, 200, `"number":"1"`},
		{"/api/v1/client/odds/query", `{"selectionMode":"horses","betType":"1","horses":[1,1,2]}`, 400, `"error"`},
		{"/api/v1/client/bets/odds/quote", `{"items":[{"betType":"2","combination":"01","units":2}]}`, 200, `"totalYen":200`},
		{"/api/v1/client/bets/win5/quote", `{"items":[{"mode":"3","count":2,"units":3}]}`, 200, `"totalYen":600`},
	}
	for _, test := range cases {
		method := http.MethodPost
		if test.body == "" {
			method = http.MethodGet
		}
		request := httptest.NewRequest(method, test.path, strings.NewReader(test.body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != test.status || !strings.Contains(response.Body.String(), test.contains) {
			t.Errorf("%s: status=%d body=%s", test.path, response.Code, response.Body.String())
		}
	}
}

func TestCatalogRequiresLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router.Group("/api/v1"))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/client/catalog", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d, want 401", response.Code)
	}
}
