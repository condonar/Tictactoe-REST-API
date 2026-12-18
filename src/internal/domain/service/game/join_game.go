package game

import (
	"context"
	"fmt"

	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
)

func (s *GameService) JoinGame(ctx context.Context, gameID, userID uuid.UUID) (Game, error) {
	current, err := s.gameRepository.GetGameByID(ctx, gameID)
	if err != nil {
		return Game{}, fmt.Errorf("join game: %w", err)
	}

	if current.UserID == userID {
		return Game{}, fmt.Errorf("join own game: %w", apperrors.ErrValidation)
	}
	if current.Opponent != Player || current.Status != Waiting {
		return Game{}, fmt.Errorf("game is not waiting: %w", apperrors.ErrValidation)
	}
	if current.SecondPlayerID != uuid.Nil {
		return Game{}, fmt.Errorf("game already has a second player: %w", apperrors.ErrConflict)
	}

	current.SecondPlayerID = userID
	current.Status = Turn
	current.TurnUserID = current.UserID

	if err := s.gameRepository.JoinGame(ctx, current); err != nil {
		return Game{}, fmt.Errorf("join game: %w", err)
	}

	current.Result = s.resultFromState(current)
	return current, nil
}
