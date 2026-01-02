# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS base
RUN apk add --no-cache git ca-certificates
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

FROM base AS dev
RUN go install github.com/air-verse/air@latest
COPY . .
CMD ["air", "-c", ".air.toml"]

FROM base AS builder
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.20 AS runtime
RUN addgroup -S app && adduser -S app -G app
RUN apk add --no-cache ca-certificates curl
WORKDIR /app
COPY --from=builder /out/api /app/api
USER app
EXPOSE 8080
ENTRYPOINT ["/app/api"]
