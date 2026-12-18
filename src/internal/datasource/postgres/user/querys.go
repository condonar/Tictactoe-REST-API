package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	userservice "tictactoe/internal/domain/service/user"
	apperrors "tictactoe/internal/errors"
)

func (r *UserRepository) CreateUser(ctx context.Context, user userservice.User) error {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	userModel := ToDatasourceFromDomain(user)

	query := "INSERT INTO users (id, login, password) VALUES ($1, $2, $3)"

	_, err := r.pool.Exec(ctx, query, userModel.ID, userModel.Login, userModel.Password)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "users_login_key":
				return fmt.Errorf("login already exists: %w: %w", apperrors.ErrConflict, err)
			case "users_pkey", "users_id_key":
				return fmt.Errorf("id already exists: %w: %w", apperrors.ErrConflict, err)
			default:
				return fmt.Errorf("unique constraint violation: %w: %w", apperrors.ErrConflict, err)
			}
		}
		return fmt.Errorf("save user %s: %w: %w", user.ID, apperrors.ErrInternal, err)
	}

	return nil
}

func (r *UserRepository) GetByLogin(ctx context.Context, login string) (userservice.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	query := "SELECT id, login, password FROM users WHERE login = $1;"

	rows, err := r.pool.Query(ctx, query, login)
	if err != nil {
		return userservice.User{}, fmt.Errorf("query user %s: %w: %w", login, apperrors.ErrInternal, err)
	}

	userModel, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[UserModel])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userservice.User{}, fmt.Errorf("user not found: %s: %w: %w", login, apperrors.ErrNotFound, err)
		}
		return userservice.User{}, fmt.Errorf("query user %s: %w: %w", login, apperrors.ErrInternal, err)
	}

	user := FromDatasourceToDomain(userModel)

	return user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (userservice.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	query := "SELECT id, login, password FROM users WHERE id = $1;"

	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return userservice.User{}, fmt.Errorf("query user %s: %w: %w", id, apperrors.ErrInternal, err)
	}

	userModel, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[UserModel])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userservice.User{}, fmt.Errorf("user not found: %s: %w: %w", id, apperrors.ErrNotFound, err)
		}
		return userservice.User{}, fmt.Errorf("query user %s: %w: %w", id, apperrors.ErrInternal, err)
	}

	return FromDatasourceToDomain(userModel), nil
}
