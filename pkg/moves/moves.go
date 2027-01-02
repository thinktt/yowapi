package moves

import (
	"encoding/json"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/events"
	"github.com/thinktt/yowapi/pkg/games"
	"github.com/thinktt/yowapi/pkg/lichess"
	"github.com/thinktt/yowapi/pkg/models"
	"github.com/thinktt/yowapi/pkg/workers"
)

func Start() error {
	err := workers.Start(SubmitMove)
	return err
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

	// create a game move from our move submission
	gameMove := models.GameMove{
		Index: moveRes.Index,
		Move:  move,
	}

	// if the worker will accept a draw and the opponent already offered one,
	// the draw will conclude the game, we return without playing the move
	var didEndGame bool
	if moveRes.WillAcceptDraw {
		didEndGame, err = games.OfferDraw(game.ID, player.ID, game.TurnColor(), &moveRes.Index)
	}
	if err != nil {
		return err
	}
	if didEndGame {
		return nil
	}

	// no draw resolution so send move to the game
	updatedGame, err := games.AddMove2(game.ID, player.ID, gameMove)
	if err != nil {
		return err
	}

	err = db.AddMoveTelemetry(moveRes)
	if err != nil {
		log.WithError(err).Warn("unable to record accepted move telemetry")
	}

	// if the game has finished then add it to lichess
	var mirrorErr error
	if updatedGame.Winner != "pending" && updatedGame.LichessID == "" {
		mirrorErr = createLichessGame(&updatedGame)
	}
	if mirrorErr != nil {
		log.WithError(mirrorErr).Warn("unable to mirror finished game to Lichess")
	}

	err = PublishGameUpdates(updatedGame)
	if err != nil {
		log.WithError(err).Warn("unable to publish game update")
		return nil
	}

	err = workers.RequestMove(updatedGame)
	if err != nil {
		log.WithError(err).Warn("unable to request next worker move")
	}

	return nil
}

// PublishGameUpdates sends the current game state to subscribers
func PublishGameUpdates(game models.Game2) error {
	gameUpdate := games.GetGameUpdate(game)

	jsonData, err := json.Marshal(gameUpdate)
	if err != nil {
		return fmt.Errorf("encode game update: %w", err)
	}

	events.Pub.PublishMessage(game.ID, string(jsonData))
	return nil
}

func createLichessGame(game *models.Game2) error {
	pgn, err := games.GetPGN(game.ID)
	if err != nil {
		return fmt.Errorf("build PGN for Lichess: %w", err)
	}

	lichessInfo, err := lichess.ImportGame(pgn)
	if err != nil {
		return fmt.Errorf("import game into Lichess: %w", err)
	}

	_, err = db.UpdateLichessID(game.ID, lichessInfo.ID)
	if err != nil {
		return fmt.Errorf("save Lichess ID: %w", err)
	}

	game.LichessID = lichessInfo.ID
	return nil
}
