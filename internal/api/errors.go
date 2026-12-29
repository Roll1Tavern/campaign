// Package api renders HTTP errors as RFC 9457 Problem Details.
//
// Each layer has its own error and converts into the one above:
// repository error -> service error -> APIError. Internal causes are logged, never sent to the client.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Roll1Tavern/campaign/internal/repositories"
	"github.com/Roll1Tavern/campaign/internal/services"
)

// APIError is an error mapped to an HTTP status code and Problem Details body.
type APIError struct {
	Status int
	Detail string
}

func (e APIError) Error() string {
	return e.Detail
}

// BadRequest creates a 400 APIError.
func BadRequest(detail string) APIError {
	return APIError{Status: http.StatusBadRequest, Detail: detail}
}

// NotFound creates a 404 APIError.
func NotFound(detail string) APIError {
	return APIError{Status: http.StatusNotFound, Detail: detail}
}

// Internal creates a 500 APIError. Its detail is logged internally and never sent to the client.
func Internal(detail string) APIError {
	return APIError{Status: http.StatusInternalServerError, Detail: detail}
}

type problemDetails struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

// WriteError writes an APIError as application/problem+json.
func WriteError(w http.ResponseWriter, apiErr APIError) {
	detail := apiErr.Detail
	if apiErr.Status == http.StatusInternalServerError {
		detail = "An unexpected error occurred"
	}

	title := http.StatusText(apiErr.Status)
	if title == "" {
		title = "Unknown Error"
	}

	problem := problemDetails{
		Type:   "about:blank",
		Title:  title,
		Status: apiErr.Status,
		Detail: detail,
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(apiErr.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

// FromServiceError converts a service-layer error into an APIError.
func FromServiceError(err error) APIError {
	var notFoundErr *services.NotFoundError
	if errors.As(err, &notFoundErr) {
		return NotFound(notFoundErr.Error())
	}

	var validationErr *services.ValidationError
	if errors.As(err, &validationErr) {
		return BadRequest(validationErr.Error())
	}

	if errors.Is(err, repositories.ErrNotFound) {
		return NotFound("resource not found")
	}

	slog.Error("internal error", "error", errorChain(err))
	return Internal(err.Error())
}

// WriteServiceError translates a service error and writes the HTTP response.
func WriteServiceError(w http.ResponseWriter, err error) {
	WriteError(w, FromServiceError(err))
}

func errorChain(err error) string {
	var parts []string
	for current := err; current != nil; current = errors.Unwrap(current) {
		parts = append(parts, current.Error())
	}
	return strings.Join(parts, ": ")
}
