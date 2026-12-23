# Market Data Provider

Standalone Go service that collects market prices from TGJU, TSETMC, and Yahoo Finance, normalizes them, and exposes a stable REST API for other services.

Consumers use internal symbols. They do not need TGJU URLs, HTML selectors, TSETMC instrument codes, Persian tickers, or Yahoo chart symbols.

## Market catalog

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
| `sp500` | S&P 500 (Yahoo `^GSPC`, same feed yfinance uses) | USD | point |
| `khodro` | ایران‌خودرو | IRR | share |
| `foolad` | فولاد مبارکه اصفهان | IRR | share |
| `shasta` | سرمایه‌گذاری تأمین اجتماعی | IRR | share |
| `femeli` | ملی صنایع مس ایران | IRR | share |
| `shabandar` | پالایش نفت بندرعباس | IRR | share |
| `shepna` | پالایش نفت اصفهان | IRR | share |
| `shetran` | پالایش نفت تهران | IRR | share |
| `vemellat` | بانک ملت | IRR | share |
| `vetejarat` | بانک تجارت | IRR | share |
| `vesaderat` | بانک صادرات ایران | IRR | share |
| `vapars` | بانک پارسیان | IRR | share |
| `khasapa` | سایپا | IRR | share |
| `zob` | ذوب‌آهن اصفهان | IRR | share |
| `fakhuz` | فولاد خوزستان | IRR | share |
| `fars` | صنایع پتروشیمی خلیج فارس | IRR | share |
| `rampena` | گروه مپنا | IRR | share |
| `akhaber` | مخابرات ایران | IRR | share |
| `kchad` | معدنی و صنعتی چادرملو | IRR | share |
| `sepid` | سپید ماکیان | IRR | share |
| `zkosar` | سرمایه‌گذاری کشاورزی کوثر | IRR | share |
| `ktabas` | ذغال‌سنگ نگین طبس | IRR | share |
| `kparvar` | فرآوری زغال‌سنگ پروده طبس | IRR | share |
| `shsakht` | مهندسی و ساختمان صنایع نفت | IRR | share |
| `hafari` | حفاری شمال | IRR | share |
| `tasiko` | سرمایه‌گذاری صدرتأمین | IRR | share |
| `vamaaden` | توسعه معادن و فلزات | IRR | share |
| `kansar` | معدن‌کاران نسوز | IRR | share |
| `kmaseh` | تأمین ماسه ریخته‌گری | IRR | share |
| `mohtasham` | نساجی هدیه البرز مشهد | IRR | share |
| `nakhris` | نخریسی و نساجی خسروی خراسان | IRR | share |
| `vmelli` | گروه صنعتی ملی | IRR | share |
| `chkhazar` | صنایع چوب خزر کاسپین | IRR | share |
| `chnopa` | نئوپان ۲۲ بهمن | IRR | share |
| `chap` | چاپ و بسته‌بندی آسان قزوین | IRR | share |
| `kolan` | کولان سل | IRR | share |
| `chafst` | افست | IRR | share |
| `pyazd` | لاستیک یزد | IRR | share |
| `pkavir` | کویر تایر | IRR | share |
| `ako` | تولیدی اشجع باتری | IRR | share |
| `madira` | صنایع مادیران | IRR | share |
| `farak` | ماشین‌سازی اراک | IRR | share |
| `fama` | صنعتی آما | IRR | share |
| `entekhab` | گروه انتخاب الکترونیک آرمان | IRR | share |
| `tayra` | تراکتورسازی ایران | IRR | share |
| `btrans` | ایران‌ترانسفو | IRR | share |
| `bswitch` | پارس‌سویچ | IRR | share |
| `lpars` | پارس الکتریک | IRR | share |
| `lpayam` | گسترش صنایع پیام | IRR | share |
| `neyshekar` | توسعه نیشکر و صنایع جانبی | IRR | share |
| `ghhokmat` | قند هکمتان | IRR | share |
| `vghadir` | سرمایه‌گذاری غدیر | IRR | share |
| `mobin` | مبین انرژی خلیج فارس | IRR | share |
| `bfajr` | فجر انرژی خلیج فارس | IRR | share |
| `abasia` | مهندسی توسعه آب آسیا | IRR | share |
| `ghkurosh` | صنعت غذایی کوروش | IRR | share |
| `ghbehshahr` | صنعتی بهشهر | IRR | share |
| `tipiko` | سرمایه‌گذاری دارویی تأمین | IRR | share |
| `vapakhsh` | داروپخش | IRR | share |
| `taban` | گروه پتروشیمی تابان فردا | IRR | share |
| `khsadra` | صنعتی دریایی ایران | IRR | share |
| `balas` | مهندسی ساختمان تأسیسات راه‌آهن | IRR | share |
| `bmila` | سرمایه‌گذاری میلاد پارس | IRR | share |
| `ofogh` | فروشگاه‌های زنجیره‌ای افق کوروش | IRR | share |
| `ghasem` | قاسم ایران | IRR | share |
| `ksaveh` | صنایع کاشی و سرامیک سینا | IRR | share |
| `kperspolis` | مجتمع کاشی و سنگ پرسپولیس یزد | IRR | share |
| `sita` | سرمایه‌گذاری سیمان تأمین | IRR | share |
| `sfars` | سیمان فارس و خوزستان | IRR | share |
| `kpashir` | پشم‌شیشه ایران | IRR | share |
| `khamedan` | شیشه همدان | IRR | share |
| `samga` | گروه سرمایه‌گذاری میراث فرهنگی | IRR | share |
| `goshan` | توسعه بین‌المللی پدیده شاندیز | IRR | share |
| `saba` | گروه مالی صبا تأمین | IRR | share |
| `vkharazm` | سرمایه‌گذاری خوارزمی | IRR | share |
| `vshahr` | بانک شهر | IRR | share |
| `valnovin` | لیزینگ اقتصاد نوین | IRR | share |
| `valbahman` | بهمن لیزینگ | IRR | share |
| `hkeshti` | کشتیرانی جمهوری اسلامی ایران | IRR | share |
| `hfars` | حمل‌ونقل بین‌المللی خلیج فارس | IRR | share |
| `hkhazar` | کشتیرانی دریای خزر | IRR | share |
| `hamrah` | شرکت ارتباطات سیار ایران | IRR | share |
| `bpas` | بیمه پاسارگاد | IRR | share |
| `vaafari` | بیمه کارآفرین | IRR | share |
| `kala` | بورس کالای ایران | IRR | share |
| `lotus` | تأمین سرمایه لوتوس پارسیان | IRR | share |
| `spahran` | توسعه ساختمان سپهر تهران | IRR | share |
| `samid` | توسعه و عمران امید | IRR | share |
| `khbazres` | بازرسی مهندسی و صنعتی ایران | IRR | share |
| `system` | همکاران سیستم | IRR | share |
| `ranfor` | خدمات انفورماتیک | IRR | share |
| `asiatech` | انتقال داده‌های آسیاتک | IRR | share |
| `hiweb` | داده‌گستر عصر نوین (های‌وب) | IRR | share |
| `fakoor` | مهندسی فکور صنعت تهران | IRR | share |
| `vhonar` | گروه توسعه هنر ایران | IRR | share |
| `persepolis` | پرسپولیس | IRR | share |
| `esteghlal` | استقلال | IRR | share |

