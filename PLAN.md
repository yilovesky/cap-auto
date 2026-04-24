# cap-auto Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**Goal:** Build a standalone web control panel named `cap-auto` that runs on port `8800`, talks only to the official CLIProxyAPI Management API, and can be packaged into a single deployable binary for VPS deployment.

**Architecture:** `cap-auto` will use a Go backend serving an embedded static frontend. The backend will proxy authenticated requests to CLIProxyAPI's official Management API, normalize only presentation-layer data, and expose no shadow state. The frontend will provide login, dashboard, auth-file management, config views, log/error inspection, and OAuth launch/status flows.

**Tech Stack:** Go 1.22+, Chi or Gin, net/http reverse client, Go embed, vanilla JS or lightweight frontend, systemd deployment, optional Goreleaser/build script.

---

## Constraints and Non-Negotiables

- Bind `cap-auto` to port `8800`.
- Use **only** official CLIProxyAPI Management API endpoints.
- Do **not** modify CLIProxyAPI source code.
- Do **not** invent enable/disable semantics not present in official API responses.
- Do **not** store parallel provider/auth state outside the official API.
- Deletion and status rendering must map directly to official endpoints/fields.
- Final deliverable must support single-binary VPS deployment.

---

## Proposed Repository Layout

- `cmd/cap-auto/main.go` — app entrypoint
- `internal/config/config.go` — app config/env parsing
- `internal/server/server.go` — HTTP server bootstrap
- `internal/cliapiproxy/client.go` — typed official Management API client
- `internal/cliapiproxy/types.go` — request/response models from official API
- `internal/session/session.go` — in-memory session/key handling for UI login
- `internal/handlers/*.go` — HTTP handlers for frontend/API
- `web/` — frontend assets/source
- `web/dist/` — built frontend assets embedded into binary
- `internal/embed/embed.go` — static asset embedding
- `scripts/build.sh` — local build script
- `packaging/cap-auto.service` — systemd unit
- `README.md` — usage/build/deploy docs
- `docs/api-mapping.md` — explicit UI-to-official-endpoint mapping

---

## Task 1: Bootstrap Go project skeleton

**Objective:** Create the repository structure and minimal Go application layout targeting port 8800.

**Files:**
- Create: `go.mod`
- Create: `cmd/cap-auto/main.go`
- Create: `internal/config/config.go`
- Create: `internal/server/server.go`
- Create: `README.md`

**Step 1: Write failing test**

Create `internal/config/config_test.go` with a test asserting default listen port is `8800`.

```go
func TestDefaultPortIs8800(t *testing.T) {
    cfg := DefaultConfig()
    if cfg.Port != "8800" {
        t.Fatalf("expected default port 8800, got %s", cfg.Port)
    }
}
```

**Step 2: Run test to verify failure**

Run: `go test ./...`
Expected: FAIL because config package does not exist yet.

**Step 3: Write minimal implementation**

Add config defaults and main entrypoint that starts an HTTP server using the configured port.

**Step 4: Run test to verify pass**

Run: `go test ./...`
Expected: PASS.

**Step 5: Commit**

```bash
git add go.mod cmd/cap-auto/main.go internal/config/config.go internal/server/server.go internal/config/config_test.go README.md
git commit -m "feat: bootstrap cap-auto go service"
```

---

## Task 2: Define official Management API client models

**Objective:** Create a typed client layer for the official CLIProxyAPI Management API only.

**Files:**
- Create: `internal/cliapiproxy/client.go`
- Create: `internal/cliapiproxy/types.go`
- Create: `internal/cliapiproxy/client_test.go`
- Create: `docs/api-mapping.md`

**Step 1: Write failing test**

Create tests asserting the client builds requests under `/v0/management` and supports `Authorization: Bearer` and `X-Management-Key` auth modes.

**Step 2: Run test to verify failure**

Run: `go test ./internal/cliapiproxy/... -v`
Expected: FAIL because client does not exist.

**Step 3: Write minimal implementation**

Implement a client with:
- Base URL configuration
- Header injection for either auth style
- Methods for official endpoints used in first release:
  - `/config`
  - `/config.yaml`
  - `/usage`
  - `/logs`
  - `/request-error-logs`
  - `/auth-files`
  - `/get-auth-status`
  - `/latest-version`
  - official OAuth URL endpoints

