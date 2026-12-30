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
	return workers.Start(HandleMoveResponse)
}

func SubmitMove(playerID string, moveData models.MoveData) error {
	game, didPlayMove, err := games.AddMove(playerID, moveData)
	if err != nil {
		return err
	}

	log := logrus.WithFields(logrus.Fields{"gameId": moveData.GameId, "index": moveData.Index})
	if didPlayMove && moveData.Type != "user" {
		err = db.AddMoveTelemetry(moveData)
		if err != nil {
			log.WithError(err).Warn("unable to record accepted move telemetry")
		}
	}

	err = PublishAndRequestMove(game)
	if err != nil {
		log.WithError(err).Error("unable to request the next worker move")
	}
	return nil
}

func PublishAndRequestMove(game models.Game2) error {
	games.PublishGameUpdate(game)

	if game.Winner != "pending" {
		return nil
	}
	cmpName, workerTag := currentEnginePlayer(game)
	if cmpName == "" {
		return nil
	}

	err := workers.RequestMove(game, cmpName, workerTag)
	if err != nil {
		return fmt.Errorf("request worker move: %w", err)
	}
	return nil
}
