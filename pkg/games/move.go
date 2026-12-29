package games

import (
	"fmt"
	"net/http"

	"github.com/notnil/chess"
	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/utils"
	"go.mongodb.org/mongo-driver/mongo"
)

// AddMove validates and adds a move to the game, and then triggers an event
// message that moves were added, it returns cutsom HTTPErrors so errors can
// play nicely with an http routers
func AddMove(id string, userID string, moveData models.MoveData2) error {
	return addMove(userID, models.MoveData{
		GameId: id, Index: moveData.Index, AlgebraMove: moveData.Move,
	})
}

func AddSubmittedMove(userID string, moveData models.MoveData) error {
	switch moveData.Type {
	case "user", "book", "engine":
		return addMove(userID, moveData)
	default:
		return utils.NewHTTPError(http.StatusBadRequest, "move type must be user, book, or engine")
	}
}

func addMove(userID string, moveData models.MoveData) error {
	id := moveData.GameId
	unlock := lockGame(id)
	defer unlock()

	game, err := db.GetGame2(id)
	if err != nil {
		return utils.NewHTTPError(
			http.StatusInternalServerError, "DB Error: "+err.Error())
	}
	if game.ID == "" {
		return utils.NewHTTPError(
			http.StatusNotFound,
			fmt.Sprintf("no game found for id %s", id))
	}

	//check that game is still live
	if game.Winner != "pending" {
		return utils.NewHTTPError(
			http.StatusBadRequest, "no moves allowed, game is finished")
	}

	if !game.HasPlayer(userID) {
		return utils.NewHTTPError(http.StatusBadRequest, "not your game")
	}

	// check if the move is at valid index
	if len(game.MoveList) != moveData.Index {
		return utils.NewHTTPError(http.StatusBadRequest,
			fmt.Sprintf("invalid move index, next move index is %d", len(game.MoveList)))
	}

	if moveData.Type != "" {
		err = checkMoveSubmitter(game, userID, moveData.Type)
		if err != nil {
			return err
		}
	}

	// check if it is this user's turn
	if moveData.Type == "" && !game.IsUsersTurn(userID) {
		return utils.NewHTTPError(http.StatusBadRequest, "not your turn")
	}

	// parse the db game into chessGame object
	chessGame, err := ParseGame(game)
	if err != nil {
		return utils.NewHTTPError(
			http.StatusInternalServerError, "Error parsing db game for this move: "+err.Error())
	}

	move := moveData.AlgebraMove
	if moveData.CoordinateMove != "" {
		move = moveData.CoordinateMove
		chess.UseNotation(chess.UCINotation{})(chessGame)
	}

	err = chessGame.MoveStr(move)
	if err != nil {
		return utils.NewHTTPError(http.StatusBadRequest,
			fmt.Sprintf("Invalid move: %s", err.Error()))
	}

	// Store moves in algebraic notation even if the caller sent coordinates
	chess.UseNotation(chess.AlgebraicNotation{})(chessGame)
	properMove, err := GetProperLastMove(chessGame)
	if err != nil {
		return utils.NewHTTPError(http.StatusInternalServerError,
			fmt.Sprintf("Error parsing last move: %s", err.Error()))
	}

	// check if new move has changed the game status
	winner, method := GetGameStatus(chessGame)

	var result *mongo.UpdateResult
	if winner == "pending" {
		result, err = db.CreateMove(id, properMove, game.TurnColor(), moveData.Index)
	} else {
		result, err = db.UpdateGame(id, properMove, winner, method, moveData.Index)
	}
	if err != nil {
		return utils.NewHTTPError(http.StatusInternalServerError, "DB Error: "+err.Error())
	}
	if result.MatchedCount == 0 {
		return utils.NewHTTPError(http.StatusBadRequest, "game changed before the move was saved")
	}

	if winner != "pending" {
		game, err := db.GetGame2(id)
		if err != nil {
			fmt.Printf("error loading %s to mirror on lichess %s", id, err.Error())
		} else {
			_, err = CreateLichessGame(game)
			if err != nil {
				fmt.Printf("error mirroring %s to lichess %s", id, err.Error())
			}
		}
	}

	PublishGameUpdates(game.ID)

	return nil
}

func checkMoveSubmitter(game models.Game2, userID string, moveType string) error {
	currentPlayer := game.WhitePlayer
	otherPlayer := game.BlackPlayer
	if game.TurnColor() == "black" {
		currentPlayer, otherPlayer = otherPlayer, currentPlayer
	}

	if moveType == "user" {
		if currentPlayer.Type != "cmp" && currentPlayer.ID == userID {
			return nil
		}
		return utils.NewHTTPError(http.StatusForbidden, "it is not your turn")
	}

	if currentPlayer.Type == "cmp" && otherPlayer.Type != "cmp" && otherPlayer.ID == userID {
		return nil
	}
	return utils.NewHTTPError(http.StatusForbidden, "you can only submit a computer move on the computer's turn in your game")
}