Document each frontend feature’s exact endpoint mapping in `docs/api-mapping.md`.

**Step 4: Run test to verify pass**

Run: `go test ./internal/cliapiproxy/... -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/cliapiproxy docs/api-mapping.md
git commit -m "feat: add official management api client"
```

---

## Task 3: Add session-based login gate

**Objective:** Require the user to enter a valid management key before accessing management features.

**Files:**
- Create: `internal/session/session.go`
- Create: `internal/handlers/auth.go`
- Create: `internal/handlers/middleware.go`
- Create: `internal/handlers/auth_test.go`

**Step 1: Write failing test**

Write tests that:
- unauthenticated requests to protected UI/API routes get redirected or denied
- valid login stores a session after successful probe to official API
- invalid key is rejected

**Step 2: Run test to verify failure**

Run: `go test ./internal/handlers/... -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

Implement:
- login endpoint/page
- session cookie
- login verification by calling official lightweight endpoint such as `/config` or `/usage`
- middleware to protect management pages

Important: do not persist key beyond the active app/session model unless explicitly designed and documented.

**Step 4: Run test to verify pass**

Run: `go test ./internal/handlers/... -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/session internal/handlers
git commit -m "feat: add management-key login gate"
```

---

## Task 4: Implement dashboard overview endpoints and UI

**Objective:** Provide a summary dashboard using official status and usage endpoints.

**Files:**
- Create: `internal/handlers/dashboard.go`
- Create/Modify: `web/index.html`
- Create/Modify: `web/app.js`
- Create/Modify: `web/styles.css`
- Create: `internal/handlers/dashboard_test.go`

**Step 1: Write failing test**

Write backend tests for dashboard aggregation using mocked official API responses.

**Step 2: Run test to verify failure**

Run: `go test ./internal/handlers/... -run Dashboard -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

Build dashboard sections for:
- usage
- latest version
- debug flag
- logging-to-file
- request-log
- ws-auth
- request retry/max retry interval if available in first pass

UI must display official values only.

**Step 4: Run test to verify pass**

Run: `go test ./internal/handlers/... -run Dashboard -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/handlers web
git commit -m "feat: add dashboard overview"
```

---

## Task 5: Implement auth-files management UI

**Objective:** Support listing, uploading, downloading, deleting, and status display for auth files using official endpoints.

**Files:**
- Create: `internal/handlers/authfiles.go`
- Create: `internal/handlers/authfiles_test.go`
- Modify: `web/app.js`
- Modify: `web/index.html`

**Step 1: Write failing test**

Write tests for listing auth files and mapping official fields:
- `status`
- `status_message`
- `disabled`
- `unavailable`
- `runtime_only`
- `source`

Also test upload/delete/download handler behavior.

**Step 2: Run test to verify failure**

Run: `go test ./internal/handlers/... -run AuthFiles -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

Implement handlers/UI for:
- `GET /auth-files`
- `POST /auth-files`
- `GET /auth-files/download`
- `DELETE /auth-files`

Ensure the UI labels clearly represent official fields and do not invent separate state.

**Step 4: Run test to verify pass**

Run: `go test ./internal/handlers/... -run AuthFiles -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/handlers web
git commit -m "feat: add auth files management"
```

---

## Task 6: Implement logs and request-error inspection

**Objective:** Allow users to inspect logs and request error logs directly from official endpoints.

**Files:**
- Create: `internal/handlers/logs.go`
- Create: `internal/handlers/logs_test.go`
- Modify: `web/app.js`
- Modify: `web/index.html`

**Step 1: Write failing test**

Write tests for:
- loading logs
- clearing logs via official endpoint
- listing request-error-logs
- downloading a selected request-error-log

**Step 2: Run test to verify failure**

Run: `go test ./internal/handlers/... -run Logs -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

Implement handlers/UI backed by official:
- `GET /logs`
- `DELETE /logs`
- `GET /request-error-logs`
- any documented download endpoint for individual error logs if available in final confirmed mapping

**Step 4: Run test to verify pass**

Run: `go test ./internal/handlers/... -run Logs -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/handlers web
git commit -m "feat: add logs and error inspection"
```

---

## Task 7: Implement OAuth launch and status flows

