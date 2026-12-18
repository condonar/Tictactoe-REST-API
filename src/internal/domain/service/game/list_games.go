package game

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *GameService) ListGame(ctx context.Context, userID uuid.UUID) ([]Game, error) {
	games, err := s.gameRepository.ListGame(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}

	for i := range games {
		games[i].Result = s.resultFromState(games[i])
	}

	return games, nil
}
