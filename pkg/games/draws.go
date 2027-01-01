package games

import (
	"fmt"
	"net/http"

	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/utils"
)

// OfferDraw NEED TO CHECK THIS. Things could go wrong if cmp is playing both sides
func OfferDraw(id, userID, color string) (bool, error) {
	unlock := lockGame(id)
	defer unlock()

	game, err := db.GetGame2(id)
	if err != nil {
		return false, utils.NewHTTPError(
			http.StatusInternalServerError, "DB Error: "+err.Error())
	}
	if game.ID == "" {
		return false, utils.NewHTTPError(
			http.StatusNotFound,
			fmt.Sprintf("no game found for id %s", id))
	}

	//check that game is still live
	if game.Winner != "pending" {
		return false, utils.NewHTTPError(
			http.StatusBadRequest, "no moves allowed, game is finished")
	}

	// check if user is playing this game
	if !game.HasPlayer(userID) {
		return false, utils.NewHTTPError(http.StatusBadRequest, "not your game")
	}

	// check if user is proper color
	if !game.UserIsColor(userID, color) {
		return false, utils.NewHTTPError(http.StatusBadRequest,
			fmt.Sprintf("you are not playing as %s", color))
	}

	didEndGame, err := applyDrawOffer(game, color)
	if err != nil {
		return false, utils.NewHTTPError(http.StatusInternalServerError, "DB Error: "+err.Error())
	}

	return didEndGame, nil
}

func OfferDrawForMove(id, playerID string, gameMove models.GameMove) (bool, error) {
	unlock := lockGame(id)
	defer unlock()

	game, err := db.GetGame2(id)
	if err != nil {
		return false, fmt.Errorf("%w: load game: %w", ErrMoveStorage, err)
	}
	if game.ID == "" {
		return false, fmt.Errorf("%w: %s", ErrGameNotFound, id)
	}
	if game.Winner != "pending" || len(game.MoveList) != gameMove.Index || !game.IsUsersTurn(playerID) {
		return false, fmt.Errorf("%w: draw offer is for a turn that is no longer current", ErrInvalidMove)
	}

	// Validate the submitted move before its draw offer can change the game
	chessGame, err := ParseGame(game)
	if err != nil {
		return false, fmt.Errorf("parse stored game for draw offer: %w", err)
	}
	err = chessGame.MoveStr(gameMove.Move)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrInvalidMove, err)
	}

	didEndGame, err := applyDrawOffer(game, game.TurnColor())
	if err != nil {
		return false, fmt.Errorf("%w: save draw offer: %w", ErrMoveStorage, err)
	}

	return didEndGame, nil
}

func applyDrawOffer(game models.Game2, color string) (bool, error) {
	// check if the other player has a draw offer
	opponentColor := GetOpponentColor(color)
	opponentWillDraw := false
	if opponentColor == "white" {
		opponentWillDraw = game.WhiteWillDraw
	} else if opponentColor == "black" {
		opponentWillDraw = game.BlackWillDraw
	}

	if opponentWillDraw {
		// draw the game
		_, err := db.DrawGame(game.ID, "mutual")
		if err != nil {
			return false, err
		}

		// hack for now, since game is finished mirror it on lichess and update the
		// lichessID. lichess stuff should be moved to a lichess bot service later
		// this is currently in the move, draw and resign func
		game, err = db.GetGame2(game.ID)
		if err != nil {
			fmt.Printf("error mirroring %s to lichess %s", game.ID, err.Error())
		}
		_, err = CreateLichessGame(game)
		if err != nil {
			fmt.Printf("error mirroring %s to lichess %s", game.ID, err.Error())
		}

		PublishGameUpdates(game.ID)

		return true, nil
	}

	// update will draw state
	_, err := db.UpdateWillDraw(game.ID, color, true)
	if err != nil {
		return false, err
	}

	return false, nil
}

func ClearDrawOffer(id, userID, color string) error {
	// get the current game from the DB
	game, err := db.GetGame2(id)
	if err != nil {
		return utils.NewHTTPError(http.StatusInternalServerError, "DB Error: "+err.Error())
	}
	if game.ID == "" {
		return utils.NewHTTPError(http.StatusNotFound, fmt.Sprintf("no game found for id %s", id))
	}

	// check that game is still live
	if game.Winner != "pending" {
		return utils.NewHTTPError(http.StatusBadRequest, "cannot clear draw offer, game is finished")
	}
	// check if user is playing this game
	if !game.HasPlayer(userID) {
		return utils.NewHTTPError(http.StatusBadRequest, "not your game")
	}

	// check if user is proper color
	if !game.UserIsColor(userID, color) {
		return utils.NewHTTPError(http.StatusBadRequest,
			fmt.Sprintf("you are not playing as %s", color))
	}

	// clear the draw offer
	_, err = db.UpdateWillDraw(id, color, false)
	if err != nil {
		return utils.NewHTTPError(http.StatusInternalServerError, "DB Error: "+err.Error())
	}

	return nil
}
