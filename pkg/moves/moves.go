package moves

import (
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
		return utils.NewHTTPError(http.StatusBadRequest, "it is not the computer's turn")
	}

	log := logrus.WithField("gameId", game.ID)

	move, err := workers.GetMoveFromEngineResponse(moveRes, log)
	if err != nil {
		return utils.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	move, err = workers.GetEngineMove(game, move)
	if err != nil {
		return utils.NewHTTPError(http.StatusBadRequest, err.Error())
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
