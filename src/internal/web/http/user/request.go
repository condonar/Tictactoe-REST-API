package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	apperrors "tictactoe/internal/errors"

	"github.com/go-playground/validator/v10"
)

var requestValidator = validator.New()

func DecodeAndValidateRequest(r *http.Request, dest any) error {
	if err := json.NewDecoder(r.Body).Decode(&dest); err != nil {
		return fmt.Errorf("failed to decode json: %w: %w", apperrors.ErrInvalidArgument, err)
	}

	if err := requestValidator.Struct(dest); err != nil {
		return fmt.Errorf("request validation: %w: %w", apperrors.ErrValidation, err)
	}

	return nil
}
