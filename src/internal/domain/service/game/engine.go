package game

import (
	"errors"
	"fmt"

	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
)

func (s *GameService) nextMove(game Game) (Game, error) {
	if s.isGameOver(game) {
		return Game{}, errors.New("NextMove: game already over")
	}

	board := copyBoard(game.Board.Cells)
	bestScore := -2
	bestRow, bestCol := -1, -1

	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			if board[r][c] != Empty {
				continue
			}
			board[r][c] = PlayerO
			score := minimax(board, false)
			board[r][c] = Empty

			if score > bestScore {
				bestScore = score
				bestRow, bestCol = r, c
			}
		}
	}
	if bestRow < 0 {
		return Game{}, errors.New("NextMove: no valid moves")
	}

	board[bestRow][bestCol] = PlayerO

	updated := NewGame(game.ID, Board{Cells: board})

	return updated, nil
}

func (s *GameService) validateBoard(current Game, updated Game, symbol int) error {
	if current.ID != updated.ID {
		return fmt.Errorf("Validateboard: id mismatch: %w", apperrors.ErrValidation)
	}

	cur := current.Board.Cells
	upd := updated.Board.Cells

	if !isValidShape(upd) {
		return fmt.Errorf("Validateboard: invalid board size: %w", apperrors.ErrInvalidArgument)
	}

	newMoves := 0

	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			cell := upd[r][c]

			if cell != Empty && cell != PlayerX && cell != PlayerO {
				return fmt.Errorf("Validateboard: invalid cell value: %w", apperrors.ErrInvalidArgument)
			}

			if cur[r][c] != Empty {
				if upd[r][c] != cur[r][c] {
					return fmt.Errorf("Validateboard: board was altered: %w", apperrors.ErrValidation)
				}
			} else if upd[r][c] != Empty {
				newMoves++
				if upd[r][c] != symbol {
					return fmt.Errorf("Validateboard: unexpected symbol: %w", apperrors.ErrValidation)
				}
			}
		}
	}

	if newMoves != 1 {
		return fmt.Errorf("Validateboard: expected exactly one new move: %w", apperrors.ErrValidation)
	}

	return nil
}

func (s *GameService) isGameOver(game Game) bool {
	board := game.Board.Cells

	if hasWinner(board) {
		return true
	}

	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			if board[r][c] == Empty {
				return false
			}
		}
	}
	return true
}

func (s *GameService) applyState(game *Game) {
	switch winner(game.Board.Cells) {
	case PlayerX:
		game.Status = Win
		game.WinnerID = game.UserID
		game.TurnUserID = uuid.Nil
		return
	case PlayerO:
		game.Status = Win
		game.TurnUserID = uuid.Nil
		if game.Opponent == Computer {
			game.WinnerID = uuid.Nil
			return
		}
		game.WinnerID = game.SecondPlayerID
		return
	}

	if s.isGameOver(*game) {
		game.Status = Draw
		game.WinnerID = uuid.Nil
		game.TurnUserID = uuid.Nil
		return
	}

	playedBy := game.TurnUserID
	game.Status = Turn
	game.WinnerID = uuid.Nil
	if game.Opponent == Computer {
		game.TurnUserID = game.UserID
		return
	}
	if playedBy == game.UserID {
		game.TurnUserID = game.SecondPlayerID
		return
	}
	game.TurnUserID = game.UserID
}

func (s *GameService) resultFromState(game Game) string {
	switch game.Status {
	case Draw:
		return Draw
	case Win:
		if game.WinnerID == uuid.Nil {
			return Computer
		}
		return Player
	default:
		return InProgress
	}
}
