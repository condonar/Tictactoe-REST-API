package user

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *UserService) CreateUser(ctx context.Context, user User) (User, error) {
	idUser := uuid.New()

	user.ID = idUser

	if err := s.userRepository.CreateUser(ctx, user); err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
