package user

import (
	"context"

	"github.com/google/uuid"
)

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (User, error) {
	return s.userRepository.GetByID(ctx, id)
}

func (s *AuthService) GetByID(ctx context.Context, id uuid.UUID) (User, error) {
	return s.userService.GetByID(ctx, id)
}
