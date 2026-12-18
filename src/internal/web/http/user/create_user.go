package user

import (
	"fmt"
	"net/http"
	"tictactoe/internal/web/http/response"
)

func (h *UserHTTPHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	h.log.Info("create user request received", "method", r.Method, "path", r.URL.Path)

	var request SignUpRequest
	if err := DecodeAndValidateRequest(r, &request); err != nil {
		response.WriteErrorResponse(
			w,
			fmt.Errorf("failed to decode and validate HTTP request: %w", err),
			h.log,
		)
		return
	}

	user := FromWebToDomain(request)
	if err := h.authService.Register(ctx, user); err != nil {
		response.WriteErrorResponse(
			w,
			err,
			h.log,
		)
		return
	}

	resp := ToWebFromDomain(user)

	response.JSONResponse(w, http.StatusCreated, resp)
}
