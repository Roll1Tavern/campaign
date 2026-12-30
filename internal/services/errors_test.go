package services_test

import (
	"errors"
	"testing"

	"github.com/Roll1Tavern/campaign/internal/repositories"
	"github.com/Roll1Tavern/campaign/internal/services"
)

func TestRepositoryNotFoundBecomesServiceNotFound(t *testing.T) {
	err := services.WrapRepositoryError(repositories.ErrNotFound)

	var notFound *services.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("expected *services.NotFoundError, got %T", err)
	}
	if notFound.Error() != "resource not found" {
		t.Errorf("expected 'resource not found', got %q", notFound.Error())
	}
	if !errors.Is(err, repositories.ErrNotFound) {
		t.Error("expected the repository cause to stay in the chain")
	}
}

func TestOtherRepositoryErrorsStayRepositoryErrors(t *testing.T) {
	err := services.WrapRepositoryError(repositories.NewDatabaseError(errors.New("connection refused")))

	var repoErr *services.RepositoryError
	if !errors.As(err, &repoErr) {
		t.Fatalf("expected *services.RepositoryError, got %T", err)
	}
}

func TestWrapRepositoryErrorKeepsNil(t *testing.T) {
	if err := services.WrapRepositoryError(nil); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}
