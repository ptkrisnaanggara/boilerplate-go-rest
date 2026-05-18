# Start from the official Go base image (build stage)
FROM golang:1.24-alpine AS builder

# Install security updates
RUN apk update && apk upgrade && apk add --no-cache ca-certificates tzdata

# Set the working directory
WORKDIR /build

# Copy go.mod and go.sum first (better layer caching)
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Install swag and generate docs
RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN swag init

# Build with security flags
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.version=$(cat VERSION 2>/dev/null || echo 'dev')" \
    -trimpath \
    -o /app/main .

# ==============================
# Production stage (minimal image)
# ==============================
FROM scratch

# Import CA certificates and timezone data from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy the binary
COPY --from=builder /app/main /main

# Copy migration files (needed at runtime)
COPY --from=builder /build/app/database/migrations /app/database/migrations

# Non-root user (UID 65534 = nobody)
USER 65534:65534

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/main", "health"] || exit 1

# Run the binary
ENTRYPOINT ["/main"]
