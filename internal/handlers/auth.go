package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	"cap-auto/internal/cliapiproxy"
	"cap-auto/internal/session"
)

const sessionCookieName = "cap_auto_session"

type AuthHandler struct {
	clientBaseURL string
	store         *session.Store
	loginTmpl     *template.Template
}

func NewAuthHandler(clientBaseURL string) *AuthHandler {
	store := session.NewStore()
	DefaultSessionStore = store

	return &AuthHandler{
		clientBaseURL: clientBaseURL,
		store:         store,
		loginTmpl: template.Must(template.New("login").Parse(`<!doctype html><html><body><form method="post" action="/login"><input type="password" name="management_key" /><button type="submit">Login</button></form></body></html>`)),
	}
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = h.loginTmpl.Execute(w, nil)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	managementKey := r.FormValue("management_key")
	if managementKey == "" {
		h.writeAuthError(w, http.StatusBadRequest, "management key is required")
		return
	}

	client := cliapiproxy.NewClient(h.clientBaseURL, cliapiproxy.WithManagementKey(managementKey))
	if _, err := client.GetConfig(context.Background()); err != nil {
		h.writeAuthError(w, http.StatusUnauthorized, "invalid management key")
		return
	}

	token, err := h.store.Create(managementKey)
	if err != nil {
		h.writeAuthError(w, http.StatusInternalServerError, fmt.Sprintf("failed to create session: %v", err))
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *AuthHandler) writeAuthError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (h *AuthHandler) IsAuthenticated(r *http.Request) bool {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return false
	}
	return h.store.Has(cookie.Value)
}
