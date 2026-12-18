package game

import (
	"fmt"
	"net/http"
	apperrors "tictactoe/internal/errors"
	"tictactoe/internal/web/http/response"
	"tictactoe/internal/web/http/user"

	"github.com/google/uuid"
)

func (h *GameHTTPHandler) JoinGame(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := user.UserIDFromContext(ctx)
	if userID == uuid.Nil {
		response.WriteErrorResponse(w, apperrors.ErrUnauthorized, h.log)
		return
	}

	gameID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		response.WriteErrorResponse(w, fmt.Errorf("failed to parse id: %w: %w", apperrors.ErrBadRequest, err), h.log)
		return
	}

	domainGame, err := h.service.JoinGame(ctx, gameID, userID)
	if err != nil {
		response.WriteErrorResponse(w, err, h.log)
		return
	}

	response.JSONResponse(w, http.StatusOK, ToWebFromDomain(domainGame))
}
