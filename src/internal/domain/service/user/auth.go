package user

import (
	"context"
	"errors"
	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userService UserService
}

func NewAuthService(userService UserService) *AuthService {
	return &AuthService{
		userService: userService,
	}
}

func (s *AuthService) Authorize(login string, password string) (uuid.UUID, error) {
	user, err := s.userService.GetByLogin(context.Background(), login)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return uuid.Nil, apperrors.ErrInvalidLoginOrPassword
		}
		return uuid.Nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return uuid.Nil, apperrors.ErrInvalidLoginOrPassword
	}

	return user.ID, nil
}
