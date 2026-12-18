package game

import (
	"net/http"
	apperrors "tictactoe/internal/errors"
	"tictactoe/internal/web/http/response"
	"tictactoe/internal/web/http/user"

	"github.com/google/uuid"
)

func (h *GameHTTPHandler) ListGame(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := user.UserIDFromContext(ctx)
	if userID == uuid.Nil {
		response.WriteErrorResponse(w, apperrors.ErrUnauthorized, h.log)
		return
	}

	domainGames, err := h.service.ListGame(ctx, userID)
	if err != nil {
		response.WriteErrorResponse(w, err, h.log)
		return
	}

	resp := ToWebFromDomains(domainGames)

	response.JSONResponse(w, http.StatusOK, resp)
}
