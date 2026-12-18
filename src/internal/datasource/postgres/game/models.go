package game

import "github.com/google/uuid"

type GameModel struct {
	ID             uuid.UUID  `db:"id"`
	Cells          [][]int32  `db:"cells"`
	Opponent       string     `db:"opponent"`
	Status         string     `db:"status"`
	UserID         uuid.UUID  `db:"user_id"`
	SecondPlayerID *uuid.UUID `db:"second_player_id"`
	TurnUserID     *uuid.UUID `db:"turn_user_id"`
	WinnerID       *uuid.UUID `db:"winner_id"`
}
