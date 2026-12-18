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

func (r *GameRepository) PatchGame(ctx context.Context, game game.Game, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	gameModel := ToDatasourceFromDomain(game)

	query := `
	UPDATE games 
	SET cells = $2, status = $3, turn_user_id = $4, winner_id = $5 
	WHERE id = $1 AND (user_id = $6 OR second_player_id = $6);
	`

	tag, err := r.pool.Exec(
		ctx,
		query,
		gameModel.ID,
		gameModel.Cells,
		gameModel.Status,
		gameModel.TurnUserID,
		gameModel.WinnerID,
		userID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("update game: %s: %w: %w", game.ID, apperrors.ErrConflict, err)
		}
		return fmt.Errorf("update game: %s: %w: %w", game.ID, apperrors.ErrInternal, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update game: %s: %w", game.ID, apperrors.ErrNotFound)
	}

	return nil
}