The stock catalog also includes 149 requested Iranian tickers from TSETMC and 71 US tickers from Yahoo Finance. See [the Iranian catalog](internal/registry/stocks_iran.go) and [the US catalog](internal/registry/stocks_us.go) for the symbols and sector slugs. The assets and prices endpoints expose `market` (`ir` or `us`), `ticker` (exchange display symbol), and `sector` where a sector is assigned. Both markets use `category=stock`.

Use the asset's `symbol` for quote, feed, or history requests. For example, `GET /api/v1/prices/nvda` returns the NVIDIA price in USD per share. Berkshire Hathaway Class B uses `brk.b` in this API and `BRK-B` on Yahoo Finance.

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
- `internal/provider/yahoo`: Yahoo Finance chart JSON client (same upstream yfinance uses for `^GSPC`)
- `internal/registry`: asset catalog
- `internal/cache`: in-memory TTL cache
- `internal/application`: fetch, cache, batch, stale handling
- `internal/transport/http`: REST API
- `internal/config`, `internal/observability`

A new provider can be added by implementing `provider.Provider` and registering source IDs. Public API symbols stay unchanged. The router sends each asset to the provider named in its source IDs, so TGJU, TSETMC, and Yahoo quotes share the same cache and REST API.

TGJU parsing uses the live profile markup:

- price: `.stocks-header [data-col="info.last_trade.PDrCotVal"]`
- currency / unit: profile header values
- source time: `زمان ثبت آخرین نرخ`

The TSE index is sourced from `gc30`. The older `bourse` profile is not used because it is stale.

TSETMC stock prices use the market-watch request first. For symbols missing from that snapshot, the service searches for the instrument and checks its individual closing-price feed.

- `GET https://cdn.tsetmc.com/api/ClosingPrice/GetMarketWatch`
- last trade `pdv`, falling back to closing price `pcl`
- ticker match is independent of Arabic/Persian `ي/ی` and `ك/ک`

Stock daily history uses `GetClosingPriceDailyList`. The published `close` is **adjusted closing** (قیمت پایانی تعدیل‌شده), matching finpy-tse `Adj Final`: each bar’s OHLC is scaled by the reverse cumulative product of `next.priceYesterday / today.pClosing`. The latest day stays at the raw closing level. Live quotes stay unadjusted last trade.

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
