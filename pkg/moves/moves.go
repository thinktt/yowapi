package moves

import (
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/games"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/workers"
)

func Start() error {
	return workers.Start(SubmitMove)
}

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

	gameMove := models.GameMove{
		Index: moveRes.Index,
		Move:  move,
	}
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
