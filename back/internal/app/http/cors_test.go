package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSPreflight(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:5174, https://app.example.com")
	router := NewRouter()

	for _, origin := range []string{"http://localhost:5174", "https://app.example.com"} {
		request := httptest.NewRequest(http.MethodOptions, "/api/v1/users", nil)
		request.Header.Set("Origin", origin)
		request.Header.Set("Access-Control-Request-Method", http.MethodPost)
		request.Header.Set("Access-Control-Request-Headers", "content-type")
		response := httptest.NewRecorder()

		router.ServeHTTP(response, request)

		if response.Code != http.StatusNoContent || response.Body.Len() != 0 {
			t.Fatalf("expected empty 204, got %d: %s", response.Code, response.Body.String())
		}
		if response.Header().Get("Access-Control-Allow-Origin") != origin || response.Header().Get("Access-Control-Allow-Credentials") != "true" {
			t.Fatal("expected credentialed CORS for configured origin")
		}
		if response.Header().Get("Access-Control-Allow-Headers") != "Content-Type" {
			t.Fatal("expected JSON content type to be allowed")
		}
	}
}

func TestCORSOriginsAndErrorResponses(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:5174")
	router := NewRouter()

	for _, origin := range []string{"http://localhost:5174", "https://untrusted.example", ""} {
		request := httptest.NewRequest(http.MethodGet, "/missing", nil)
		request.Header.Set("Origin", origin)
		response := httptest.NewRecorder()

		router.ServeHTTP(response, request)

		if response.Code != http.StatusNotFound {
			t.Fatalf("expected preserved error status, got %d", response.Code)
		}
		wantOrigin := ""
		if origin == "http://localhost:5174" {
			wantOrigin = origin
		}
		if response.Header().Get("Access-Control-Allow-Origin") != wantOrigin {
			t.Fatalf("unexpected CORS permission for %q", origin)
		}
	}
}
