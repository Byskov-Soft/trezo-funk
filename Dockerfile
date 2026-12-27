# Build stage
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=0 creates statically linked binaries that work across all Linux distributions
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/server ./cmd/server

# Runtime stage
# Alpine 3.23 ships Node 24.
FROM alpine:3.23

# Install runtime dependencies:
# - nodejs for META_RUNTIME=node functions/processes
# - ca-certificates/file/binutils for HTTPS and binary validation tooling
RUN apk --no-cache add \
    nodejs \
    ca-certificates \
    file \
    binutils

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/server .

# Expose port
EXPOSE 8080

# Run the application
CMD ["./server"]

