package games

import (
	"fmt"
	"net/http"

	"github.com/notnil/chess"
	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/utils"
)

// AddMove validates a turn and returns the saved game and whether a move was played.
func AddMove(playerID string, moveData models.MoveData) (models.Game2, bool, error) {
	id := moveData.GameId
	unlock := lockGame(id)
	defer unlock()

	game, err := db.GetGame2(id)
	if err != nil {
		return models.Game2{}, false, utils.NewHTTPError(
			http.StatusInternalServerError, "DB Error: "+err.Error())
	}
	if game.ID == "" {
		return models.Game2{}, false, utils.NewHTTPError(
			http.StatusNotFound,
			fmt.Sprintf("no game found for id %s", id))
	}

	//check that game is still live
	if game.Winner != "pending" {
		return models.Game2{}, false, utils.NewHTTPError(
			http.StatusBadRequest, "no moves allowed, game is finished")
	}

	// check if user is playing this game
	if !game.HasPlayer(playerID) {
		return models.Game2{}, false, utils.NewHTTPError(http.StatusBadRequest, "not your game")
	}

	// check if the move is at valid index
	if len(game.MoveList) != moveData.Index {
		return models.Game2{}, false, utils.NewHTTPError(http.StatusBadRequest,
			fmt.Sprintf("invalid move index, next move index is %d", len(game.MoveList)))
	}

	// check if it is this user's turn
	if !game.IsUsersTurn(playerID) {
		return models.Game2{}, false, utils.NewHTTPError(http.StatusBadRequest, "not your turn")
	}

	// parse the db game into chessGame object
	chessGame, err := ParseGame(game)
	if err != nil {
		return models.Game2{}, false, utils.NewHTTPError(
			http.StatusInternalServerError, "Error parsing db game for this move: "+err.Error())
	}

	move := moveData.AlgebraMove
	if moveData.CoordinateMove != "" {
		move = moveData.CoordinateMove
		chess.UseNotation(chess.UCINotation{})(chessGame)
	}
	err = chessGame.MoveStr(move)
	if err != nil {
		return models.Game2{}, false, utils.NewHTTPError(http.StatusBadRequest,
			fmt.Sprintf("Invalid move: %s", err.Error()))
	}

	// get proper last move, trusting chess lib, keeps db notation clean
	chess.UseNotation(chess.AlgebraicNotation{})(chessGame)
	properMove, err := GetProperLastMove(chessGame)
	if err != nil {
		return models.Game2{}, false, utils.NewHTTPError(http.StatusInternalServerError,
			fmt.Sprintf("Error parsing last move: %s", err.Error()))
	}

	playerColor := game.TurnColor()
	opponentWillDraw := game.BlackWillDraw
	if playerColor == "black" {
		opponentWillDraw = game.WhiteWillDraw
	}

	// A mutual draw ends the game without playing the submitted move
	if moveData.WillAcceptDraw && opponentWillDraw {
		result, err := db.DrawGame(id, "mutual")
		if err != nil {
			return models.Game2{}, false, utils.NewHTTPError(http.StatusInternalServerError, "DB Error: "+err.Error())
		}
		if result.MatchedCount == 0 {
			return models.Game2{}, false, utils.NewHTTPError(http.StatusBadRequest, "game is no longer pending")
		}
		game.Winner = "draw"
		game.Method = "mutual"
		game = mirrorFinishedMoveGame(game)
		return game, false, nil
	}

	game.Winner, game.Method = GetGameStatus(chessGame)
	game, err = db.SaveMove(game, properMove, moveData.WillAcceptDraw)
	if err != nil {
		return models.Game2{}, false, utils.NewHTTPError(http.StatusInternalServerError, "DB Error: "+err.Error())
	}
	if game.ID == "" {
		return models.Game2{}, false, utils.NewHTTPError(http.StatusBadRequest, "game changed before the move was saved")
	}

	if game.Winner != "pending" {
		game = mirrorFinishedMoveGame(game)
	}

	return game, true, nil
}

func mirrorFinishedMoveGame(game models.Game2) models.Game2 {
	lichessInfo, err := CreateLichessGame(game)
	if err != nil {
		fmt.Printf("error mirroring %s to lichess %s", game.ID, err.Error())
		return game
	}
	game.LichessID = lichessInfo.ID
	return game
}
