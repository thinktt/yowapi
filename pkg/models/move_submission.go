package models

// MoveSubmission is the JSON body for POST /moves.
type MoveSubmission struct {
	GameId               string  `json:"gameId" binding:"required"`
	Index                *int    `json:"index" binding:"required,min=0"`
	Type                 string  `json:"type" binding:"required,oneof=user book engine"`
	AlgebraMove          string  `json:"algebraMove,omitempty" binding:"required_without=CoordinateMove"`
	CoordinateMove       string  `json:"coordinateMove,omitempty" binding:"required_without=AlgebraMove"`
	RealTime             *int64  `json:"realTime,omitempty" binding:"omitempty,min=0,max=2147483647"`
	WorkTime             *int    `json:"workTime,omitempty"`
	SearchID             *int    `json:"searchId,omitempty"`
	Warning              *string `json:"warning,omitempty"`
	Err                  *string `json:"err,omitempty" binding:"isdefault"`
	ShouldSkipServerMove bool    `json:"shouldSkipServerMove,omitempty"`
}
