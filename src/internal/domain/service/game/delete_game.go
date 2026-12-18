package game

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *GameService) DeleteGame(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	if err := s.gameRepository.DeleteGame(ctx, id, userID); err != nil {
		return fmt.Errorf("delete game: %w", err)
	}

	return nil
}
