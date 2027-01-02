package games

import (
	"fmt"

	"github.com/thinktt/yowapi/pkg/db"
	"github.com/thinktt/yowapi/pkg/models"
)

// AddMove validates and saves a move, then publishes the game update.
func AddMove(id string, userID string, moveData models.GameMove) error {
	unlock := lockGame(id)
	defer unlock()

	game, err := db.GetGame2(id)
	if err != nil {
		return fmt.Errorf("%w: load game: %w", ErrMoveStorage, err)
	}
	if game.ID == "" {
		return fmt.Errorf("%w: %s", ErrGameNotFound, id)
	}

	//check that game is still live
	if game.Winner != "pending" {
		return fmt.Errorf("%w: no moves allowed, game is finished", ErrInvalidMove)
	}

	// check if user is playing this game
	if !game.HasPlayer(userID) {
		return fmt.Errorf("%w: not your game", ErrInvalidMove)
	}

	// check if the move is at valid index
	if len(game.MoveList) != moveData.Index {
		return fmt.Errorf("%w: invalid move index, next move index is %d", ErrInvalidMove, len(game.MoveList))
	}

	// check if it is this user's turn
	if !game.IsUsersTurn(userID) {
		return fmt.Errorf("%w: not your turn", ErrInvalidMove)
	}

	// parse the db game into chessGame object
	chessGame, err := ParseGame(game)
	if err != nil {
		return fmt.Errorf("parse stored game for move: %w", err)
	}

	// attempt to add the move to chessGame
	err = chessGame.MoveStr(moveData.Move)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidMove, err)
	}

	// get proper last move, trusting chess lib, keeps db notation clean
	properMove, err := GetProperLastMove(chessGame)
	if err != nil {
		return fmt.Errorf("parse last move: %w", err)
	}

	// check if new move has changed the game status
	winner, method := GetGameStatus(chessGame)

	// choose db update method based on what needs to be updated
	if winner == "pending" {
		// game is in progress
		_, err = db.CreateMove(id, properMove, game.TurnColor())
	} else {
		// game is over
		_, err = db.UpdateGame(id, properMove, winner, method)

		// hack for now, since game is finished mirror it on lichess and update the
		// lichessID. lichess stuff should be moved to a lichess bot service later
		// this is currently in the move, draw and resign func
		game, err := db.GetGame2(id)
		if err != nil {
			fmt.Printf("error mirroring %s to lichess %s", game.ID, err.Error())
		}
		_, err = CreateLichessGame(game)
		if err != nil {
			fmt.Printf("error mirroring %s to lichess %s", game.ID, err.Error())
		}
	}
	if err != nil {
		return fmt.Errorf("%w: save move: %w", ErrMoveStorage, err)
	}

	// This is the only caller that needs the game returned by PublishGameUpdates
	// Refactor PublishGameUpdates later so publishing does not need to return the game
	updatedGame, err := PublishGameUpdates(game.ID)
	if err == nil && !moveData.ShouldSkipServerMove {
		requestWorkerMove(updatedGame)
	}

	return nil
}

// AddMove2 validates and saves a move, then returns the updated game.
func AddMove2(id string, userID string, moveData models.GameMove) (models.Game2, error) {
	unlock := lockGame(id)
	defer unlock()

	game, err := db.GetGame2(id)
	if err != nil {
		return models.Game2{}, fmt.Errorf("%w: load game: %w", ErrMoveStorage, err)
	}
	if game.ID == "" {
		return models.Game2{}, fmt.Errorf("%w: %s", ErrGameNotFound, id)
	}

	//check that game is still live
	if game.Winner != "pending" {
		return models.Game2{}, fmt.Errorf("%w: no moves allowed, game is finished", ErrInvalidMove)
	}

	// check if user is playing this game
	if !game.HasPlayer(userID) {
		return models.Game2{}, fmt.Errorf("%w: not your game", ErrInvalidMove)
	}

	// check if the move is at valid index
	if len(game.MoveList) != moveData.Index {
		return models.Game2{}, fmt.Errorf("%w: invalid move index, next move index is %d", ErrInvalidMove, len(game.MoveList))
	}

	// check if it is this user's turn
	if !game.IsUsersTurn(userID) {
		return models.Game2{}, fmt.Errorf("%w: not your turn", ErrInvalidMove)
	}

	// parse the db game into chessGame object
	chessGame, err := ParseGame(game)
	if err != nil {
		return models.Game2{}, fmt.Errorf("parse stored game for move: %w", err)
	}

	// attempt to add the move to chessGame
	err = chessGame.MoveStr(moveData.Move)
	if err != nil {
		return models.Game2{}, fmt.Errorf("%w: %v", ErrInvalidMove, err)
	}

	// get proper last move, trusting chess lib, keeps db notation clean
	properMove, err := GetProperLastMove(chessGame)
	if err != nil {
		return models.Game2{}, fmt.Errorf("parse last move: %w", err)
	}

	// check if new move has changed the game status
	winner, method := GetGameStatus(chessGame)

	// choose db update method based on what needs to be updated
	if winner == "pending" {
		// game is in progress
		_, err = db.CreateMove(id, properMove, game.TurnColor())
	} else {
		// game is over
		_, err = db.UpdateGame(id, properMove, winner, method)
	}
	if err != nil {
		return models.Game2{}, fmt.Errorf("%w: save move: %w", ErrMoveStorage, err)
	}

	updatedGame, err := db.GetGame2(game.ID)
	if err != nil {
		return models.Game2{}, fmt.Errorf("move saved, but could not reload game %s: %w", game.ID, err)
	}
	if updatedGame.ID == "" {
		return models.Game2{}, fmt.Errorf("move saved, but could not reload game %s: %w", game.ID, ErrGameNotFound)
	}

	// // This is the only caller that needs the game returned by PublishGameUpdates
	// // Refactor PublishGameUpdates later so publishing does not need to return the game
	// updatedGame, err := PublishGameUpdates(game.ID)
	// if err == nil && !moveData.ShouldSkipServerMove {
	// 	requestWorkerMove(updatedGame)
	// }

	return updatedGame, nil
}
