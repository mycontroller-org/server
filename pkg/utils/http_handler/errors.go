package http_handler

import (
	"errors"
	"net/http"

	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
)

// StatusError attaches the http status a handler error should be reported with.
// The message is the wrapped error's, unchanged.
type StatusError struct {
	Code int
	Err  error
}

func (e *StatusError) Error() string { return e.Err.Error() }

func (e *StatusError) Unwrap() error { return e.Err }

// WithStatus wraps err so ErrorStatus reports it with code. A nil err stays nil.
func WithStatus(code int, err error) error {
	if err == nil {
		return nil
	}
	return &StatusError{Code: code, Err: err}
}

// BadRequest marks err as a client input error (400).
func BadRequest(err error) error { return WithStatus(http.StatusBadRequest, err) }

// Forbidden marks err as an authorization failure (403).
func Forbidden(err error) error { return WithStatus(http.StatusForbidden, err) }

// NotFound marks err as a missing resource (404).
func NotFound(err error) error { return WithStatus(http.StatusNotFound, err) }

// Conflict marks err as a clash with existing data (409).
func Conflict(err error) error { return WithStatus(http.StatusConflict, err) }

// ErrorStatus returns the http status for a handler error: an explicit
// StatusError wins, a missing storage document is 404, anything else is 500.
//
// Never map to 401 here: the console treats 401 as "session ended" and logs
// the user out, so it is reserved for the authentication middleware.
func ErrorStatus(err error) int {
	var statusErr *StatusError
	if errors.As(err, &statusErr) && statusErr.Code != 0 {
		return statusErr.Code
	}
	if errors.Is(err, storageTY.ErrNoDocuments) {
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

// WriteError reports err with the status from ErrorStatus.
func WriteError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), ErrorStatus(err))
}
