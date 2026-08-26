package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health code %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("health body %q", rec.Body.String())
	}
}

func TestStrengthEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"waterCementRatio":0.5,"cementGrade":"42.5","ageDays":28}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/strength", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("strength code %d body %s", rec.Code, rec.Body.String())
	}
	var resp strengthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.FcMPa <= 0 {
		t.Fatalf("fc_mpa must be positive, got %v", resp.FcMPa)
	}
	if resp.F28MPa <= 0 {
		t.Fatalf("f28_mpa must be positive, got %v", resp.F28MPa)
	}
}

func TestStrengthIllegalWaterCement(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"waterCementRatio":0,"cementGrade":"42.5","ageDays":28}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/strength", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "error") {
		t.Fatalf("body should contain error: %q", rec.Body.String())
	}
}

func TestStrengthInvalidJSON(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/strength", strings.NewReader(`{bad`))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestStrengthMethodNotAllowed(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/strength", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestDesignEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"waterCementRatio":0.5,"cementGrade":"42.5","ageDays":28,"designGradeMpa":35}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/design", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("design code %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "gap_mpa") {
		t.Fatalf("expected gap_mpa in body, got %s", rec.Body.String())
	}
}

func TestDesignUnknownGrade(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"waterCementRatio":0.5,"cementGrade":"99.9","ageDays":28}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/design", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
}
