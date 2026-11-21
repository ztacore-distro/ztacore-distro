#checkov:skip=CKV_DOCKER_2: Health checks are handled by Kubernetes liveness/readiness probes
FROM golang:1.26-alpine AS builder

WORKDIR /workspace

# Copy Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o manager ./cmd/manager

FROM registry.access.redhat.com/ubi9/ubi-minimal:9.4@sha256:c0e70387664f30cd9cf2795b547e4a9a51002c44a4a86aa9335ab030134bf392

WORKDIR /tmp

# Copy binary
COPY --from=builder /workspace/manager /manager

# Run as non-root user
USER 1001

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s CMD curl -f http://localhost:8080/healthz || exit 1

ENTRYPOINT ["/manager"]