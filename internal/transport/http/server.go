package httptransport

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/avent/market-data/internal/application"
	"github.com/avent/market-data/internal/domain"
	"github.com/avent/market-data/internal/observability"
)

type Server struct {
	svc     *application.Service
	mw      *Middleware
	metrics *observability.Metrics
	reg     prometheus.Gatherer
	log     *slog.Logger
}

func NewServer(svc *application.Service, mw *Middleware, metrics *observability.Metrics, gatherer prometheus.Gatherer, log *slog.Logger) *Server {
	return &Server{svc: svc, mw: mw, metrics: metrics, reg: gatherer, log: log}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /ready", s.ready)
	mux.Handle("GET /metrics", s.mw.Auth(promhttp.HandlerFor(s.reg, promhttp.HandlerOpts{})))

	api := http.NewServeMux()
	api.HandleFunc("GET /api/v1/assets", s.listAssets)
	api.HandleFunc("GET /api/v1/assets/{symbol}", s.getAsset)
	api.HandleFunc("GET /api/v1/prices", s.listPrices)
	api.HandleFunc("GET /api/v1/prices/{symbol}", s.getPrice)
	api.HandleFunc("GET /api/v1/feeds/{symbol}", s.getFeed)
	api.HandleFunc("GET /api/v1/categories", s.listCategories)
	mux.Handle("/api/", s.mw.Auth(api))

	return s.mw.Wrap(mux)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	if err := s.svc.Ready(); err != nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not ready")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) listAssets(w http.ResponseWriter, r *http.Request) {
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	assets, err := s.svc.ListAssets(category)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	page, pageSize, err := parsePage(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid pagination")
		return
	}
	pageItems, meta := paginate(assets, page, pageSize)
	writeJSON(w, http.StatusOK, listResponse[domain.Asset]{Data: pageItems, Pagination: &meta})
}

func (s *Server) getAsset(w http.ResponseWriter, r *http.Request) {
	asset, err := s.svc.GetAsset(r.PathValue("symbol"))
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, itemResponse[domain.Asset]{Data: asset})
}

func (s *Server) listPrices(w http.ResponseWriter, r *http.Request) {
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	symbols := splitSymbols(r.URL.Query().Get("symbols"))
	quotes, err := s.svc.ListPrices(r.Context(), category, symbols)
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	page, pageSize, err := parsePage(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid pagination")
		return
	}
	pageItems, meta := paginate(quotes, page, pageSize)
	writeJSON(w, http.StatusOK, listResponse[domain.Quote]{Data: pageItems, Pagination: &meta})
}

func (s *Server) getPrice(w http.ResponseWriter, r *http.Request) {
	quote, err := s.svc.GetPrice(r.Context(), r.PathValue("symbol"))
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	status := http.StatusOK
	if quote.Freshness == domain.FreshnessUnavailable {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, itemResponse[domain.Quote]{Data: quote})
}

type priceFeed struct {
	Value      string    `json:"value"`
	ObservedAt time.Time `json:"observed_at"`
}

func (s *Server) getFeed(w http.ResponseWriter, r *http.Request) {
	quote, err := s.svc.GetPrice(r.Context(), r.PathValue("symbol"))
	if err != nil {
		s.writeDomainError(w, err)
		return
	}
	if quote.Price == nil || quote.Freshness == domain.FreshnessUnavailable {
		writeError(w, http.StatusServiceUnavailable, "unavailable", "no usable price is available")
		return
	}
	writeJSON(w, http.StatusOK, priceFeed{
		Value:      quote.Price.String(),
		ObservedAt: time.Now().UTC(),
	})
}

func (s *Server) listCategories(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, listResponse[domain.Category]{Data: s.svc.Categories()})
}

func (s *Server) writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrAssetNotFound):
		writeError(w, http.StatusNotFound, "not_found", "asset not found")
	case errors.Is(err, domain.ErrInvalidSymbol), errors.Is(err, domain.ErrInvalidCategory):
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid request")
	default:
		s.log.Error("request failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}

func parsePage(r *http.Request) (int, int, error) {
	page := 1
	pageSize := 50
	if v := r.URL.Query().Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return 0, 0, errInvalidPage
		}
		page = n
	}
	if v := r.URL.Query().Get("page_size"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return 0, 0, errInvalidPage
		}
		pageSize = n
	}
	return page, pageSize, nil
}

var errInvalidPage = errors.New("invalid page")

func splitSymbols(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
