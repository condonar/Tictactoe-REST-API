package user

import "github.com/google/uuid"

type SignUpRequest struct {
	Login    string `json:"login"    validate:"required,min=3,max=50"`
	Password string `json:"password" validate:"required,min=8,max=60"`
}

type SignUpResponse struct {
	Login string `json:"login"`
}

type AuthResponse struct {
	ID string `json:"id"`
}

type UserResponse struct {
	ID    string `json:"id"`
	Login string `json:"login"`
}

func NewAuthResponse(id uuid.UUID) AuthResponse {
	return AuthResponse{ID: id.String()}
}
