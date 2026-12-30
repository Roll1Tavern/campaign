package api_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Roll1Tavern/campaign/internal/api"
	"github.com/Roll1Tavern/campaign/internal/repositories"
	"github.com/Roll1Tavern/campaign/internal/services"
)

func databaseFailure() error {
	return repositories.NewDatabaseError(errors.New("connection refused"))
}

func respond(t *testing.T, err error) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	api.WriteServiceError(c, err)

	var body map[string]any
	if decodeErr := json.Unmarshal(rec.Body.Bytes(), &body); decodeErr != nil {
		t.Fatalf("failed to decode JSON body: %v", decodeErr)
	}

	return rec.Code, body
}

func findInRepository(fail bool) error {
	if fail {
		return repositories.ErrNotFound
	}
	return nil
}

func serviceWrappingRepositoryError() error {
	if err := findInRepository(true); err != nil {
		return services.WrapRepositoryError(err)
	}
	return nil
}

func TestRepositoryErrorsConvertIntoServiceErrors(t *testing.T) {
	err := serviceWrappingRepositoryError()
	if !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("expected error wrapping repositories.ErrNotFound, got %v", err)
	}
}

func TestServiceErrorKeepsTheOriginalDatabaseCause(t *testing.T) {
	err := services.WrapRepositoryError(databaseFailure())

	repoErr := errors.Unwrap(err)
	if repoErr == nil {
		t.Fatal("service error should wrap a repository error")
	}
	dbErr := errors.Unwrap(repoErr)
	if dbErr == nil {
		t.Fatal("repository error should wrap the database cause")
	}
	if dbErr.Error() != "connection refused" {
		t.Errorf("expected 'connection refused', got %q", dbErr.Error())
	}
}

func TestServiceNotFoundMapsTo404(t *testing.T) {
	status, body := respond(t, &services.NotFoundError{Resource: "spell 'fire-bolt'"})

	if status != http.StatusNotFound {
		t.Errorf("expected 404, got %d", status)
	}
	if body["detail"] != "spell 'fire-bolt' not found" {
		t.Errorf("unexpected detail: %v", body["detail"])
	}
}

func TestServiceValidationMapsTo400(t *testing.T) {
	status, body := respond(t, &services.ValidationError{Message: "level must be between 0 and 9"})

	if status != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", status)
	}
	if body["detail"] != "level must be between 0 and 9" {
		t.Errorf("unexpected detail: %v", body["detail"])
	}
}

func TestRepositoryNotFoundMapsTo404(t *testing.T) {
	status, _ := respond(t, services.WrapRepositoryError(repositories.ErrNotFound))

	if status != http.StatusNotFound {
		t.Errorf("expected 404, got %d", status)
	}
}

func TestDatabaseFailureMapsTo500WithoutLeakingTheCause(t *testing.T) {
	status, body := respond(t, services.WrapRepositoryError(databaseFailure()))

	if status != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", status)
	}
	if body["detail"] != "An unexpected error occurred" {
		t.Errorf("expected safe detail, got %v", body["detail"])
	}
}
