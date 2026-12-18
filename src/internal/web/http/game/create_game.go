package game

import (
	"encoding/json"
	"fmt"
	"net/http"
	apperrors "tictactoe/internal/errors"
	"tictactoe/internal/web/http/response"
	"tictactoe/internal/web/http/user"

	"github.com/google/uuid"
)

func (h *GameHTTPHandler) CreateGame(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := user.UserIDFromContext(ctx)
	if userID == uuid.Nil {
		response.WriteErrorResponse(w, apperrors.ErrUnauthorized, h.log)
		return
	}

	var request CreateGameRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		response.WriteErrorResponse(
			w,
			fmt.Errorf("failed to decode JSON: %w: %w", apperrors.ErrBadRequest, err),
			h.log,
		)
		return
	}

	opponent := request.Opponent

	h.log.Info("create game request received", "method", r.Method, "path", r.URL.Path)

	domainGame, err := h.service.CreateGame(ctx, userID, opponent)
	if err != nil {
		response.WriteErrorResponse(w, err, h.log)
		return
	}

	resp := ToWebFromDomain(domainGame)

	response.JSONResponse(w, http.StatusCreated, resp)
}
