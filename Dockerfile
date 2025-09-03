# Stage 1: Build the application
FROM golang:1.24.0-alpine AS builder

# Install build dependencies (git for go mod, ca-certificates for SSL)
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files first to leverage Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# -ldflags="-s -w" strips debug symbols to reduce size
# -tags netgo ensures static linking of net package
# CGO_ENABLED=0 for fully static binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -tags netgo -o /app/main .

# Stage 2: Create minimal runtime image
FROM scratch

# Import from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/main /main

# Copy any static files if needed (templates, configs, etc.)
COPY --from=builder /app/docs ./docs

# Copy timezone data and files
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Expose the port your app runs on
EXPOSE 1337

# Command to run the application
CMD ["/main"]