package metrics

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const namespace = "flexikanban_chat_service"

// ServiceMetrics owns a dedicated Prometheus registry for chat-service.
type ServiceMetrics struct {
	registry *prometheus.Registry

	httpInflight         prometheus.Gauge
	httpRequestsTotal    *prometheus.CounterVec
	httpRequestDurations *prometheus.HistogramVec

	websocketConnections   *prometheus.GaugeVec
	websocketMessagesTotal *prometheus.CounterVec
	websocketEventsTotal   *prometheus.CounterVec
	tokenValidationsTotal  *prometheus.CounterVec
	safeModeRefreshTotal   *prometheus.CounterVec
}

// NewServiceMetrics creates a standalone metrics registry for chat-service.
func NewServiceMetrics() *ServiceMetrics {
	registry := prometheus.NewRegistry()
	metrics := &ServiceMetrics{
		registry: registry,
		httpInflight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "http_inflight_requests",
			Help:      "Current in-flight HTTP requests.",
		}),
		httpRequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "http_requests_total",
			Help:      "Total HTTP requests handled by chat-service.",
		}, []string{"method", "route", "status"}),
		httpRequestDurations: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "http_request_duration_seconds",
			Help:      "HTTP request duration in seconds.",
			Buckets:   prometheus.DefBuckets,
		}, []string{"method", "route", "status"}),
		websocketConnections: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "websocket_connections",
			Help:      "Current active websocket connections grouped by chat type.",
		}, []string{"chat_type"}),
		websocketMessagesTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "websocket_messages_received_total",
			Help:      "Inbound websocket message handling outcomes.",
		}, []string{"chat_type", "result"}),
		websocketEventsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "websocket_events_sent_total",
			Help:      "Outbound websocket event fan-out outcomes.",
		}, []string{"chat_type", "event_type", "result"}),
		tokenValidationsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "chat_token_validations_total",
			Help:      "Chat token validation outcomes against project-service.",
		}, []string{"result"}),
		safeModeRefreshTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "safe_mode_refresh_total",
			Help:      "Safe-mode refresh outcomes for active websocket viewers.",
		}, []string{"chat_type", "result"}),
	}
	metrics.initDashboardSeries()

	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		metrics.httpInflight,
		metrics.httpRequestsTotal,
		metrics.httpRequestDurations,
		metrics.websocketConnections,
		metrics.websocketMessagesTotal,
		metrics.websocketEventsTotal,
		metrics.tokenValidationsTotal,
		metrics.safeModeRefreshTotal,
	)

	return metrics
}

func (m *ServiceMetrics) initDashboardSeries() {
	if m == nil {
		return
	}

	chatTypes := []string{"project", "kanban", "task", "user"}
	for _, chatType := range chatTypes {
		m.websocketConnections.WithLabelValues(chatType).Set(0)
		for _, result := range []string{"validator_error", "invalid_claims", "unchanged", "notify_dropped", "changed"} {
			m.safeModeRefreshTotal.WithLabelValues(chatType, result).Add(0)
		}
		for _, result := range []string{"accepted", "rate_limited", "invalid_payload", "empty_content", "post_error"} {
			m.websocketMessagesTotal.WithLabelValues(chatType, result).Add(0)
		}
		for _, eventType := range []string{"message.created", "message.edited", "viewer.safe_mode.updated", "user.profile.updated"} {
			for _, result := range []string{"sent", "dropped"} {
				m.websocketEventsTotal.WithLabelValues(chatType, eventType, result).Add(0)
			}
		}
	}

	for _, result := range []string{
		"success",
		"validator_unavailable",
		"token_missing",
		"unauthorized",
		"forbidden",
		"not_found",
		"upstream_error",
		"invalid_scope",
		"invalid_claims",
		"chat_mismatch",
		"chat_type_mismatch",
	} {
		m.tokenValidationsTotal.WithLabelValues(result).Add(0)
	}
}

// Handler exposes the registry as a Prometheus scrape endpoint.
func (m *ServiceMetrics) Handler() http.Handler {
	if m == nil || m.registry == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
		})
	}
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

// Middleware instruments HTTP requests.
func (m *ServiceMetrics) Middleware(next http.Handler) http.Handler {
	if m == nil || next == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		m.httpInflight.Inc()
		defer m.httpInflight.Dec()

		recorder := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(recorder, r)

		method := sanitizeLabel(r.Method)
		route := normalizeRouteLabel(r)
		statusCode := recorder.Status()
		if statusCode == 0 {
			statusCode = http.StatusOK
		}
		status := strconv.Itoa(statusCode)

		m.httpRequestsTotal.WithLabelValues(method, route, status).Inc()
		m.httpRequestDurations.WithLabelValues(method, route, status).Observe(time.Since(started).Seconds())
	})
}

func (m *ServiceMetrics) IncWebsocketConnection(chatType string) {
	if m == nil {
		return
	}
	m.websocketConnections.WithLabelValues(sanitizeLabel(chatType)).Inc()
}

func (m *ServiceMetrics) DecWebsocketConnection(chatType string) {
	if m == nil {
		return
	}
	m.websocketConnections.WithLabelValues(sanitizeLabel(chatType)).Dec()
}

func (m *ServiceMetrics) ObserveWSMessage(chatType, result string) {
	if m == nil {
		return
	}
	m.websocketMessagesTotal.WithLabelValues(sanitizeLabel(chatType), sanitizeLabel(result)).Inc()
}

func (m *ServiceMetrics) ObserveWSEvent(chatType, eventType, result string) {
	if m == nil {
		return
	}
	m.websocketEventsTotal.WithLabelValues(sanitizeLabel(chatType), sanitizeLabel(eventType), sanitizeLabel(result)).Inc()
}

func (m *ServiceMetrics) ObserveTokenValidation(result string) {
	if m == nil {
		return
	}
	m.tokenValidationsTotal.WithLabelValues(sanitizeLabel(result)).Inc()
}

func (m *ServiceMetrics) ObserveSafeModeRefresh(chatType, result string) {
	if m == nil {
		return
	}
	m.safeModeRefreshTotal.WithLabelValues(sanitizeLabel(chatType), sanitizeLabel(result)).Inc()
}

func normalizeRouteLabel(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	if routeCtx := chi.RouteContext(r.Context()); routeCtx != nil {
		if pattern := strings.TrimSpace(routeCtx.RoutePattern()); pattern != "" {
			return pattern
		}
	}
	if r.URL == nil {
		return "unknown"
	}
	path := strings.TrimSpace(r.URL.Path)
	if path == "" {
		return "unknown"
	}
	return path
}

func sanitizeLabel(value string) string {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	if trimmed == "" {
		return "unknown"
	}
	replacer := strings.NewReplacer(" ", "_", "-", "_", ".", "_", "/", "_", ":", "_")
	return replacer.Replace(trimmed)
}
