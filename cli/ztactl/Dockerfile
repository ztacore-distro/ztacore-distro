FROM golang:1.26-alpine AS builder

WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o ztactl ./cmd/ztactl

FROM registry.access.redhat.com/ubi9/ubi-minimal:latest

WORKDIR /tmp

COPY --from=builder /workspace/ztactl /ztactl

USER 1001

ENTRYPOINT ["/ztactl"]
