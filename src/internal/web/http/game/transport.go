package game

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	gameservice "tictactoe/internal/domain/service/game"
	userHttp "tictactoe/internal/web/http/user"
)

type GameHTTPHandler struct {
	service       GameService
	authenticator *userHttp.UserAuthenticator
	log           *slog.Logger
}

type GameService interface {
	CreateGame(ctx context.Context, userID uuid.UUID, opponent string) (gameservice.Game, error)
	GetGame(ctx context.Context, id uuid.UUID, userID uuid.UUID) (gameservice.Game, error)
	PatchGame(ctx context.Context, game gameservice.Game, userID uuid.UUID) (gameservice.Game, error)
	DeleteGame(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	ListGame(ctx context.Context, userID uuid.UUID) ([]gameservice.Game, error)
	JoinGame(ctx context.Context, gameID uuid.UUID, userID uuid.UUID) (gameservice.Game, error)
}

func NewGameHTTPHandler(service GameService, authenticator *userHttp.UserAuthenticator, log *slog.Logger) *GameHTTPHandler {
	return &GameHTTPHandler{
		service:       service,
		authenticator: authenticator,
		log:           log,
	}
}

func (h *GameHTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("POST /games", h.authenticator.BasicAuth()(http.HandlerFunc(h.CreateGame)))
	mux.Handle("POST /games/{id}/join", h.authenticator.BasicAuth()(http.HandlerFunc(h.JoinGame)))
	mux.Handle("GET /games", h.authenticator.BasicAuth()(http.HandlerFunc(h.ListGame)))
	mux.Handle("GET /games/{id}", h.authenticator.BasicAuth()(http.HandlerFunc(h.GetGame)))
	mux.Handle("PATCH /games/{id}", h.authenticator.BasicAuth()(http.HandlerFunc(h.PatchGame)))
	mux.Handle("DELETE /games/{id}", h.authenticator.BasicAuth()(http.HandlerFunc(h.DeleteGame)))
}
