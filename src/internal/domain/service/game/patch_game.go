package game

import (
	"context"
	"fmt"

	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
)

func (s *GameService) PatchGame(ctx context.Context, game Game, userID uuid.UUID) (Game, error) {
	current, err := s.gameRepository.GetGame(ctx, game.ID, userID)
	if err != nil {
		return Game{}, fmt.Errorf("get game: %s: %w", game.ID, err)
	}

	if current.Status == Draw || current.Status == Win {
		return Game{}, fmt.Errorf("game already over: %w", apperrors.ErrValidation)
	}
	if current.Status != Turn {
		return Game{}, fmt.Errorf("game is not in progress: %w", apperrors.ErrValidation)
	}
	if current.TurnUserID != userID {
		return Game{}, fmt.Errorf("not your turn: %w", apperrors.ErrValidation)
	}

	symbol := PlayerO
	if userID == current.UserID {
		symbol = PlayerX
	}
	if err := s.validateBoard(current, game, symbol); err != nil {
		return Game{}, fmt.Errorf("validate board: %w", err)
	}

	current.Board = game.Board
	if current.Opponent == Computer && !s.isGameOver(current) {
		moved, err := s.nextMove(current)
		if err != nil {
			return Game{}, fmt.Errorf("nex move: %w", err)
		}
		current.Board = moved.Board
	}

	s.applyState(&current)

	if err := s.gameRepository.PatchGame(ctx, current, userID); err != nil {
		return Game{}, fmt.Errorf("save game: %w", err)
	}

	current.Result = s.resultFromState(current)
	return current, nil
}
