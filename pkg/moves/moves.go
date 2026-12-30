package moves

import (
	"github.com/thinktt/yowapi/pkg/games"
	"github.com/thinktt/yowapi/pkg/models"
)

func SubmitMove(gameID, userID string, moveData models.MoveData2) error {
	return games.AddMove(gameID, userID, moveData)
}
