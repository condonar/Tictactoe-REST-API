package game

import (
	"fmt"
	"net/http"
	apperrors "tictactoe/internal/errors"
	"tictactoe/internal/web/http/response"
	"tictactoe/internal/web/http/user"

	"github.com/google/uuid"
)

func (h *GameHTTPHandler) DeleteGame(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := user.UserIDFromContext(ctx)
	if userID == uuid.Nil {
		response.WriteErrorResponse(w, apperrors.ErrUnauthorized, h.log)
		return
	}

	gameID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		response.WriteErrorResponse(
			w,
			fmt.Errorf("failed to parse id: %w: %w", apperrors.ErrBadRequest, err),
			h.log,
		)
		return
	}

	if err := h.service.DeleteGame(ctx, gameID, userID); err != nil {
		response.WriteErrorResponse(w, err, h.log)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
