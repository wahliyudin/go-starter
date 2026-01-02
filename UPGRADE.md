# Upgrade Guide

This guide covers upgrading the Go toolchain and module dependencies.

## Quick checks

```bash
go version
go env GOTOOLCHAIN
go list -m -u all
```

## Upgrade Go

### Patch upgrade (example: 1.24.2 -> 1.24.3)

Only update the toolchain line; the `go` directive stays on the minor version.

```bash
go mod edit -toolchain=go1.24.3
```

### Minor upgrade (example: 1.24 -> 1.25)

```bash
go mod edit -go=1.25 -toolchain=go1.25.0
```

Also update the Docker image:

```Dockerfile
FROM golang:1.25-alpine AS base
```

Then tidy and test:

```bash
go mod tidy
go test ./...
go test -race ./...
```

## Upgrade dependencies

### Update all direct dependencies (minor/patch)

```bash
go get -u ./...
go mod tidy
```

### Update a specific module

```bash
go get github.com/gin-gonic/gin@v1.11.0
go mod tidy
```

### Major upgrade (breaking changes)

1) Set the target major version explicitly.
2) Follow the module's changelog and update code as needed.

```bash
go get gorm.io/gorm@v2.x.x
go mod tidy
```

Note: Some modules change import paths with major versions (for example, `/v2`).

## Keep versions pinned

If `go mod tidy` updates the `go` or `toolchain` lines unexpectedly, re-pin them:

```bash
go mod edit -go=1.24 -toolchain=go1.24.2
```

## Post-upgrade checklist

```bash
go test ./...
go test -race ./...
golangci-lint run
```

Optionally rebuild containers:

```bash
docker compose -f docker-compose.dev.yml build
```
