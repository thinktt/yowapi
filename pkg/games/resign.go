package games

import (
	"fmt"

	"github.com/thinktt/yowapi/pkg/db"
)

func Resign(id, userID, color string) error {
	// get the current game from the DB
	game, err := db.GetGame2(id)
	if err != nil {
		return fmt.Errorf("load game: %w", err)
	}
	if game.ID == "" {
		return fmt.Errorf("%w: %s", ErrGameNotFound, id)
	}

	// check that game is still live
	if game.Winner != "pending" {
		return fmt.Errorf("%w: cannot resign, game is finished", ErrInvalidGameAction)
	}

	// check if user is playing this game
	if !game.HasPlayer(userID) {
		return fmt.Errorf("%w: not your game", ErrInvalidGameAction)
	}

	// check if user is proper color
	if !game.UserIsColor(userID, color) {
		return fmt.Errorf("%w: you are not playing as %s", ErrInvalidGameAction, color)
	}

	// update the game to reflect the resignation
	_, err = db.ResignGame(id, color)
	if err != nil {
		return fmt.Errorf("save resignation: %w", err)
	}

	// hack for now, since game is finished mirror it on lichess and update the
	// lichessID. lichess stuff should be moved to a lichess bot service later
	// this is currently in the move, draw and resign func
	game, err = db.GetGame2(id)
	if err != nil {
		fmt.Printf("error mirroring %s to lichess %s", game.ID, err.Error())
	}
	_, err = CreateLichessGame(game)
	if err != nil {
		fmt.Printf("error mirroring %s to lichess %s", game.ID, err.Error())
	}

	// publish the game update
	PublishGameUpdates(id)

	return nil
}
