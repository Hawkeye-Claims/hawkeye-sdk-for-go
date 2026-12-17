package hawkeye

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrInvalidInput      = errors.New("hawkeye: invalid input")
	ErrUnauthorized      = errors.New("hawkeye: unauthorized")
	ErrForbidden         = errors.New("hawkeye: forbidden")
	ErrNotFound          = errors.New("hawkeye: not found or inaccessible")
	ErrAPI               = errors.New("hawkeye: API failure")
	ErrInvalidArithmetic = errors.New("hawkeye: invalid arithmetic")
	ErrOverflow          = errors.New("hawkeye: money overflow")
	ErrDivisionByZero    = errors.New("hawkeye: division by zero")
)

type Suggestion struct {
	ID    InsuranceCompanyID `json:"id"`
	Name  string             `json:"name"`
	Match string             `json:"match"`
}

// APIError preserves server diagnostics, including non-JSON HTTP failures.
type APIError struct {
	StatusCode  int          `json:"-"`
	Code        int          `json:"error"`
	Message     string       `json:"message"`
	Hint        string       `json:"hint"`
	Suggestions []Suggestion `json:"suggestions"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("hawkeye: HTTP %d: %s", e.StatusCode, e.Message)
}

func (e *APIError) Is(target error) bool {
	if target == ErrAPI {
		return true
	}
	switch e.StatusCode {
	case http.StatusUnauthorized:
		return target == ErrUnauthorized
	case http.StatusForbidden:
		return target == ErrForbidden
	case http.StatusNotFound:
		return target == ErrNotFound
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return target == ErrInvalidInput
	}
	return false
}
