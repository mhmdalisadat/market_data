# Market Data Provider

Standalone Go service that collects market prices from TGJU and TSETMC, normalizes them, and exposes a stable REST API for other services.

Consumers use internal symbols. They do not need TGJU URLs, HTML selectors, TSETMC instrument codes, or Persian tickers.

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
| `khodro` | Iran Khodro | IRR | share |
| `foolad` | Mobarakeh Steel | IRR | share |
| `shasta` | Social Security Investment Co | IRR | share |
| `femeli` | National Iranian Copper | IRR | share |
| `shabandar` | Bandar Abbas Oil Refining | IRR | share |
| `shepna` | Esfahan Oil Refining | IRR | share |
| `shetran` | Tehran Oil Refining | IRR | share |
| `vemellat` | Bank Mellat | IRR | share |
| `vetejarat` | Bank Tejarat | IRR | share |
| `vesaderat` | Bank Saderat | IRR | share |
| `vapars` | Bank Parsian | IRR | share |
| `khasapa` | SAIPA | IRR | share |
| `zob` | Esfahan Steel | IRR | share |
| `fakhuz` | Khuzestan Steel | IRR | share |
| `fars` | Persian Gulf Petrochemical | IRR | share |
| `rampena` | MAPNA Group | IRR | share |
| `akhaber` | Telecommunication Company of Iran | IRR | share |
| `kchad` | Chadormalu Mining and Industrial | IRR | share |
| `sepid` | Sepid Makian | IRR | share |
| `zkosar` | Kosar Agricultural Investment | IRR | share |
| `ktabas` | Negin Tabas Coal | IRR | share |
| `kparvar` | Parvadeh Tabas Coal Processing | IRR | share |
| `shsakht` | Oil Industries Engineering and Construction | IRR | share |
| `hafari` | North Drilling | IRR | share |
| `tasiko` | Sadr Tamin Investment | IRR | share |
| `vamaaden` | Mines and Metals Development | IRR | share |
| `kansar` | Refractory Miners | IRR | share |
| `kmaseh` | Foundry Sand Supply | IRR | share |
| `mohtasham` | Alborz Mashhad Textile | IRR | share |
| `nakhris` | Khosravi Khorasan Spinning | IRR | share |
| `vmelli` | Melli Industrial Group | IRR | share |
| `chkhazar` | Caspian Khazar Wood | IRR | share |
| `chnopa` | Neopan 22 Bahman | IRR | share |
| `chap` | Asan Qazvin Printing | IRR | share |
| `kolan` | Colan Cell | IRR | share |
| `chafst` | Offset Printing | IRR | share |
| `pyazd` | Yazd Tire | IRR | share |
| `pkavir` | Kavir Tire | IRR | share |
| `ako` | Ako Iranian Battery | IRR | share |
| `madira` | Madiran Industries | IRR | share |
| `farak` | Machine Sazi Arak | IRR | share |
| `fama` | Ama Industrial | IRR | share |
| `entekhab` | Entekhab Electronic Group | IRR | share |
| `tayra` | Iran Tractor | IRR | share |
| `btrans` | Iran Transfo | IRR | share |
| `bswitch` | Pars Switch | IRR | share |
| `lpars` | Pars Electric | IRR | share |
| `lpayam` | Payam Industries | IRR | share |
| `neyshekar` | Sugarcane Development | IRR | share |
| `ghhokmat` | Hegmatan Sugar | IRR | share |
| `vghadir` | Ghadir Investment | IRR | share |
| `mobin` | Mobin Energy Persian Gulf | IRR | share |
| `bfajr` | Fajr Energy Persian Gulf | IRR | share |
| `abasia` | Asia Water Development | IRR | share |
| `ghkurosh` | Kourosh Food Industry | IRR | share |
| `ghbehshahr` | Behshahr Industrial | IRR | share |
| `tipiko` | Tamin Pharmaceutical Investment | IRR | share |
| `vapakhsh` | Darou Pakhsh | IRR | share |
| `taban` | Taban Farda Petrochemical | IRR | share |
| `khsadra` | Iran Marine Industrial | IRR | share |
| `balas` | Railway Construction and Installation | IRR | share |
| `bmila` | Milad Pars Investment | IRR | share |
| `ofogh` | Ofogh Kourosh Chain Stores | IRR | share |
| `ghasem` | Ghasem Iran | IRR | share |
| `ksaveh` | Sina Tile and Ceramic | IRR | share |
| `kperspolis` | Persepolis Tile and Stone | IRR | share |
| `sita` | Tamin Cement Investment | IRR | share |
| `sfars` | Fars and Khuzestan Cement | IRR | share |
| `kpashir` | Iran Glass Wool | IRR | share |
| `khamedan` | Hamedan Glass | IRR | share |
| `samga` | Cultural Heritage Investment Group | IRR | share |
| `goshan` | Shandiz Padideh International | IRR | share |
| `saba` | Saba Tamin Financial Group | IRR | share |
| `vkharazm` | Kharazmi Investment | IRR | share |
| `vshahr` | Bank Shahr | IRR | share |
| `valnovin` | Eghtesad Novin Leasing | IRR | share |
| `valbahman` | Bahman Leasing | IRR | share |
| `hkeshti` | Islamic Republic of Iran Shipping | IRR | share |
| `hfars` | Persian Gulf International Transport | IRR | share |
| `hkhazar` | Caspian Sea Shipping | IRR | share |
| `hamrah` | Mobile Telecommunication Company of Iran | IRR | share |
| `bpas` | Pasargad Insurance | IRR | share |
| `vaafari` | Karafarin Insurance | IRR | share |
| `kala` | Iran Mercantile Exchange | IRR | share |
| `lotus` | Lotus Parsian Investment Bank | IRR | share |
| `spahran` | Sepehr Tehran Construction | IRR | share |
| `samid` | Omid Development and Construction | IRR | share |
| `khbazres` | Iran Engineering Inspection | IRR | share |
| `system` | Hamkaran System | IRR | share |
| `ranfor` | Informatics Services | IRR | share |
| `asiatech` | Asiatech Data Transmission | IRR | share |
| `hiweb` | HiWEB | IRR | share |
| `fakoor` | Fakoor Sanat Tehran | IRR | share |
| `vhonar` | Iran Art Development Group | IRR | share |
| `persepolis` | Persepolis | IRR | share |
| `esteghlal` | Esteghlal | IRR | share |

