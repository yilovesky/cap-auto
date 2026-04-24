package cliapiproxy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientPrefixesManagementPathAndUsesBearerAuth(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotAuth string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	}))
	defer ts.Close()

	client := NewClient(ts.URL, WithBearerToken("test-token"))

	cfg, err := client.GetConfig(context.Background())
	if err != nil {
		t.Fatalf("GetConfig returned error: %v", err)
	}

	if gotPath != "/v0/management/config" {
		t.Fatalf("expected path /v0/management/config, got %q", gotPath)
	}

	if gotAuth != "Bearer test-token" {
		t.Fatalf("expected bearer auth header, got %q", gotAuth)
	}

	if cfg.Data["ok"] != true {
		t.Fatalf("expected config payload to be preserved, got %#v", cfg.Data)
	}
}

func TestClientPrefixesManagementPathAndUsesManagementKeyAuth(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotKey string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotKey = r.Header.Get("X-Management-Key")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	}))
	defer ts.Close()

	client := NewClient(ts.URL, WithManagementKey("mgmt-key"))

	usage, err := client.GetUsage(context.Background())
	if err != nil {
		t.Fatalf("GetUsage returned error: %v", err)
	}

	if gotPath != "/v0/management/usage" {
		t.Fatalf("expected path /v0/management/usage, got %q", gotPath)
	}

	if gotKey != "mgmt-key" {
		t.Fatalf("expected X-Management-Key header, got %q", gotKey)
	}

	if usage.Data["ok"] != true {
		t.Fatalf("expected usage payload to be preserved, got %#v", usage.Data)
	}
}

func TestClientSupportsFirstReleaseOfficialEndpoints(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		want    string
		call    func(*Client) error
		content string
	}{
		{name: "config yaml", want: "/v0/management/config.yaml", call: func(c *Client) error { _, err := c.GetConfigYAML(context.Background()); return err }, content: "plain"},
		{name: "logs", want: "/v0/management/logs", call: func(c *Client) error { _, err := c.GetLogs(context.Background()); return err }, content: "json"},
		{name: "request error logs", want: "/v0/management/request-error-logs", call: func(c *Client) error { _, err := c.GetRequestErrorLogs(context.Background()); return err }, content: "json"},
		{name: "auth files", want: "/v0/management/auth-files", call: func(c *Client) error { _, err := c.ListAuthFiles(context.Background()); return err }, content: "json"},
		{name: "auth status", want: "/v0/management/get-auth-status", call: func(c *Client) error { _, err := c.GetAuthStatus(context.Background()); return err }, content: "json"},
		{name: "latest version", want: "/v0/management/latest-version", call: func(c *Client) error { _, err := c.GetLatestVersion(context.Background()); return err }, content: "json"},
		{name: "google oauth url", want: "/v0/management/oauth/google/url", call: func(c *Client) error { _, err := c.GetGoogleOAuthURL(context.Background()); return err }, content: "json"},
		{name: "github oauth url", want: "/v0/management/oauth/github/url", call: func(c *Client) error { _, err := c.GetGitHubOAuthURL(context.Background()); return err }, content: "json"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotPath string
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				if tc.content == "plain" {
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte("key: value\n"))
					return
				}
				w.Header().Set("Content-Type", "application/json")
				switch tc.want {
				case "/v0/management/logs", "/v0/management/request-error-logs", "/v0/management/auth-files":
					_ = json.NewEncoder(w).Encode([]map[string]any{{"ok": true}})
				default:
					_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "url": "https://example.com"})
				}
			}))
			defer ts.Close()

			client := NewClient(ts.URL)
			if err := tc.call(client); err != nil {
				t.Fatalf("call returned error: %v", err)
			}

			if gotPath != tc.want {
				t.Fatalf("expected path %q, got %q", tc.want, gotPath)
			}
		})
	}
}

