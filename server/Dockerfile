FROM golang:1.25-bookworm AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
# Pure-Go static binary (zero CGO). GOAMD64=v1 ensures compatibility with non-AVX CPUs
# such as Intel Celeron J3355 (Synology DS218+) while safely supporting arm64 builds.
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} GOAMD64=v1 \
    go build -trimpath -ldflags="-s -w" -o /out/waymark-server .

# Minimal FROM scratch runtime (~12 MB): zero glibc, zero musl, zero shell.
# Compatible with modern Linux kernels and older NAS kernels (including Linux 4.4).
FROM scratch

LABEL org.opencontainers.image.title="Waymark Server" \
      org.opencontainers.image.description="Self-hosted zero-knowledge E2EE personal location timeline & travel chronicle" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="1.0.0"

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /out/waymark-server /waymark-server

WORKDIR /data

ENV PORT=8080 \
    DATA_DIR=/data \
    TRUST_PROXY=true \
    TZ=UTC

EXPOSE 8080
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/waymark-server", "healthcheck"]

ENTRYPOINT ["/waymark-server"]
