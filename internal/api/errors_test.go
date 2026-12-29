package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Roll1Tavern/campaign/internal/api"
)

func renderError(t *testing.T, apiErr api.APIError) (int, string, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	api.WriteError(rec, apiErr)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode JSON body: %v", err)
	}

	return rec.Code, rec.Header().Get("Content-Type"), body
}

func TestNotFoundIsAProblemDetailsResponse(t *testing.T) {
	status, contentType, body := renderError(t, api.NotFound("spell 'fire-bolt' not found"))

	if status != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", status)
	}
	if contentType != "application/problem+json" {
		t.Errorf("expected content-type application/problem+json, got %q", contentType)
	}
	if body["type"] != "about:blank" || body["title"] != "Not Found" || body["status"] != float64(404) || body["detail"] != "spell 'fire-bolt' not found" {
		t.Errorf("unexpected body: %#v", body)
	}
}

func TestBadRequestMapsTo400(t *testing.T) {
	status, _, body := renderError(t, api.BadRequest("invalid level"))

	if status != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", status)
	}
	if body["title"] != "Bad Request" {
		t.Errorf("expected title 'Bad Request', got %v", body["title"])
	}
	if body["detail"] != "invalid level" {
		t.Errorf("expected detail 'invalid level', got %v", body["detail"])
	}
}

func TestInternalErrorHidesTheCause(t *testing.T) {
	status, _, body := renderError(t, api.Internal("db password leaked"))

	if status != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", status)
	}
	if body["title"] != "Internal Server Error" {
		t.Errorf("expected title 'Internal Server Error', got %v", body["title"])
	}
	if body["detail"] != "An unexpected error occurred" {
		t.Errorf("expected safe detail, got %v", body["detail"])
	}
}
