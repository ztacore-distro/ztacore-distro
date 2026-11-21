FROM golang:1.26-alpine AS builder

WORKDIR /workspace

# Copy Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o manager ./cmd/manager

FROM registry.access.redhat.com/ubi9/ubi-minimal:latest

WORKDIR /tmp

# Copy binary
COPY --from=builder /workspace/manager /manager

# Run as non-root user
USER 1001

EXPOSE 8080

ENTRYPOINT ["/manager"]