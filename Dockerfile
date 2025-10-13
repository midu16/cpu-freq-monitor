# Build stage
FROM golang:1.21-alpine AS builder

# Build arguments for versioning
ARG VERSION=latest
ARG BUILD_DATE
ARG VCS_REF
ARG TARGETOS=linux
ARG TARGETARCH=amd64

# Install git and ca-certificates
RUN apk add --no-cache git ca-certificates

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the applications with version info
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -a -installsuffix cgo \
    -ldflags="-w -s -X main.Version=${VERSION} -X main.BuildDate=${BUILD_DATE} -X main.GitCommit=${VCS_REF}" \
    -o cpu-freq ./cmd/cpu-freq

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -a -installsuffix cgo \
    -ldflags="-w -s -X main.Version=${VERSION} -X main.BuildDate=${BUILD_DATE} -X main.GitCommit=${VCS_REF}" \
    -o cpu-freq-monitor ./cmd/cpu-freq-monitor

# Final stage
FROM alpine:latest

# Build arguments for labels
ARG VERSION=latest
ARG BUILD_DATE
ARG VCS_REF
ARG VCS_URL="https://github.com/midu/cpu-freq-monitor"

# OCI Image annotations
LABEL org.opencontainers.image.created="${BUILD_DATE}" \
      org.opencontainers.image.authors="midu" \
      org.opencontainers.image.url="${VCS_URL}" \
      org.opencontainers.image.documentation="${VCS_URL}/blob/main/README.md" \
      org.opencontainers.image.source="${VCS_URL}" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${VCS_REF}" \
      org.opencontainers.image.vendor="midu" \
      org.opencontainers.image.title="CPU Frequency Monitor" \
      org.opencontainers.image.description="Enhanced CPU frequency monitoring without cpupower, RT-kernel compatible" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.base.name="alpine:latest"

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Create non-root user (UID will be assigned by OpenShift)
RUN addgroup -S appgroup && \
    adduser -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binaries from builder stage
COPY --from=builder /app/cpu-freq .
COPY --from=builder /app/cpu-freq-monitor .

# Copy documentation
COPY README.md QUICK_START.md ENHANCED_ACCURACY.md ./

# Change ownership to non-root user
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ./cpu-freq || exit 1

# Expose port if needed (for future web interface)
EXPOSE 8080

# Default command
CMD ["./cpu-freq", "--live"]