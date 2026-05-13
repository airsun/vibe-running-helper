package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAllowDestructiveRequiresToken(t *testing.T) {
	s := &server{token: "tok", origin: "http://127.0.0.1:41987"}
	req := httptest.NewRequest(http.MethodPost, "/api/stop/plan", nil)
	rec := httptest.NewRecorder()
	if s.allowDestructive(rec, req) {
		t.Fatal("request without token was allowed")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAllowDestructiveRejectsBadOrigin(t *testing.T) {
	s := &server{token: "tok", origin: "http://127.0.0.1:41987"}
	req := httptest.NewRequest(http.MethodPost, "/api/stop/plan", nil)
	req.Header.Set("X-VRH-Token", "tok")
	req.Header.Set("Origin", "https://example.com")
	rec := httptest.NewRecorder()
	if s.allowDestructive(rec, req) {
		t.Fatal("bad origin was allowed")
	}
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestAllowDestructiveAcceptsTokenAndOrigin(t *testing.T) {
	s := &server{token: "tok", origin: "http://127.0.0.1:41987"}
	req := httptest.NewRequest(http.MethodPost, "/api/stop/plan", nil)
	req.Header.Set("X-VRH-Token", "tok")
	req.Header.Set("Origin", "http://127.0.0.1:41987")
	rec := httptest.NewRecorder()
	if !s.allowDestructive(rec, req) {
		t.Fatal("valid token and origin were rejected")
	}
}
