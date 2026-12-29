package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSubmitMoveRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name       string
		user       string
		body       string
		wantStatus int
		wantError  string
	}{
		{"unsigned caller", "", `{}`, http.StatusUnauthorized, "sign in"},
		{"missing index", "player", `{"gameId":"testgame","type":"user","algebraMove":"e4"}`, http.StatusBadRequest, "nonnegative index"},
		{"negative index", "player", `{"gameId":"testgame","index":-1,"type":"user","algebraMove":"e4"}`, http.StatusBadRequest, "nonnegative index"},
		{"missing move", "player", `{"gameId":"testgame","index":0,"type":"user"}`, http.StatusBadRequest, "playable move"},
		{"unknown type at index zero", "player", `{"gameId":"testgame","index":0,"type":"other","algebraMove":"e4"}`, http.StatusBadRequest, "move type"},
		{"overflowing realTime", "player", `{"gameId":"testgame","index":0,"type":"engine","coordinateMove":"e2e4","realTime":2147483648}`, http.StatusBadRequest, "realTime is out of range"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := gin.New()
			router.POST("/moves", func(c *gin.Context) {
				c.Set("user", test.user)
				submitMove(c)
			})
			request := httptest.NewRequest(http.MethodPost, "/moves", strings.NewReader(test.body))
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != test.wantStatus || !strings.Contains(response.Body.String(), test.wantError) {
				t.Fatalf("got status %d with %s, want %d with %q",
					response.Code, response.Body.String(), test.wantStatus, test.wantError)
			}
		})
	}
}
