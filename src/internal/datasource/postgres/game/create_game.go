package game

import (
	"context"
	"errors"
	"fmt"

	"tictactoe/internal/domain/service/game"
	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *GameRepository) CreateGame(ctx context.Context, game game.Game, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	gameModel := ToDatasourceFromDomain(game)

	query := `
	INSERT INTO games (id, cells, user_id, opponent, status, turn_user_id, winner_id)
	VALUES ($1, $2, $3, $4, $5, $6, $7);
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		gameModel.ID,
		gameModel.Cells,
		userID,
		gameModel.Opponent,
		gameModel.Status,
		gameModel.TurnUserID,
		gameModel.WinnerID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("save game %s: %w: %w", game.ID, apperrors.ErrConflict, err)
		}
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("save game %s: user not found: %w: %w", game.ID, apperrors.ErrNotFound, err)
		}
		return fmt.Errorf("save game %s: %w: %w", game.ID, apperrors.ErrInternal, err)
	}

	return nil
}
