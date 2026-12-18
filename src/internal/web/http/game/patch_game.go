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

func (h *GameHTTPHandler) PatchGame(w http.ResponseWriter, r *http.Request) {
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
			fmt.Errorf("failed parse id: %w: %w", apperrors.ErrBadRequest, err),
			h.log,
		)
		return
	}

	var request GameRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		response.WriteErrorResponse(
			w,
			fmt.Errorf("failed to decode JSON: %w: %w", apperrors.ErrBadRequest, err),
			h.log,
		)
		return
	}

	domainGame := FromWebToDomain(request)
	domainGame.ID = gameID

	domainGame, err = h.service.PatchGame(ctx, domainGame, userID)
	if err != nil {
		response.WriteErrorResponse(w, err, h.log)
		return
	}

	resp := ToWebFromDomain(domainGame)

	response.JSONResponse(w, http.StatusOK, resp)
}
