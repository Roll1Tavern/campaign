// Package services holds business logic and service-level errors.
package services

import (
	"errors"
	"fmt"
)

// Sentinel errors raised by the business logic layer.
var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation error")
)

// NotFoundError reports that a domain resource does not exist.
type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found", e.Resource)
}

func (e *NotFoundError) Is(target error) bool {
	return target == ErrNotFound
}

// ValidationError reports invalid input or a broken business rule.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrValidation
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

// WrapRepositoryError converts a repository error into a service-layer RepositoryError.
// If err is nil, it returns nil.
func WrapRepositoryError(err error) error {
	if err == nil {
		return nil
	}
	return &RepositoryError{Err: err}
}
