package game

import (
	"context"
	"fmt"
	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
)

func (s *GameService) CreateGame(ctx context.Context, userID uuid.UUID, opponent string) (Game, error) {
	if opponent != Computer && opponent != Player {
		return Game{}, fmt.Errorf("invalid opponent: %w", apperrors.ErrValidation)
	}

	idGame := uuid.New()
	newGame := NewEmptyGame(idGame)
	newGame.UserID = userID
	newGame.Opponent = opponent

	if opponent == Computer {
		newGame.Status = Turn
		newGame.TurnUserID = userID
	} else {
		newGame.Status = Waiting
	}

	if err := s.gameRepository.CreateGame(ctx, newGame, userID); err != nil {
		return Game{}, fmt.Errorf("create game: %w", err)
	}

	newGame.Result = s.resultFromState(newGame)
	return newGame, nil
}