**Objective:** Expose official OAuth start URLs and auth-status polling in the UI.

**Files:**
- Create: `internal/handlers/oauth.go`
- Create: `internal/handlers/oauth_test.go`
- Modify: `web/app.js`
- Modify: `web/index.html`

**Step 1: Write failing test**

Write tests for OAuth provider launch endpoints and status polling wrappers.

**Step 2: Run test to verify failure**

Run: `go test ./internal/handlers/... -run OAuth -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

Add UI/API support for official endpoints:
- `/anthropic-auth-url`
- `/codex-auth-url`
- `/gemini-cli-auth-url`
- `/antigravity-auth-url`
- `/get-auth-status`

**Step 4: Run test to verify pass**

Run: `go test ./internal/handlers/... -run OAuth -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/handlers web
git commit -m "feat: add oauth launcher flows"
```

---

## Task 8: Embed frontend and produce single-binary build

**Objective:** Package frontend assets into the Go binary and provide reproducible build output.

**Files:**
- Create: `internal/embed/embed.go`
- Create: `scripts/build.sh`
- Create: `Makefile`
- Create: `internal/embed/embed_test.go`

**Step 1: Write failing test**

Write a test that verifies embedded assets are available for serving.

**Step 2: Run test to verify failure**

Run: `go test ./internal/embed/... -v`
Expected: FAIL.

**Step 3: Write minimal implementation**

Implement:
- Go embed for `web/dist` or static web assets
- build script producing `dist/cap-auto-linux-amd64`
- explicit bind default `:8800`

**Step 4: Run test to verify pass**

Run: `go test ./internal/embed/... -v && go test ./...`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/embed scripts/build.sh Makefile
git commit -m "feat: add embedded single-binary build"
```

---

## Task 9: Add VPS deployment assets

**Objective:** Prepare systemd-based binary deployment for the target VPS.

**Files:**
- Create: `packaging/cap-auto.service`
- Create: `docs/deploy.md`
- Modify: `README.md`

**Step 1: Write failing test**

For this task, verification replaces code-level unit testing.
Create a deployment checklist in `docs/deploy.md` and verify the service file references port 8800 and the built binary path.

**Step 2: Verify missing assets**

Run: `test -f packaging/cap-auto.service`
Expected: FAIL initially.

**Step 3: Write minimal implementation**

Provide:
- systemd service file
- environment variable support for CLIProxyAPI base URL and listen address
- deploy steps for copying binary to VPS and enabling service

**Step 4: Run verification**

Run: `grep -n "8800\|ExecStart" packaging/cap-auto.service docs/deploy.md README.md`
Expected: matching lines present.

**Step 5: Commit**

```bash
git add packaging/cap-auto.service docs/deploy.md README.md
git commit -m "docs: add vps deployment assets"
```

---

## Task 10: Push initial implementation and prepare release workflow

**Objective:** Connect local repo to GitHub, push main branch, and prepare release-oriented binary output.

**Files:**
- Modify: `.gitignore`
- Optionally create: `.github/workflows/release.yml`

**Step 1: Verify git remote not yet fully configured**

Run: `git remote -v`
Expected: no origin or incomplete auth setup.

**Step 2: Implement remote/release setup**

Configure origin for `https://github.com/yilovesky/cap-auto.git`, push `main`, and optionally add release automation later.

**Step 3: Verify**

Run: `git remote -v && git branch --show-current`
Expected: `origin` present and branch `main`.

**Step 4: Commit if workflow file added**

```bash
git add .gitignore .github/workflows/release.yml
git commit -m "ci: add binary release workflow"
```

---

## Verification Checklist

- [ ] App defaults to port `8800`
- [ ] Login gate requires a valid Management API key before management access
- [ ] Every surfaced action maps to a documented official endpoint
- [ ] No shadow state for provider/auth enablement exists
- [ ] Frontend assets are served from the binary
- [ ] Binary build succeeds locally
- [ ] systemd service file is ready for VPS deployment
- [ ] GitHub repo `yilovesky/cap-auto` contains the project

---

## Execution Handoff

Plan complete and saved. Ready to execute using subagent-driven-development, but the current environment is missing Go (`go: command not found`). Before code implementation and binary build can proceed, install Go 1.22+ on this machine or switch execution to a machine/container that has Go available.