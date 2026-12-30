package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Roll1Tavern/campaign/internal/api"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func renderError(t *testing.T, apiErr api.APIError) (int, string, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	api.WriteError(c, apiErr)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode JSON body: %v", err)
	}

	return rec.Code, rec.Header().Get("Content-Type"), body
}

func TestNotFoundIsAProblemDetailsResponse(t *testing.T) {
	status, contentType, body := renderError(t, api.APIError{Status: http.StatusNotFound, Detail: "spell 'fire-bolt' not found"})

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
	status, _, body := renderError(t, api.APIError{Status: http.StatusBadRequest, Detail: "invalid level"})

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
	status, _, body := renderError(t, api.APIError{Status: http.StatusInternalServerError, Detail: "db password leaked"})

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

func TestPanicIsRecoveredAsProblemDetails(t *testing.T) {
	engine := gin.New()
	engine.Use(api.Recovery())
	engine.GET("/boom", func(*gin.Context) { panic("db password leaked") })

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/boom", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("expected application/problem+json, got %q", ct)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode JSON body: %v", err)
	}
	if body["detail"] != "An unexpected error occurred" {
		t.Errorf("expected safe detail, got %v", body["detail"])
	}
}
