package user

import (
	"errors"
	"net/http"
	apperrors "tictactoe/internal/errors"
	"tictactoe/internal/web/http/response"
)

func (h *UserHTTPHandler) Authorize(w http.ResponseWriter, r *http.Request) {
	h.log.Info("authorize request received", "method", r.Method, "path", r.URL.Path)

	login, password, err := basicCredentials(r.Header.Get("Authorization"))
	if err != nil {
		response.WriteErrorResponse(w, err, h.log)
		return
	}

	id, err := h.authService.Authorize(login, password)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidLoginOrPassword) {
			err = apperrors.ErrUnauthorized
		}
		response.WriteErrorResponse(w, err, h.log)
		return
	}

	resp := NewAuthResponse(id)
	response.JSONResponse(w, http.StatusOK, resp)
}
