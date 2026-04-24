package cliapiproxy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"strings"
)

type AuthMode int

const (
	AuthModeNone AuthMode = iota
	AuthModeBearer
	AuthModeManagementKey
)

type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
	authMode   AuthMode
	authValue  string
}

type Option func(*Client)

func NewClient(rawBaseURL string, opts ...Option) *Client {
	parsed, err := url.Parse(rawBaseURL)
	if err != nil {
		panic(fmt.Sprintf("invalid base URL: %v", err))
	}

	c := &Client{
		baseURL:    parsed,
		httpClient: http.DefaultClient,
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

func WithBearerToken(token string) Option {
	return func(c *Client) {
		c.authMode = AuthModeBearer
		c.authValue = token
	}
}

func WithManagementKey(key string) Option {
	return func(c *Client) {
		c.authMode = AuthModeManagementKey
		c.authValue = key
	}
}

func (c *Client) GetConfig(ctx context.Context) (Config, error) {
	var out Config
	err := c.doJSON(ctx, http.MethodGet, "/config", nil, &out)
	return out, err
}

func (c *Client) GetConfigYAML(ctx context.Context) ([]byte, error) {
	return c.doBytes(ctx, http.MethodGet, "/config.yaml", nil)
}

func (c *Client) GetUsage(ctx context.Context) (Usage, error) {
	var out Usage
	err := c.doJSON(ctx, http.MethodGet, "/usage", nil, &out)
	return out, err
}

func (c *Client) GetLogs(ctx context.Context) ([]LogEntry, error) {
	var out []LogEntry
	err := c.doJSON(ctx, http.MethodGet, "/logs", nil, &out)
	return out, err
}

func (c *Client) GetRequestErrorLogs(ctx context.Context) ([]RequestErrorLogEntry, error) {
	var out []RequestErrorLogEntry
	err := c.doJSON(ctx, http.MethodGet, "/request-error-logs", nil, &out)
	return out, err
}

func (c *Client) ListAuthFiles(ctx context.Context) ([]AuthFile, error) {
	var out []AuthFile
	err := c.doJSON(ctx, http.MethodGet, "/auth-files", nil, &out)
	return out, err
}

func (c *Client) UploadAuthFile(ctx context.Context, filename string, content []byte) error {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return err
	}
	if _, err := part.Write(content); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	return c.do(ctx, http.MethodPost, "/auth-files", &requestBody{
		reader:      &body,
		contentType: writer.FormDataContentType(),
	}, nil)
}

func (c *Client) DeleteAuthFile(ctx context.Context, filename string) error {
	return c.do(ctx, http.MethodDelete, "/auth-files/"+url.PathEscape(filename), nil, nil)
}

func (c *Client) GetAuthStatus(ctx context.Context) (AuthStatus, error) {
	var out AuthStatus
	err := c.doJSON(ctx, http.MethodGet, "/get-auth-status", nil, &out)
	return out, err
}

func (c *Client) GetLatestVersion(ctx context.Context) (LatestVersion, error) {
	var out LatestVersion
	err := c.doJSON(ctx, http.MethodGet, "/latest-version", nil, &out)
	return out, err
}

func (c *Client) GetGoogleOAuthURL(ctx context.Context) (OAuthURLResponse, error) {
	var out OAuthURLResponse
	err := c.doJSON(ctx, http.MethodGet, "/oauth/google/url", nil, &out)
	return out, err
}

func (c *Client) GetGitHubOAuthURL(ctx context.Context) (OAuthURLResponse, error) {
	var out OAuthURLResponse
	err := c.doJSON(ctx, http.MethodGet, "/oauth/github/url", nil, &out)
	return out, err
}

type requestBody struct {
	reader      io.Reader
	contentType string
}

func (c *Client) doJSON(ctx context.Context, method, endpoint string, body *requestBody, out any) error {
	return c.do(ctx, method, endpoint, body, func(resp *http.Response) error {
		defer resp.Body.Close()
		return json.NewDecoder(resp.Body).Decode(out)
	})
}

func (c *Client) doBytes(ctx context.Context, method, endpoint string, body *requestBody) ([]byte, error) {
	var data []byte
	err := c.do(ctx, method, endpoint, body, func(resp *http.Response) error {
		defer resp.Body.Close()
		var err error
		data, err = io.ReadAll(resp.Body)
		return err
	})
	return data, err
}

func (c *Client) do(ctx context.Context, method, endpoint string, body *requestBody, consume func(*http.Response) error) error {
	resp, err := c.doRequest(ctx, method, endpoint, body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		payload, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("management api %s %s returned %d: %s", method, endpoint, resp.StatusCode, strings.TrimSpace(string(payload)))
	}

	if consume != nil {
		return consume(resp)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func (c *Client) doRequest(ctx context.Context, method, endpoint string, body *requestBody) (*http.Response, error) {
	requestURL := *c.baseURL
	requestURL.Path = path.Join(c.baseURL.Path, "/v0/management", endpoint)

	var reader io.Reader
	if body != nil {
		reader = body.reader
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL.String(), reader)
	if err != nil {
		return nil, err
	}

	if body != nil && body.contentType != "" {
		req.Header.Set("Content-Type", body.contentType)
	}

	switch c.authMode {
	case AuthModeBearer:
		req.Header.Set("Authorization", "Bearer "+c.authValue)
	case AuthModeManagementKey:
		req.Header.Set("X-Management-Key", c.authValue)
	}

	return c.httpClient.Do(req)
}
