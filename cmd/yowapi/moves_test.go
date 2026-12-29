package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/thinktt/yowapi/pkg/models"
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
		{"missing index", "player", `{"gameId":"testgame","type":"user","algebraMove":"e4"}`, http.StatusBadRequest, "Index"},
		{"null index", "player", `{"gameId":"testgame","index":null,"type":"user","algebraMove":"e4"}`, http.StatusBadRequest, "Index"},
		{"negative index", "player", `{"gameId":"testgame","index":-1,"type":"user","algebraMove":"e4"}`, http.StatusBadRequest, "Index"},
		{"missing game ID", "player", `{"index":0,"type":"user","algebraMove":"e4"}`, http.StatusBadRequest, "GameId"},
		{"failed worker reply", "player", `{"gameId":"testgame","index":0,"type":"engine","coordinateMove":"e2e4","err":"search failed"}`, http.StatusBadRequest, "Err"},
		{"missing move", "player", `{"gameId":"testgame","index":0,"type":"user"}`, http.StatusBadRequest, "AlgebraMove"},
		{"unknown type at index zero", "player", `{"gameId":"testgame","index":0,"type":"other","algebraMove":"e4"}`, http.StatusBadRequest, "Type"},
		{"overflowing realTime", "player", `{"gameId":"testgame","index":0,"type":"engine","coordinateMove":"e2e4","realTime":2147483648}`, http.StatusBadRequest, "RealTime"},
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

func TestGetMoveSubmitter(t *testing.T) {
	human := models.Player{ID: "player", Type: "lichess"}
	computer := models.Player{ID: "Wizard", Type: "cmp"}
	whiteTurn := models.Game2{WhitePlayer: human, BlackPlayer: computer}
	blackTurn := models.Game2{WhitePlayer: human, BlackPlayer: computer, MoveList: []string{"e4"}}
	computerWhite := models.Game2{WhitePlayer: computer, BlackPlayer: human}

	tests := []struct {
		name           string
		game           models.Game2
		user           string
		isComputerMove bool
		wantPlayer     string
	}{
		{"human on own turn", whiteTurn, "player", false, "player"},
		{"human on computer turn", blackTurn, "player", false, ""},
		{"user with same name as personality", blackTurn, "Wizard", false, ""},
		{"book on computer turn", blackTurn, "player", true, "Wizard"},
		{"engine on computer turn", blackTurn, "player", true, "Wizard"},
		{"engine starts as white", computerWhite, "player", true, "Wizard"},
		{"engine on human turn", whiteTurn, "player", true, ""},
		{"spectator", blackTurn, "spectator", true, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := getMoveSubmitter(test.game, test.user, test.isComputerMove)
			if got != test.wantPlayer {
				t.Fatalf("player = %q, want %q", got, test.wantPlayer)
			}
		})
	}
}
