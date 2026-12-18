package game

import (
	"context"
	"fmt"

	"tictactoe/internal/domain/service/game"
	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *GameRepository) ListGame(ctx context.Context, userID uuid.UUID) ([]game.Game, error) {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	query := `
	SELECT id, cells, opponent, status, user_id, second_player_id, turn_user_id, winner_id 
	FROM games 
	WHERE opponent = $1 AND status = $2 AND user_id <> $3;
	`

	rows, err := r.pool.Query(ctx, query, game.Player, game.Waiting, userID)
	if err != nil {
		return nil, fmt.Errorf("list games: %w: %w", apperrors.ErrInternal, err)
	}

	gameModels, err := pgx.CollectRows(rows, pgx.RowToStructByName[GameModel])
	if err != nil {
		return nil, fmt.Errorf("list games: %w: %w", apperrors.ErrInternal, err)
	}

	return FromDatasourceToDomains(gameModels), nil
}
