# Build stage
FROM golang:1.21-alpine AS build
WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
ARG VERSION=0.0.1-SNAPSHOT
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w -X main.version=${VERSION}" -o addressbook-api ./cmd/server

# Runtime stage
FROM alpine:3.19
WORKDIR /app

# Add non-root user for security
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Install ca-certificates for HTTPS
RUN apk add --no-cache ca-certificates wget

# Copy the built binary
COPY --from=build /app/addressbook-api .

# Change ownership
RUN chown -R appuser:appgroup /app
USER appuser:appgroup

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/actuator/health || exit 1

# Run the application
ENTRYPOINT ["./addressbook-api"]
