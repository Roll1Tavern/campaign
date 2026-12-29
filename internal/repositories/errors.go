// Package repositories holds data access functions and repository-level errors.
package repositories

import "errors"

// Sentinel errors raised by the data access layer.
var (
	ErrNotFound = errors.New("record not found")
	ErrDatabase = errors.New("database error")
)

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

func (e *DatabaseError) Is(target error) bool {
	return target == ErrDatabase
}

// NewDatabaseError wraps a low-level database error as a DatabaseError.
func NewDatabaseError(err error) error {
	return &DatabaseError{Err: err}
}
