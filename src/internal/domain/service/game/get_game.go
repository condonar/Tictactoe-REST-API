package game

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *GameService) GetGame(ctx context.Context, id uuid.UUID, userID uuid.UUID) (Game, error) {
	game, err := s.gameRepository.GetGame(ctx, id, userID)
	if err != nil {
		return Game{}, fmt.Errorf("get game: %w", err)
	}

	game.Result = s.resultFromState(game)
	return game, nil
}
