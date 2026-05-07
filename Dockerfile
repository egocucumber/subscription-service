# ── Stage 1: build ───────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

# Install swaggo for generating Swagger docs at build time.
RUN go install github.com/swaggo/swag/cmd/swag@latest

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Generate Swagger docs (output replaces the placeholder docs/docs.go).
RUN swag init -g cmd/api/main.go -o docs --parseDependency

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-w -s" \
    -o /subscription-service \
    ./cmd/api

# ── Stage 2: runtime ─────────────────────────────────────────────────────────
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /subscription-service .

EXPOSE 8080

ENTRYPOINT ["./subscription-service"]
