package workers

import (
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/games"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/moveque"
)

func Start(handleMoveResponse func(models.MoveData) error) error {
	return moveque.StartMoveResponseConsumer(handleMoveResponse)
}

func GetDiagnosticMove(moveReq models.MoveReq) (models.MoveData, error) {
	moveResponse, err := moveque.GetDiagnosticMove(moveReq)
	if err != nil || moveResponse.Err != nil {
		return moveResponse, err
	}
	if moveResponse.CoordinateMove == "" && moveResponse.AlgebraMove == "" {
		return moveResponse, nil
	}

	moveResponse.IsDiagnostic = true
	err = db.AddMoveTelemetry(moveResponse)
	if err != nil {
		logrus.WithField("gameId", moveResponse.GameId).WithError(err).Warn("unable to record diagnostic move telemetry")
	}

	return moveResponse, nil
}

func RequestMove(game models.Game2, cmpName, workerTag string) error {
	chessGame, err := games.ParseGame(game)
	if err != nil {
		return fmt.Errorf("parse game for engine move: %w", err)
	}

	uciMoves, err := games.GetUCIMovesFromChessGame(chessGame)
	if err != nil {
		return fmt.Errorf("get UCI moves for engine request: %w", err)
	}

	moveReq := models.MoveReq{
		Moves:          uciMoves,
		CmpName:        cmpName,
		GameId:         game.ID,
		GameSeed:       game.GameSeed,
		WorkerTag:      workerTag,
		RandomOverride: game.RandomOverride,
	}

	// Publish one request. The durable response consumer applies the move later.
	err = moveque.PushMove(moveReq)
	if err != nil {
		return fmt.Errorf("publish engine move request: %w", err)
	}

	return nil
}
