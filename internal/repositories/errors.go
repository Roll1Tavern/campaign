// Package repositories holds data access functions and repository-level errors.
package repositories

import "errors"

// ErrNotFound is returned when the requested record does not exist.
var ErrNotFound = errors.New("record not found")

// DatabaseError wraps an underlying database failure while preserving its cause.
type DatabaseError struct {
	Err error
}

func (e *DatabaseError) Error() string {
	return "database error"
}

func (e *DatabaseError) Unwrap() error {
	return e.Err
}

// NewDatabaseError wraps a low-level database error as a DatabaseError.
func NewDatabaseError(err error) error {
	return &DatabaseError{Err: err}
}
