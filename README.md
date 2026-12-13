# Market Data Provider

Standalone Go service that collects market prices from TGJU, normalizes them, and exposes a stable REST API for other services.

Consumers use internal symbols. They do not need TGJU URLs, HTML selectors, or profile identifiers.

## Current catalog

| Symbol | Meaning | Currency | Unit |
|---|---|---|---|
| `gold_18k` | Gold 18K / 750 | IRR | gram |
| `gold_24k` | Gold 24K | IRR | gram |
| `gold_ounce` | Gold ounce | USD | ounce |
| `silver_999` | Silver 999 gram | IRR | gram |
| `silver_ounce` | Silver ounce | USD | ounce |
| `copper` | Copper | USD | pound |
| `usd` | Free-market US dollar | IRR | banknote |
| `btc` | Bitcoin | USD | coin |
| `tse_index` | Tehran Stock Exchange overall index | IRR | point |

Prices are integers. Reconstruct the decimal with `price / 10^scale`.

`freshness` is always explicit:

- `fresh`: updated within `CACHE_TTL`
- `stale`: last successful quote is older than TTL, returned only with `freshness=stale`
- `unavailable`: no usable quote

Stale quotes are never labeled fresh.

## Architecture

Modular monolith:

- `internal/domain`: assets, prices, freshness
- `internal/provider`: provider interface
- `internal/provider/tgju`: TGJU HTTP client and HTML parser
- `internal/registry`: asset catalog
- `internal/cache`: in-memory TTL cache
- `internal/application`: fetch, cache, batch, stale handling
- `internal/transport/http`: REST API
- `internal/config`, `internal/observability`

A new provider can be added by implementing `provider.Provider` and registering source IDs. Public API symbols stay unchanged.

TGJU parsing uses the live profile markup:

- price: `.stocks-header [data-col="info.last_trade.PDrCotVal"]`
- currency / unit: profile header values
- source time: `زمان ثبت آخرین نرخ`

The TSE index is sourced from `gc30`. The older `bourse` profile is not used because it is stale.

## Run

```bash
make run
```

Optional environment:

```bash
HTTP_ADDR=:8080
REFRESH_INTERVAL=5m
REFRESH_TIMEOUT=3m
CACHE_TTL=6m
CACHE_MAX_STALE=1h
API_KEYS=secret-one,secret-two
API_KEY_FILE=/run/secrets/market_api_key
REQUIRE_API_KEY=true
TGJU_TIMEOUT=15s
HTTP_WRITE_TIMEOUT=60s
RATE_LIMIT_RPS=20
```

Prices are fetched in the background at startup and then every `REFRESH_INTERVAL`. API requests read that cache. `CACHE_TTL` is slightly longer than the interval so a quote stays `fresh` between successful polls. If TGJU fails, the last quote is returned as `stale` until `CACHE_MAX_STALE`.

`API_KEYS` accepts a comma-separated list. `API_KEY_FILE` accepts the same list, one key per line, and is how the Swarm stack loads the Docker secret. When `REQUIRE_API_KEY=true`, the process exits unless at least one key is configured.

Send the key on every `/api` and `/metrics` request:

```bash
curl -s -H "X-API-Key: secret-one" http://localhost:8080/api/v1/prices/usd
```

`Authorization: Bearer secret-one` is also accepted. `/health` and `/ready` stay public so orchestrators can probe the process. If `API_KEYS` and `API_KEY_FILE` are both empty and `REQUIRE_API_KEY` is false, authentication is disabled.

## API examples

```bash
curl -s http://localhost:8080/health
curl -s -H "X-API-Key: secret-one" http://localhost:8080/api/v1/assets
curl -s -H "X-API-Key: secret-one" http://localhost:8080/api/v1/prices/gold_18k
curl -s -H "X-API-Key: secret-one" "http://localhost:8080/api/v1/prices?symbols=usd,btc,tse_index"
curl -s -H "X-API-Key: secret-one" "http://localhost:8080/api/v1/prices?category=gold"
curl -s -H "X-API-Key: $API_KEY" https://price.aventco.ir/api/v1/prices/usd
```

OpenAPI: [`api/openapi.yaml`](api/openapi.yaml)

Go client example: [`examples/client/main.go`](examples/client/main.go)

## Tests

Tests use HTML fixtures and `httptest`. They do not call live TGJU.

```bash
make fmt
make vet
make test
```

## Docker

```bash
cp .env.example .env
# set API_KEYS in .env
make docker-build
make docker-run
```

## Swarm

The service joins the existing `traefik-net` and is published by the Traefik already on the Swarm. Public URL: `https://price.aventco.ir`.

Point DNS for `price.aventco.ir` at the same Swarm manager used by the other `aventco` services.

GitLab deploys the stack the same way as `avent_ui` and `avent_api`:

- `main` builds `avent_price` and deploys service `avent_price` on `price.aventco.ir`
- `dev` builds `avent_dev_price` and deploys service `avent_dev_price` on `dev-price.aventco.ir`

Set the GitLab `ENV_FILE` for this project to at least:

```bash
API_KEYS=replace-with-a-long-random-key
REQUIRE_API_KEY=true
REFRESH_INTERVAL=5m
```

GitHub Actions in [`.github/workflows/swarm.yml`](.github/workflows/swarm.yml) only updates the image of a service that already exists. Use the same registry and Swarm variables as the other Avent repositories:

- `DOCKER_REGISTRY_USER`
- `DOCKER_REGISTRY_PASSWORD`
- `SWARM_HOST`
- `SWARM_USER`
- `SWARM_PORT` if SSH is not `22`
- secret `SWARM_SSH_KEY`

The first deploy must create the service, either from the GitLab `main` pipeline or with:

```bash
export APP_NAME=price
export DOMAIN=price.aventco.ir
export APP_PORT=8080
export DOCKER_IMAGE=registry.aventco.ir/avent_price:latest
export API_KEYS=replace-with-a-long-random-key
docker stack deploy --with-registry-auth -c docker-compose.yml avent
```

Compose: [`docker-compose.yml`](docker-compose.yml). One replica fetches every price every 5 minutes. Clients call the API with that key:

```bash
curl -s -H "X-API-Key: $API_KEYS" https://price.aventco.ir/api/v1/prices/usd
```

## Operations

- `/health` liveness
- `/ready` readiness
- `/metrics` Prometheus metrics for provider requests, duration, failures, cache hits/misses, last refresh, and API traffic
- graceful shutdown on SIGINT/SIGTERM
- outbound timeout, bounded retries, and a minimum interval between TGJU requests
- inbound rate limiting, request size limits, and safe error bodies
