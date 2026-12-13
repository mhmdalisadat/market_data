package observability

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type Metrics struct {
	providerRequests *prometheus.CounterVec
	providerDuration *prometheus.HistogramVec
	providerFailures *prometheus.CounterVec
	cacheHits        prometheus.Counter
	cacheMisses      prometheus.Counter
	lastRefresh      *prometheus.GaugeVec
	apiRequests      *prometheus.CounterVec
	apiDuration      *prometheus.HistogramVec
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
	factory := promauto.With(reg)
	return &Metrics{
		providerRequests: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "marketdata_provider_requests_total",
			Help: "Provider fetch attempts.",
		}, []string{"provider", "result"}),
		providerDuration: factory.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "marketdata_provider_request_duration_seconds",
			Help:    "Provider fetch duration.",
			Buckets: prometheus.DefBuckets,
		}, []string{"provider"}),
		providerFailures: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "marketdata_provider_failures_total",
			Help: "Provider fetch failures.",
		}, []string{"provider", "symbol"}),
		cacheHits: factory.NewCounter(prometheus.CounterOpts{
			Name: "marketdata_cache_hits_total",
			Help: "Fresh cache hits.",
		}),
		cacheMisses: factory.NewCounter(prometheus.CounterOpts{
			Name: "marketdata_cache_misses_total",
			Help: "Cache misses or expired entries.",
		}),
		lastRefresh: factory.NewGaugeVec(prometheus.GaugeOpts{
			Name: "marketdata_last_successful_refresh_unixtime",
			Help: "Unix time of the last successful price refresh.",
		}, []string{"symbol"}),
		apiRequests: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "marketdata_api_requests_total",
			Help: "API requests.",
		}, []string{"method", "route", "code"}),
		apiDuration: factory.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "marketdata_api_request_duration_seconds",
			Help:    "API request duration.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "route"}),
	}
}

func (m *Metrics) ObserveProvider(provider string, d time.Duration, err error) {
	result := "ok"
	if err != nil {
		result = "error"
	}
	m.providerRequests.WithLabelValues(provider, result).Inc()
	m.providerDuration.WithLabelValues(provider).Observe(d.Seconds())
}

func (m *Metrics) IncProviderFailure(provider, symbol string) {
	m.providerFailures.WithLabelValues(provider, symbol).Inc()
}

func (m *Metrics) CacheHit()  { m.cacheHits.Inc() }
func (m *Metrics) CacheMiss() { m.cacheMisses.Inc() }

func (m *Metrics) SetLastRefresh(symbol string, t time.Time) {
	m.lastRefresh.WithLabelValues(symbol).Set(float64(t.Unix()))
}

func (m *Metrics) ObserveAPI(method, route string, code int, d time.Duration) {
	m.apiRequests.WithLabelValues(method, route, strconv.Itoa(code)).Inc()
	m.apiDuration.WithLabelValues(method, route).Observe(d.Seconds())
}
