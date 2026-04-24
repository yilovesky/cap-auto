package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireAuthRedirectsUnauthenticatedBrowserRequests(t *testing.T) {
	t.Parallel()

	h := RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	resp := httptest.NewRecorder()

	h.ServeHTTP(resp, req)

	if resp.Code != http.StatusFound {
		t.Fatalf("expected redirect status, got %d", resp.Code)
	}
	if got := resp.Header().Get("Location"); got != "/login" {
		t.Fatalf("expected redirect to /login, got %q", got)
	}
}

func TestRequireAuthDeniesUnauthenticatedAPIRequests(t *testing.T) {
	t.Parallel()

	h := RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	resp := httptest.NewRecorder()

	h.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized status, got %d", resp.Code)
	}
	if got := resp.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected json content type, got %q", got)
	}

	var payload map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if payload["error"] != "authentication required" {
		t.Fatalf("expected authentication error payload, got %#v", payload)
	}
}

func TestLoginStoresSessionAfterSuccessfulProbe(t *testing.T) {
	t.Parallel()

	var gotKey string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-Management-Key")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	}))
	defer upstream.Close()

	h := NewAuthHandler(upstream.URL)
	body := http.NoBody
	req := httptest.NewRequest(http.MethodPost, "/login?management_key=valid-key", body)
	resp := httptest.NewRecorder()

	h.Login(resp, req)

	if resp.Code != http.StatusSeeOther {
		t.Fatalf("expected successful login redirect, got %d", resp.Code)
	}
	if gotKey != "valid-key" {
		t.Fatalf("expected management key to be probed upstream, got %q", gotKey)
	}
	cookies := resp.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie to be set")
	}
	if cookies[0].Name != sessionCookieName {
		t.Fatalf("expected session cookie %q, got %q", sessionCookieName, cookies[0].Name)
	}
	if cookies[0].Value == "" {
		t.Fatal("expected non-empty session cookie value")
	}
	if got := resp.Header().Get("Location"); got != "/" {
		t.Fatalf("expected redirect to /, got %q", got)
	}
}

func TestLoginRejectsInvalidKey(t *testing.T) {
	t.Parallel()

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer upstream.Close()

	h := NewAuthHandler(upstream.URL)
	req := httptest.NewRequest(http.MethodPost, "/login?management_key=bad-key", nil)
	resp := httptest.NewRecorder()

	h.Login(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized status, got %d", resp.Code)
	}
	if len(resp.Result().Cookies()) != 0 {
		t.Fatal("expected no session cookie for invalid login")
	}
}
