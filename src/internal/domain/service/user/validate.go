package user

import (
	"fmt"
	apperrors "tictactoe/internal/errors"
)

func Validate(user User) error {
	loginLen := len(user.Login)
	if loginLen < 3 || loginLen > 50 {
		return fmt.Errorf(
			"invalid login len: %d: %w",
			loginLen,
			apperrors.ErrInvalidArgument,
		)
	}

	passwordLen := len(user.Password)
	if passwordLen < 8 || passwordLen > 60 {
		return fmt.Errorf(
			"invalid password len: %d: %w",
			passwordLen,
			apperrors.ErrInvalidArgument,
		)
	}

	return nil
}
