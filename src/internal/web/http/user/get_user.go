package user

import (
	"fmt"
	"net/http"
	apperrors "tictactoe/internal/errors"
	"tictactoe/internal/web/http/response"

	"github.com/google/uuid"
)

func (h *UserHTTPHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if UserIDFromContext(ctx) == uuid.Nil {
		response.WriteErrorResponse(w, apperrors.ErrUnauthorized, h.log)
		return
	}

	userID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		response.WriteErrorResponse(
			w,
			fmt.Errorf("failed to parse id: %w: %w", apperrors.ErrBadRequest, err),
			h.log,
		)
		return
	}

	domainUser, err := h.authService.GetByID(ctx, userID)
	if err != nil {
		response.WriteErrorResponse(w, err, h.log)
		return
	}

	response.JSONResponse(w, http.StatusOK, ToUserResponse(domainUser))
}