Stock rows after the original liquid names are the two largest ordinary shares in each active TSE industry group, ranked by closing price times shares outstanding. Groups with one listed share contribute that share. The original liquid names remain in the catalog.

`price` is the market price after the service applies the source decimal scale. For example gold ounce `3725.94` means `3725.94` USD. Stock prices are last-trade rials per share. Clients do not divide the value.

Dorj reads two feeds from this service:

- silver ounce: `GET /api/v1/feeds/silver_ounce` → USD per troy ounce
- free-market dollar: `GET /api/v1/feeds/usd` → rial per USD

Each feed returns `{"value":"43.78","observed_at":"..."}`. Send the same API key in `X-API-Key`.

`freshness` is always explicit:

- `fresh`: updated within `CACHE_TTL`
- `stale`: last successful quote is older than TTL, returned only with `freshness=stale`
- `unavailable`: no usable quote

Stale quotes are never labeled fresh.

## Architecture

Modular monolith:

- `internal/domain`: assets, prices, freshness
- `internal/provider`: provider interface and multi-provider router
- `internal/provider/tgju`: TGJU HTTP client and HTML parser
- `internal/provider/tsetmc`: TSETMC market-watch JSON client
- `internal/registry`: asset catalog
- `internal/cache`: in-memory TTL cache
- `internal/application`: fetch, cache, batch, stale handling
- `internal/transport/http`: REST API
- `internal/config`, `internal/observability`

A new provider can be added by implementing `provider.Provider` and registering source IDs. Public API symbols stay unchanged. The router sends each asset to the provider named in its source IDs, so TGJU quotes and TSETMC stock quotes share the same cache and REST API.

TGJU parsing uses the live profile markup:

- price: `.stocks-header [data-col="info.last_trade.PDrCotVal"]`
- currency / unit: profile header values
- source time: `زمان ثبت آخرین نرخ`

The TSE index is sourced from `gc30`. The older `bourse` profile is not used because it is stale.

TSETMC stock prices come from one market-watch request:

- `GET https://cdn.tsetmc.com/api/ClosingPrice/GetMarketWatch`
- last trade `pdv`, falling back to closing price `pcl`
- ticker match is independent of Arabic/Persian `ي/ی` and `ك/ک`

