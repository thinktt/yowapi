package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/thinktt/yowapi/pkg/games"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/moves"
	"github.com/thinktt/yowapi/pkg/utils"
)

func submitMove(c *gin.Context) {
	user, err := GetUser(c)
	if err != nil || user == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "sign in to submit a move"})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var moveReq models.MoveSubmission
	err = c.ShouldBindJSON(&moveReq)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	index := *moveReq.Index
	isComputerMove := moveReq.Type == "book" || moveReq.Type == "engine"

	game, err := games.GetGame(moveReq.GameId)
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

	moveData := models.MoveData{
		GameId:         game.ID,
		Index:          index,
		Type:           moveReq.Type,
		AlgebraMove:    moveReq.AlgebraMove,
		CoordinateMove: moveReq.CoordinateMove,
		RealTime:       moveReq.RealTime,
		WorkTime:       moveReq.WorkTime,
		SearchID:       moveReq.SearchID,
		Warning:        moveReq.Warning,
	}
	if isComputerMove {
		moveData.Platform = "js/wasm"
	}

	err = moves.SubmitMove(playerID, moveData)
	if err == nil {
		c.JSON(http.StatusCreated, gin.H{"message": "move successfully added"})
		return
	}

	httpErr, ok := err.(*utils.HTTPError)
	if ok {
		c.JSON(httpErr.StatusCode, gin.H{"error": httpErr.Message})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}

func getMoveSubmitter(game models.Game2, userID string, isComputerMove bool) string {
	playerToMove := game.WhitePlayer
	opponent := game.BlackPlayer
	if game.TurnColor() == "black" {
		playerToMove = game.BlackPlayer
		opponent = game.WhitePlayer
	}

	isComputerTurn := playerToMove.Type == "cmp"
	if isComputerMove != isComputerTurn {
		return ""
	}

	// On a computer turn, the human opponent submits on its behalf
	submitter := playerToMove
	if isComputerTurn {
		submitter = opponent
	}
	if submitter.Type == "cmp" || submitter.ID != userID {
		return ""
	}

	return playerToMove.ID
}
