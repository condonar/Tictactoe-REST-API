package game

import "github.com/google/uuid"

const (
	Empty   = 0
	PlayerX = 1
	PlayerO = 2

	Computer   = "computer"
	Player     = "player"
	Waiting    = "waiting"
	Turn       = "turn"
	Draw       = "draw"
	Win        = "win"
	InProgress = "in_progress"
)

const BoardSize = 3

type Board struct {
	Cells [][]int
}

type Game struct {
	ID             uuid.UUID
	Board          Board
	Opponent       string
	Result         string
	Status         string
	UserID         uuid.UUID
	SecondPlayerID uuid.UUID
	TurnUserID     uuid.UUID
	WinnerID       uuid.UUID
}

func NewGame(id uuid.UUID, board Board) Game {
	return Game{
		ID:    id,
		Board: board,
	}
}

func NewEmptyGame(id uuid.UUID) Game {
	cells := make([][]int, BoardSize)
	for i := range cells {
		cells[i] = make([]int, BoardSize)
	}
	return NewGame(id, Board{Cells: cells})
}
