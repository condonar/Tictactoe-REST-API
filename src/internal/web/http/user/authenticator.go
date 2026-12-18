package user

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	apperrors "tictactoe/internal/errors"
	"tictactoe/internal/web/http/response"

	"github.com/google/uuid"
)

type Middleware func(http.Handler) http.Handler

type userIDKey struct{}

type UserAuthenticator struct {
	userService UserService
	log         *slog.Logger
}

func NewUserAuthenticator(userService UserService, log *slog.Logger) *UserAuthenticator {
	return &UserAuthenticator{
		userService: userService,
		log:         log,
	}
}

func (a *UserAuthenticator) BasicAuth() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			header := r.Header.Get("Authorization")
			login, password, err := basicCredentials(header)
			if err != nil {
				a.log.Error("invalid authorization header", "error", err)
				response.WriteErrorResponse(w, apperrors.ErrUnauthorized, a.log)
				return
			}

			id, err := a.userService.Authorize(login, password)
			if err != nil {
				a.log.Error("authorize failed", "error", err)
				if errors.Is(err, apperrors.ErrInvalidLoginOrPassword) {
					err = apperrors.ErrUnauthorized
				}
				response.WriteErrorResponse(w, err, a.log)
				return
			}
			ctx = context.WithValue(ctx, userIDKey{}, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) uuid.UUID {
	v := ctx.Value(userIDKey{})
	id, ok := v.(uuid.UUID)
	if !ok {
		return uuid.Nil
	}

	return id
}

func basicCredentials(header string) (string, string, error) {
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Basic") {
		return "", "", apperrors.ErrUnauthorized
	}

	raw, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return "", "", apperrors.ErrUnauthorized
	}

	parts := strings.SplitN(string(raw), ":", 2)
	if len(parts) != 2 {
		return "", "", apperrors.ErrUnauthorized
	}

	return parts[0], parts[1], nil
}
