package moves

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/sirupsen/logrus"
	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/games"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/utils"
	"github.com/thinktt/yowapi/pkg/workers"
)

var (
	ErrInvalidMove  = errors.New("invalid move submission")
	ErrGameNotFound = errors.New("game not found")
)

func SubmitMove(game models.Game2, moveRes models.MoveRes) error {
	player := game.WhitePlayer
	if game.TurnColor() == "black" {
		player = game.BlackPlayer
	}
	if player.Type != "cmp" {
		return fmt.Errorf("%w: it is not the computer's turn", ErrInvalidMove)
	}

	log := logrus.WithField("gameId", game.ID)

	move, err := workers.GetMoveFromEngineResponse(moveRes, log)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidMove, err)
	}

	move, err = workers.GetEngineMove(game, move)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidMove, err)
	}

	gameMove := models.GameMove{
		Index: moveRes.Index,
		Move:  move,
	}
	err = games.AddMove(game.ID, player.ID, gameMove)
	// Translate legacy game errors before returning to the caller
	var gameErr *utils.HTTPError
	if errors.As(err, &gameErr) {
		switch gameErr.StatusCode {
		case http.StatusBadRequest:
			return fmt.Errorf("%w: %s", ErrInvalidMove, gameErr.Message)
		case http.StatusNotFound:
			return ErrGameNotFound
		default:
			return errors.New(gameErr.Message)
		}
	}
	if err != nil {
		return err
	}

	err = db.AddMoveTelemetry(moveRes)
	if err != nil {
		log.WithError(err).Warn("unable to record accepted move telemetry")
	}

	return nil
}
