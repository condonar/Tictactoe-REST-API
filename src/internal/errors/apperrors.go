package apperrors

import "errors"

var (
	ErrNotFound               = errors.New("not found")
	ErrInvalidArgument        = errors.New("invalid argument")
	ErrConflict               = errors.New("conflict")
	ErrValidation             = errors.New("validation")
	ErrBadRequest             = errors.New("bad request")
	ErrUnauthorized           = errors.New("unauthorized")
	ErrInvalidLoginOrPassword = errors.New("invalid login or password")
	ErrInternal               = errors.New("internal")
)
