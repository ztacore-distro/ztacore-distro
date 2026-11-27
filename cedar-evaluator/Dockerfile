FROM rust:1.100-bookworm AS builder
# aws-lc-fips-sys hard-depends on Go and Perl in addition to CMake (per its README).
RUN apt-get update && apt-get install -y --no-install-recommends cmake golang-go perl \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY Cargo.toml Cargo.lock ./
COPY src ./src
RUN cargo build --release

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=builder /src/target/release/cedar-evaluator /cedar-evaluator
USER 65532:65532
ENTRYPOINT ["/cedar-evaluator"]
