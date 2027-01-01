package games

import (
	"fmt"

	"github.com/thinktt/yowapi/pkg/db"
)

func Abort(id, userID, color string) error {
	// get the current game from the DB
	game, err := db.GetGame2(id)
	if err != nil {
		return fmt.Errorf("load game: %w", err)
	}
	if game.ID == "" {
		return fmt.Errorf("%w: %s", ErrGameNotFound, id)
	}

	//check that game is still live
	if game.Winner != "pending" {
		return fmt.Errorf("%w: no moves allowed, game is finished", ErrInvalidGameAction)
	}

	// check if user is playing this game
	if !game.HasPlayer(userID) {
		return fmt.Errorf("%w: not your game", ErrInvalidGameAction)
	}

	// check if user is proper color
	if !game.UserIsColor(userID, color) {
		return fmt.Errorf("%w: you are not playing as %s", ErrInvalidGameAction, color)
	}

	// check if the game has more than two moves
	if len(game.MoveList) > 2 {
		return fmt.Errorf("%w: cannot abort, too many moves", ErrInvalidGameAction)
	}

	// delete the game
	_, err = db.DeleteGame2(id)
	if err != nil {
		return fmt.Errorf("delete game: %w", err)
	}

	return nil
}
