package main

import (
	"fmt"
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
	var request models.MoveSubmission
	err = c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	index := *request.Index
	isComputerMove := request.Type == "book" || request.Type == "engine"

	game, err := games.GetGame(request.GameId)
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

	if index != len(game.MoveList) {
		message := fmt.Sprintf("invalid move index, next move index is %d", len(game.MoveList))
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	moveText := request.AlgebraMove
	if request.CoordinateMove != "" {
		chessGame, err := games.ParseGame(game)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to parse game"})
			return
		}
		moveText, err = games.GetAlgebraMoveFromChessGame(chessGame, request.CoordinateMove)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	moveData := models.MoveData2{Index: index, Move: moveText}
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
		telemetry := models.MoveData{
			GameId:   game.ID,
			Index:    index,
			Type:     request.Type,
			Platform: "js/wasm",
			RealTime: request.RealTime,
			WorkTime: request.WorkTime,
			SearchID: request.SearchID,
			Warning:  request.Warning,
		}
		err = db.AddMoveTelemetry(telemetry)
		if err != nil {
			logrus.WithField("gameId", request.GameId).WithError(err).Warn("unable to record browser move telemetry")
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
