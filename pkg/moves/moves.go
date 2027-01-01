package moves

import (
	"fmt"
	"net/http"

	"github.com/sirupsen/logrus"
	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/games"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/utils"
	"github.com/thinktt/yowapi/pkg/workers"
)

func SubmitMove(game models.Game2, moveRes models.MoveRes) error {
	player := game.WhitePlayer
	if game.TurnColor() == "black" {
		player = game.BlackPlayer
	}
	if player.Type != "cmp" {
		return fmt.Errorf("%w: it is not the computer's turn", games.ErrInvalidMove)
	}

	log := logrus.WithField("gameId", game.ID)

	move, err := workers.GetMoveFromEngineResponse(moveRes, log)
	if err != nil {
		return fmt.Errorf("%w: %v", games.ErrInvalidMove, err)
	}

	move, err = workers.GetEngineMove(game, move)
	if err != nil {
		return fmt.Errorf("%w: %v", games.ErrInvalidMove, err)
	}

	// create a game move from our move submission
	gameMove := models.GameMove{
		Index: moveRes.Index,
		Move:  move,
	}

	// if the worker will accept a draw and the opponent already offered one,
	// the draw will conclude the game, we return without playing the move
	var didEndGame bool
	if moveRes.WillAcceptDraw {
		didEndGame, err = games.OfferDraw(game.ID, player.ID, game.TurnColor())
	}
	drawErr, isDrawError := err.(*utils.HTTPError)
	if isDrawError && drawErr.StatusCode == http.StatusBadRequest {
		return fmt.Errorf("%w: %s", games.ErrInvalidMove, drawErr.Message)
	}
	if isDrawError && drawErr.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%w: %s", games.ErrGameNotFound, game.ID)
	}
	if isDrawError {
		return fmt.Errorf("%w: %s", games.ErrMoveStorage, drawErr.Message)
	}
	if err != nil {
		return err
	}
	if didEndGame {
		return nil
	}

	// no draw resolution so send move to the game
	err = games.AddMove(game.ID, player.ID, gameMove)
	if err != nil {
		return err
	}

	err = db.AddMoveTelemetry(moveRes)
	if err != nil {
		log.WithError(err).Warn("unable to record accepted move telemetry")
	}

	return nil
}