func TestAuthFileUploadUsesMultipartPostToOfficialEndpoint(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod, gotContentType string
	var gotBody []byte

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotContentType = r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	client := NewClient(ts.URL, WithManagementKey("mgmt-key"))
	if err := client.UploadAuthFile(context.Background(), "sample.json", []byte("hello")); err != nil {
		t.Fatalf("UploadAuthFile returned error: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Fatalf("expected POST, got %s", gotMethod)
	}
	if gotPath != "/v0/management/auth-files" {
		t.Fatalf("expected auth-files upload path, got %q", gotPath)
	}
	mediaType, _, err := mime.ParseMediaType(gotContentType)
	if err != nil {
		t.Fatalf("expected valid multipart content type, got error: %v", err)
	}
	if mediaType != "multipart/form-data" {
		t.Fatalf("expected multipart/form-data, got %q", mediaType)
	}
	if !bytes.Contains(gotBody, []byte("sample.json")) {
		t.Fatalf("expected multipart body to contain filename, got %q", string(gotBody))
	}
	if !bytes.Contains(gotBody, []byte("hello")) {
		t.Fatalf("expected multipart body to contain file contents, got %q", string(gotBody))
	}
}

func TestDeleteAuthFileTargetsOfficialEndpoint(t *testing.T) {
	t.Parallel()

	var gotPath, gotMethod string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	client := NewClient(ts.URL)
	if err := client.DeleteAuthFile(context.Background(), "folder/file.json"); err != nil {
		t.Fatalf("DeleteAuthFile returned error: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Fatalf("expected DELETE, got %s", gotMethod)
	}
	if gotPath != "/v0/management/auth-files/folder%2Ffile.json" {
		t.Fatalf("expected escaped delete path, got %q", gotPath)
	}
}

func TestTypedModelsPreserveImportantFields(t *testing.T) {
	t.Parallel()

	var authFiles []AuthFile
	if err := json.Unmarshal([]byte(`[{"filename":"a.json","status":"ready","status_message":"ok","disabled":true,"source":"upload"}]`), &authFiles); err != nil {
		t.Fatalf("failed to decode auth files: %v", err)
	}
	if len(authFiles) != 1 || authFiles[0].Filename != "a.json" || authFiles[0].Status != "ready" || authFiles[0].Disabled != true {
		t.Fatalf("unexpected auth file decode result: %#v", authFiles)
	}
	if authFiles[0].Data["source"] != "upload" {
		t.Fatalf("expected passthrough source field, got %#v", authFiles[0].Data)
	}

	var latest LatestVersion
	if err := json.Unmarshal([]byte(`{"version":"1.2.3","available":true,"channel":"stable"}`), &latest); err != nil {
		t.Fatalf("failed to decode latest version: %v", err)
	}
	if latest.Version != "1.2.3" || !latest.Available {
		t.Fatalf("unexpected latest version decode: %#v", latest)
	}
	if latest.Data["channel"] != "stable" {
		t.Fatalf("expected passthrough channel field, got %#v", latest.Data)
	}

	var oauth OAuthURLResponse
	if err := json.Unmarshal([]byte(`{"url":"https://example.com/oauth","provider":"github"}`), &oauth); err != nil {
		t.Fatalf("failed to decode oauth response: %v", err)
	}
	if oauth.URL != "https://example.com/oauth" {
		t.Fatalf("unexpected oauth url: %#v", oauth)
	}
	if oauth.Data["provider"] != "github" {
		t.Fatalf("expected passthrough provider field, got %#v", oauth.Data)
	}

	var config Config
	if err := json.Unmarshal([]byte(`{"debug":true,"port":8800}`), &config); err != nil {
		t.Fatalf("failed to decode config payload: %v", err)
	}
	if config.Data["debug"] != true {
		t.Fatalf("expected config payload preservation, got %#v", config.Data)
	}

	var usage Usage
	if err := json.Unmarshal([]byte(`{"total_tokens":123,"requests":5}`), &usage); err != nil {
		t.Fatalf("failed to decode usage payload: %v", err)
	}
	if usage.Data["requests"] != float64(5) {
		t.Fatalf("expected usage payload preservation, got %#v", usage.Data)
	}

	var status AuthStatus
	if err := json.Unmarshal([]byte(`{"provider":"github","authenticated":true}`), &status); err != nil {
		t.Fatalf("failed to decode auth status payload: %v", err)
	}
	if status.Data["provider"] != "github" {
		t.Fatalf("expected auth status payload preservation, got %#v", status.Data)
	}

	var logs []LogEntry
	if err := json.Unmarshal([]byte(`[{"level":"info","message":"ok"}]`), &logs); err != nil {
		t.Fatalf("failed to decode log entries: %v", err)
	}
	if len(logs) != 1 || logs[0].Data["message"] != "ok" {
		t.Fatalf("expected log payload preservation, got %#v", logs)
	}

	var requestErrors []RequestErrorLogEntry
	if err := json.Unmarshal([]byte(`[{"name":"req.log","reason":"bad gateway"}]`), &requestErrors); err != nil {
		t.Fatalf("failed to decode request error entries: %v", err)
	}
	if len(requestErrors) != 1 || requestErrors[0].Data["reason"] != "bad gateway" {
		t.Fatalf("expected request error payload preservation, got %#v", requestErrors)
	}
}

func TestClientReturnsHelpfulErrorOnNon2xx(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	}))
	defer ts.Close()

	client := NewClient(ts.URL)
	err := client.DeleteAuthFile(context.Background(), "bad.json")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "returned 502") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected status and body in error, got %v", err)
	}
}
