package user

import (
	"context"
	"errors"
	"fmt"
	apperrors "tictactoe/internal/errors"

	"golang.org/x/crypto/bcrypt"
)

func (s *AuthService) Register(ctx context.Context, user User) error {
	if err := Validate(user); err != nil {
		return err
	}

	_, err := s.userService.GetByLogin(ctx, user.Login)
	if err == nil {
		return fmt.Errorf("login already taken: %w", apperrors.ErrConflict)
	}
	if !errors.Is(err, apperrors.ErrNotFound) {
		return fmt.Errorf("register: get user by login: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hash)

	if _, err := s.userService.CreateUser(ctx, user); err != nil {
		return err
	}

	return nil
}
