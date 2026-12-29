package games

import (
	"testing"

	"github.com/thinktt/yowapi/pkg/models"
)

func TestCheckMoveSubmitter(t *testing.T) {
	human := models.Player{ID: "player", Type: "lichess"}
	computer := models.Player{ID: "Wizard", Type: "cmp"}
	whiteTurn := models.Game2{WhitePlayer: human, BlackPlayer: computer}
	blackTurn := models.Game2{WhitePlayer: human, BlackPlayer: computer, MoveList: []string{"e4"}}
	computerWhite := models.Game2{WhitePlayer: computer, BlackPlayer: human}

	tests := []struct {
		name     string
		game     models.Game2
		user     string
		moveType string
		allowed  bool
	}{
		{"human on own turn", whiteTurn, "player", "user", true},
		{"human on computer turn", blackTurn, "player", "user", false},
		{"user with same name as personality", blackTurn, "Wizard", "user", false},
		{"book on computer turn", blackTurn, "player", "book", true},
		{"engine on computer turn", blackTurn, "player", "engine", true},
		{"engine starts as white", computerWhite, "player", "engine", true},
		{"engine on human turn", whiteTurn, "player", "engine", false},
		{"spectator", blackTurn, "spectator", "engine", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := checkMoveSubmitter(test.game, test.user, test.moveType)
			if (err == nil) != test.allowed {
				t.Fatalf("allowed = %t, want %t (error: %v)", err == nil, test.allowed, err)
			}
		})
	}
}
