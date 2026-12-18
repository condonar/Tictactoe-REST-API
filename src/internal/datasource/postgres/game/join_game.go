package game

import (
	"context"
	"errors"
	"fmt"

	"tictactoe/internal/domain/service/game"
	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *GameRepository) GetGameByID(ctx context.Context, id uuid.UUID) (game.Game, error) {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	query := `
	SELECT id, cells, opponent, status, user_id, second_player_id, turn_user_id, winner_id 
	FROM games WHERE id = $1;
	`

	rows, err := r.pool.Query(ctx, query, id)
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

func (r *GameRepository) JoinGame(ctx context.Context, current game.Game) error {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	query := `
	UPDATE games 
	SET second_player_id = $2, status = $3, turn_user_id = $6 
	WHERE id = $1 AND user_id <> $2 AND opponent = $4 AND status = $5 AND second_player_id IS NULL;
	`

	tag, err := r.pool.Exec(
		ctx,
		query,
		current.ID,
		current.SecondPlayerID,
		current.Status,
		game.Player,
		game.Waiting,
		current.TurnUserID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("join game %s: user not found: %w: %w", current.ID, apperrors.ErrNotFound, err)
		}
		return fmt.Errorf("join game %s: %w: %w", current.ID, apperrors.ErrInternal, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("join game %s: %w", current.ID, apperrors.ErrConflict)
	}

	return nil
}
