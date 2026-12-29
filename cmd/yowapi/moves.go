package main

import (
	"fmt"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/games"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/utils"
)

func submitMove(c *gin.Context) {
	user, err := GetUser(c)
	if err != nil || user == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "sign in to submit a move"})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var request struct {
		models.MoveData
		Index *int `json:"index"`
	}
	err = c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	move := request.MoveData
	if move.GameId == "" || request.Index == nil || *request.Index < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gameId and a nonnegative index are required"})
		return
	}
	if move.Err != nil || (move.CoordinateMove == "" && move.AlgebraMove == "") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a playable move is required"})
		return
	}
	switch move.Type {
	case "user", "book", "engine":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "move type must be user, book, or engine"})
		return
	}
	isComputerMove := move.Type == "book" || move.Type == "engine"
	if isComputerMove && move.RealTime != nil && (*move.RealTime < 0 || *move.RealTime > math.MaxInt32) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "realTime is out of range"})
		return
	}

	game, err := games.GetGame(move.GameId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to load game"})
		return
	}
	if game.ID == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "game not found"})
		return
	}

	playerID := getMoveSubmitter(game, user, isComputerMove)
	if playerID == "" {
		c.JSON(http.StatusForbidden, gin.H{"error": "you cannot submit this move for this game"})
		return
	}

	move.Index = *request.Index
	if move.Index != len(game.MoveList) {
		message := fmt.Sprintf("invalid move index, next move index is %d", len(game.MoveList))
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	moveText := move.AlgebraMove
	if move.CoordinateMove != "" {
		chessGame, err := games.ParseGame(game)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to parse game"})
			return
		}
		moveText, err = games.GetAlgebraMoveFromChessGame(chessGame, move.CoordinateMove)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	moveData := models.MoveData2{Index: move.Index, Move: moveText}
	err = games.AddMove(game.ID, playerID, moveData)
	if err != nil {
		httpErr, ok := err.(*utils.HTTPError)
		if ok {
			c.JSON(httpErr.StatusCode, gin.H{"error": httpErr.Message})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if isComputerMove {
		// Keep browser telemetry from claiming a server host or platform
		move.Host = ""
		move.Platform = "js/wasm"
		err = db.AddMoveTelemetry(move)
		if err != nil {
			logrus.WithField("gameId", move.GameId).WithError(err).Warn("unable to record browser move telemetry")
		}
	}

	c.JSON(http.StatusCreated, gin.H{"message": "move successfully added"})
}

func getMoveSubmitter(game models.Game2, user string, isComputerMove bool) string {
	currentPlayer := game.WhitePlayer
	otherPlayer := game.BlackPlayer
	if game.TurnColor() == "black" {
		currentPlayer, otherPlayer = otherPlayer, currentPlayer
	}

	if !isComputerMove && currentPlayer.Type != "cmp" && currentPlayer.ID == user {
		return user
	}
	if isComputerMove && currentPlayer.Type == "cmp" && otherPlayer.Type != "cmp" && otherPlayer.ID == user {
		return currentPlayer.ID
	}
	return ""
}
