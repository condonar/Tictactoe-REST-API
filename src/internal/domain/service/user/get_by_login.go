package user

import "context"

func (s *UserService) GetByLogin(ctx context.Context, login string) (User, error) {
	return s.userRepository.GetByLogin(ctx, login)
}