This is the same TSETMC JSON surface used by libraries such as finpy-tse. The Go service does not embed Python.

## Run

```bash
make run
```

The only runtime secret is `API_KEYS`. These settings are built into the service:

```bash
HTTP_ADDR=:8080
REQUIRE_API_KEY=true
REFRESH_INTERVAL=5m
REFRESH_TIMEOUT=3m
CACHE_TTL=6m
CACHE_MAX_STALE=1h
LOG_LEVEL=info
TGJU_TIMEOUT=20s
TGJU_MIN_INTERVAL=250ms
TSETMC_TIMEOUT=20s
TSETMC_MIN_INTERVAL=250ms
```

Prices are fetched in the background at startup and then every 5 minutes. API requests read that cache. A quote stays `fresh` for 6 minutes. If a provider fails, the last quote is returned as `stale` for up to 1 hour.

`API_KEYS` accepts a comma-separated list. The process exits if no key is configured.

Local run:

```bash
cp .env.example .env
# put a real key in API_KEYS
make run
```

`make run` reads `.env` from the current directory. A process environment variable still wins over the file, so Docker and Swarm keep using injected `API_KEYS`.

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
curl -s -H "X-API-Key: secret-one" http://localhost:8080/api/v1/prices/khodro
curl -s -H "X-API-Key: secret-one" "http://localhost:8080/api/v1/prices?category=stock"
curl -s -H "X-API-Key: secret-one" http://localhost:8080/api/v1/feeds/foolad
curl -s -H "X-API-Key: $API_KEY" https://price.aventco.ir/api/v1/prices/usd
```

OpenAPI: [`api/openapi.yaml`](api/openapi.yaml)

Go client example: [`examples/client/main.go`](examples/client/main.go)

## Tests

Tests use HTML/JSON fixtures and `httptest`. They do not call live TGJU or TSETMC.

```bash
make fmt
make vet
make test
```

## Docker

```bash
export API_KEYS="$(openssl rand -hex 32)"
make docker-build
make docker-run
```

## Swarm

The service joins the existing `traefik-net` and is published by the Traefik already on the Swarm. Public URL: `https://price.aventco.ir`.

Point DNS for `price.aventco.ir` at the same Swarm manager used by the other `aventco` services.

GitLab deploys the stack the same way as `avent_ui` and `avent_api`:

- `main` builds `avent_price` and deploys service `avent_price` on `price.aventco.ir`
- `dev` builds `avent_dev_price` and deploys service `avent_dev_price` on `dev-price.aventco.ir`

GitLab only needs `API_KEYS` in `ENV_FILE`. The other runtime settings are already in the image and compose file.

GitHub Actions in [`.github/workflows/swarm.yml`](.github/workflows/swarm.yml) creates `avent_price` on the first run and updates that service afterwards.

Set these GitHub repository variables, using the same Swarm values as the other Avent services:

| Name | Value |
|---|---|
| `DOCKER_REGISTRY_USER` | registry username |
| `DOCKER_REGISTRY_PASSWORD` | registry password, or store this as a secret |
| `SWARM_HOST` | `62.60.194.237` |
| `SWARM_USER` | `root` |
| `SWARM_PORT` | `3369` |

Set these GitHub secrets:

| Name | Value |
|---|---|
| `SWARM_SSH_KEY` | private key that can SSH to the Swarm manager |
| `API_KEYS` | the key clients send in `X-API-Key` |

Generate the API key with `openssl rand -hex 32`. Put these on the repository itself, under Settings → Secrets and variables → Actions. A GitHub Environment is not required.

Compose: [`docker-compose.yml`](docker-compose.yml). One replica fetches every price every 5 minutes. Clients call the API with that key:

```bash
curl -s -H "X-API-Key: $API_KEYS" https://price.aventco.ir/api/v1/prices/usd
curl -s -H "X-API-Key: $API_KEYS" https://price.aventco.ir/api/v1/feeds/silver_ounce
curl -s -H "X-API-Key: $API_KEYS" https://price.aventco.ir/api/v1/feeds/usd
```

## Operations

- `/health` liveness
- `/ready` readiness
- `/metrics` Prometheus metrics for provider requests, duration, failures, cache hits/misses, last refresh, and API traffic
- graceful shutdown on SIGINT/SIGTERM
- outbound timeout, bounded retries, and a minimum interval between TGJU requests
- inbound rate limiting, request size limits, and safe error bodies
