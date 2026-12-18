package user

import (
	"context"
	"log/slog"
	"net/http"
	userservice "tictactoe/internal/domain/service/user"

	"github.com/google/uuid"
)

type UserHTTPHandler struct {
	authService   UserService
	authenticator *UserAuthenticator
	log           *slog.Logger
}

type UserService interface {
	Register(ctx context.Context, user userservice.User) error
	Authorize(login string, password string) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (userservice.User, error)
}

func NewUserHTTPHandler(authService UserService, authenticator *UserAuthenticator, log *slog.Logger) *UserHTTPHandler {
	return &UserHTTPHandler{
		authService:   authService,
		authenticator: authenticator,
		log:           log,
	}
}

func (h *UserHTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /users", h.CreateUser)
	mux.HandleFunc("POST /login", h.Authorize)
	mux.Handle("GET /users/{id}", h.authenticator.BasicAuth()(http.HandlerFunc(h.GetUser)))
}
