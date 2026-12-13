FROM golang:1.26.5-bookworm AS builder

WORKDIR /src

ENV GOPROXY=https://package-mirror.liara.ir/repository/go/,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/market-data ./cmd/server

FROM golang:1.26.5-bookworm

RUN groupadd --system --gid 10001 appuser \
 && useradd --system --uid 10001 --gid appuser --home-dir /app --shell /usr/sbin/nologin appuser

WORKDIR /app
COPY --from=builder --chown=appuser:appuser /out/market-data /app/market-data

USER appuser

EXPOSE 8080

ENV HTTP_ADDR=:8080 \
    REQUIRE_API_KEY=true \
    REFRESH_INTERVAL=5m \
    REFRESH_TIMEOUT=3m \
    CACHE_TTL=6m \
    CACHE_MAX_STALE=1h \
    LOG_LEVEL=info \
    TGJU_TIMEOUT=20s \
    TGJU_MIN_INTERVAL=250ms

HEALTHCHECK --interval=30s --timeout=3s --start-period=20s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/health || exit 1

ENTRYPOINT ["/app/market-data"]
