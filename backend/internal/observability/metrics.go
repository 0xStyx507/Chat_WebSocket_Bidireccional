package observability

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	registry             *prometheus.Registry
	httpRequests         *prometheus.CounterVec
	httpDuration         *prometheus.HistogramVec
	websocketConnections prometheus.Gauge
	websocketMessages    *prometheus.CounterVec
	tasksEnqueued        *prometheus.CounterVec
	tasksProcessed       *prometheus.CounterVec
	tasksFailed          *prometheus.CounterVec
}

func NewMetrics() *Metrics {
	metrics := &Metrics{
		registry: prometheus.NewRegistry(),
		httpRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "relay",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total number of HTTP requests handled.",
		}, []string{"method", "route", "status"}),
		httpDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "relay",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "HTTP request duration in seconds.",
			Buckets:   prometheus.DefBuckets,
		}, []string{"method", "route"}),
		websocketConnections: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "relay",
			Subsystem: "websocket",
			Name:      "connections",
			Help:      "Current number of active WebSocket connections.",
		}),
		websocketMessages: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "relay",
			Subsystem: "websocket",
			Name:      "messages_total",
			Help:      "Total number of WebSocket messages by outcome.",
		}, []string{"outcome"}),
		tasksEnqueued: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "relay",
			Subsystem: "tasks",
			Name:      "enqueued_total",
			Help:      "Total number of background tasks enqueued.",
		}, []string{"task"}),
		tasksProcessed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "relay",
			Subsystem: "tasks",
			Name:      "processed_total",
			Help:      "Total number of background tasks processed successfully.",
		}, []string{"task"}),
		tasksFailed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "relay",
			Name:      "tasks_failed_total",
			Help:      "Total number of background tasks that failed.",
		}, []string{"task"}),
	}
	metrics.registry.MustRegister(
		metrics.httpRequests,
		metrics.httpDuration,
		metrics.websocketConnections,
		metrics.websocketMessages,
		metrics.tasksEnqueued,
		metrics.tasksProcessed,
		metrics.tasksFailed,
		collectors.NewGoCollector(),
	)
	return metrics
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(wrapped, r)

		status := wrapped.Status()
		if status == 0 {
			status = http.StatusOK
		}
		route := "unknown"
		if routeContext := chi.RouteContext(r.Context()); routeContext != nil && routeContext.RoutePattern() != "" {
			route = routeContext.RoutePattern()
		}
		m.httpRequests.WithLabelValues(r.Method, route, strconv.Itoa(status)).Inc()
		m.httpDuration.WithLabelValues(r.Method, route).Observe(time.Since(started).Seconds())
	})
}

func (m *Metrics) WebSocketConnected() {
	m.websocketConnections.Inc()
}

func (m *Metrics) WebSocketDisconnected() {
	m.websocketConnections.Dec()
}

func (m *Metrics) WebSocketMessage(outcome string) {
	m.websocketMessages.WithLabelValues(outcome).Inc()
}

func (m *Metrics) TaskEnqueued(task string) {
	m.tasksEnqueued.WithLabelValues(task).Inc()
}

func (m *Metrics) TaskProcessed(task string) {
	m.tasksProcessed.WithLabelValues(task).Inc()
}

func (m *Metrics) TaskFailed(task string) {
	m.tasksFailed.WithLabelValues(task).Inc()
}
