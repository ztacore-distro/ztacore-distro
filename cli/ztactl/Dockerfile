#checkov:skip=CKV_DOCKER_2: CLI image, not a long-running service
FROM golang:1.26-alpine AS builder

WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o ztactl ./cmd/ztactl

FROM registry.access.redhat.com/ubi9/ubi-minimal:9.4@sha256:c0e70387664f30cd9cf2795b547e4a9a51002c44a4a86aa9335ab030134bf392

WORKDIR /tmp

COPY --from=builder /workspace/ztactl /ztactl

USER 1001

HEALTHCHECK --interval=30s --timeout=5s CMD curl -f http://localhost:8080/healthz || exit 1

ENTRYPOINT ["/ztactl"]
