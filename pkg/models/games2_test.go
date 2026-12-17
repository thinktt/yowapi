package models

import (
	"encoding/json"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func TestIsUsersTurn(t *testing.T) {
	// Sample player IDs
	whitePlayerID := "mrWhite"
	blackPlayerID := "mrBlack"

	// Mock Game2 with white's turn
	gameWhiteTurn := &Game2{
		WhitePlayer: Player{ID: whitePlayerID},
		BlackPlayer: Player{ID: blackPlayerID},
	}

	// Mock Game2 with black's turn
	gameBlackTurn := &Game2{
		WhitePlayer: Player{ID: whitePlayerID},
		BlackPlayer: Player{ID: blackPlayerID},
		MoveList:    []string{"e4"},
	}

	tests := []struct {
		game     *Game2
		userID   string
		expected bool
		testName string
	}{
		{gameWhiteTurn, whitePlayerID, true, "White player, white's turn"},
		{gameWhiteTurn, blackPlayerID, false, "Black player, white's turn"},
		{gameBlackTurn, blackPlayerID, true, "Black player, black's turn"},
		{gameBlackTurn, whitePlayerID, false, "White player, black's turn"},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			result := tt.game.IsUsersTurn(tt.userID)
			if result != tt.expected {
				t.Errorf("got %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPlayerWorkerTagJSON(t *testing.T) {
	untaggedPlayer := Player{ID: "Wizard", Type: "cmp"}
	untaggedJSON, err := json.Marshal(untaggedPlayer)
	if err != nil {
		t.Fatal(err)
	}
	if string(untaggedJSON) != `{"id":"Wizard","type":"cmp"}` {
		t.Fatalf("got %s", untaggedJSON)
	}

	taggedPlayer := Player{ID: "Wizard", Type: "cmp", WorkerTag: "kingNT"}
	taggedJSON, err := json.Marshal(taggedPlayer)
	if err != nil {
		t.Fatal(err)
	}
	if string(taggedJSON) != `{"id":"Wizard","type":"cmp","workerTag":"kingNT"}` {
		t.Fatalf("got %s", taggedJSON)
	}
}

func TestGame2TagsJSON(t *testing.T) {
	untaggedGame := Game2{ID: "testgame", Tags: []string{}}
	untaggedJSON, err := json.Marshal(untaggedGame)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(untaggedJSON), `"tags"`) {
		t.Fatalf("empty tags should be omitted: %s", untaggedJSON)
	}
	untaggedBSON, err := bson.Marshal(untaggedGame)
	if err != nil {
		t.Fatal(err)
	}
	var untaggedDocument bson.M
	if err := bson.Unmarshal(untaggedBSON, &untaggedDocument); err != nil {
		t.Fatal(err)
	}
	if _, ok := untaggedDocument["tags"]; ok {
		t.Fatalf("empty tags should be omitted from BSON: %v", untaggedDocument)
	}

	taggedGame := Game2{ID: "testgame", Tags: []string{"test3", "halfCPU"}}
	taggedJSON, err := json.Marshal(taggedGame)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(taggedJSON), `"tags":["test3","halfCPU"]`) {
		t.Fatalf("tags missing from JSON: %s", taggedJSON)
	}
	taggedBSON, err := bson.Marshal(taggedGame)
	if err != nil {
		t.Fatal(err)
	}
	var taggedDocument bson.M
	if err := bson.Unmarshal(taggedBSON, &taggedDocument); err != nil {
		t.Fatal(err)
	}
	if _, ok := taggedDocument["tags"]; !ok {
		t.Fatalf("tags missing from BSON: %v", taggedDocument)
	}
}

func TestGameSeedRoundTrip(t *testing.T) {
	zero := uint32(0)
	maximum := ^uint32(0)
	tests := []struct {
		name string
		seed *uint32
	}{
		{name: "missing"},
		{name: "zero", seed: &zero},
		{name: "maximum", seed: &maximum},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := bson.Marshal(Game2{GameSeed: test.seed})
			if err != nil {
				t.Fatal(err)
			}
			var game Game2
			if err := bson.Unmarshal(data, &game); err != nil {
				t.Fatal(err)
			}
			if test.seed == nil {
				if game.GameSeed != nil {
					t.Fatal("missing game seed became present after BSON round trip")
				}
			} else if game.GameSeed == nil || *game.GameSeed != *test.seed {
				t.Fatalf("BSON round trip did not preserve game seed %d", *test.seed)
			}

			for _, payload := range []any{game, MoveReq{GameSeed: game.GameSeed}} {
				data, err := json.Marshal(payload)
				if err != nil {
					t.Fatal(err)
				}
				var fields map[string]json.RawMessage
				if err := json.Unmarshal(data, &fields); err != nil {
					t.Fatal(err)
				}
				value, exists := fields["gameSeed"]
				if test.seed == nil {
					if exists {
						t.Fatalf("%T included a missing game seed: %s", payload, value)
					}
					continue
				}
				var seed uint32
				if !exists || json.Unmarshal(value, &seed) != nil || seed != *test.seed || string(value) == "null" {
					t.Fatalf("%T did not send game seed %d: %s", payload, *test.seed, value)
				}
			}
		})
	}
}
