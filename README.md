# cap-auto

`cap-auto` is a standalone Go web control panel intended to run as a single deployable binary on a VPS. It talks only to the official CLIProxyAPI Management API and is designed so the final delivery can be downloaded and deployed directly.

## Current status

Implemented so far:
- Go service bootstrap with default port `8800`
- Official CLIProxyAPI Management API client
- Session-based management-key login gate

## Build

```bash
go build -o cap-auto ./cmd/cap-auto
```

## Run

```bash
./cap-auto
```

The server listens on port `8800` by default.

## Test

```bash
go test ./...
```

## Packaging goal

The project is being built toward a delivery model where the user can download a release artifact and place it on a VPS directly for deployment.
