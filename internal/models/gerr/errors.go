package gerr

import "errors"

var (
	ErrInternal          = errors.New("Internal error")
	ErrUnauthentificated = errors.New("User not authentificated")
	ErrFieldRequired     = errors.New("Required field is missing")
	ErrMissingParam      = errors.New("Missing parameter")
	ErrInvalidInput      = errors.New("Invalid input data")
	ErrUnauthenticated   = errors.New("Authentification required")
)

type ErrorResponse struct {
	Error string `json:"error"`
}
