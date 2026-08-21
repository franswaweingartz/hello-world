# Build stage
# Using digest pinning for reproducible builds and security
FROM golang:1.25-alpine@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59 AS builder

WORKDIR /build

# Copy go mod files first for better caching
COPY app/go.mod app/go.sum* ./
RUN go mod download

# Copy source code
COPY app/main.go ./

# Build the binary with optimizations and version info
# Keep debug symbols for production troubleshooting
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildDate=${BUILD_DATE}" \
    -o hello-world .

# Final stage
# Using digest pinning for security and reproducibility
FROM alpine:3.23@sha256:fd791d74b68913cbb027c6546007b3f0d3bc45125f797758156952bc2d6daf40

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates=20260611-r0

# Create non-root user
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/hello-world .

# Change ownership
RUN chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Run the application
CMD ["./hello-world"]
