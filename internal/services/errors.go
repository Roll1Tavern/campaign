// Package services holds business logic and service-level errors.
package services

import (
	"errors"
	"fmt"

	"github.com/Roll1Tavern/campaign/internal/repositories"
)

// NotFoundError reports that a domain resource does not exist.
type NotFoundError struct {
	Resource string
	Err      error
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found", e.Resource)
}

func (e *NotFoundError) Unwrap() error {
	return e.Err
}

// ValidationError reports invalid input or a broken business rule.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// RepositoryError wraps an error returned by the repository layer while keeping its cause.
type RepositoryError struct {
	Err error
}

func (e *RepositoryError) Error() string {
	return "repository error"
}

func (e *RepositoryError) Unwrap() error {
	return e.Err
}

// WrapRepositoryError converts a repository error into a service-layer error:
// repositories.ErrNotFound becomes a NotFoundError, anything else a RepositoryError.
// The original error stays in the chain. If err is nil, it returns nil.
func WrapRepositoryError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, repositories.ErrNotFound) {
		return &NotFoundError{Resource: "resource", Err: err}
	}
	return &RepositoryError{Err: err}
}
