package game

import (
	"context"
	"errors"
	"fmt"

	"tictactoe/internal/domain/service/game"
	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *GameRepository) GetGame(ctx context.Context, id uuid.UUID, userID uuid.UUID) (game.Game, error) {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	query := `
	SELECT id, cells, opponent, status, user_id, second_player_id, turn_user_id, winner_id
	FROM games
	WHERE id = $1 AND (user_id = $2 OR second_player_id = $2);
	`

	rows, err := r.pool.Query(ctx, query, id, userID)
	if err != nil {
		return game.Game{}, fmt.Errorf("query game %s: %w: %w", id, apperrors.ErrInternal, err)
	}

	gameModel, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[GameModel])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return game.Game{}, fmt.Errorf("game not found: %s: %w: %w", id, apperrors.ErrNotFound, err)
		}
		return game.Game{}, fmt.Errorf("query game %s: %w: %w", id, apperrors.ErrInternal, err)
	}

	return FromDatasourceToDomain(gameModel), nil
}
