#checkov:skip=CKV_DOCKER_2: Health checks are handled by Kubernetes liveness/readiness probes
FROM golang:1.26-alpine AS builder

# Pass --build-arg GOFIPS140=v1.26.0 to link the validated Go Cryptographic Module.
# The default keeps normal builds standard (no FIPS mode linked in).
ARG GOFIPS140=off
ENV GOFIPS140=${GOFIPS140}

WORKDIR /workspace

# Copy Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o manager ./cmd/manager

# FIPS 140-3: crypto comes from the Go module linked at build time; base is UBI 9, pinned by digest.
FROM registry.access.redhat.com/ubi9/ubi-micro:latest@sha256:9a20f9b755ac6d976f5259bc482b244d61afc340fd3b435f4465d5b4c7ba6d50

WORKDIR /tmp

# Copy binary
COPY --from=builder /workspace/manager /manager

# Run as non-root user
USER 1001

EXPOSE 8080


ENTRYPOINT ["/manager"]