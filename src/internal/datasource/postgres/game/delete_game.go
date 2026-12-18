package game

import (
	"context"
	"fmt"

	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
)

func (r *GameRepository) DeleteGame(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	query := "DELETE FROM games WHERE id = $1 AND user_id = $2;"

	tag, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("delete game %s: %w: %w", id, apperrors.ErrInternal, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("delete game %s: %w", id, apperrors.ErrNotFound)
	}

	return nil
}
