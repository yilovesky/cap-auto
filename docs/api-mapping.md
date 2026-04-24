# API Mapping

All first-release UI actions must call the official CLIProxyAPI Management API under the `/v0/management` prefix.

## Official authentication

The client supports both official authentication styles:
- `Authorization: Bearer <key>`
- `X-Management-Key: <key>`

## Core views

- Dashboard/config view → `GET /v0/management/config`
- Raw config download/view → `GET /v0/management/config.yaml`
- Usage view → `GET /v0/management/usage`
- Runtime logs view → `GET /v0/management/logs`
- Request error logs view → `GET /v0/management/request-error-logs`
- Latest version/status view → `GET /v0/management/latest-version`

## Auth files

- List auth files → `GET /v0/management/auth-files`
- Upload auth file → `POST /v0/management/auth-files`
- Delete auth file → `DELETE /v0/management/auth-files/{filename}`
- Auth status summary → `GET /v0/management/get-auth-status`

## OAuth launch and status flows

- Launch Google OAuth flow → `GET /v0/management/oauth/google/url`
- Launch GitHub OAuth flow → `GET /v0/management/oauth/github/url`
- OAuth status polling / auth-state refresh → `GET /v0/management/get-auth-status`

## Frontend feature mapping

- Login gate validation probe → `GET /v0/management/config`
- Dashboard overview cards → `GET /v0/management/usage`, `GET /v0/management/latest-version`, `GET /v0/management/config`
- Auth file table → `GET /v0/management/auth-files`
- Auth file upload action → `POST /v0/management/auth-files`
- Auth file deletion action → `DELETE /v0/management/auth-files/{filename}`
- Logs panel → `GET /v0/management/logs`
- Request error inspection → `GET /v0/management/request-error-logs`
- OAuth action buttons → corresponding official OAuth URL endpoint
- OAuth post-launch status panel → `GET /v0/management/get-auth-status`
