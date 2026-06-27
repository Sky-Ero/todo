package metrics

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

var (
	httpRequests = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests by service, method, route and status.",
		},
		[]string{"service", "method", "route", "status"},
	)
	httpDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency by service, method and route.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "method", "route"},
	)

	grpcRequests = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_requests_total",
			Help: "Total gRPC requests by service, method and code.",
		},
		[]string{"service", "method", "code"},
	)
	grpcDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_request_duration_seconds",
			Help:    "gRPC request latency by service and method.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "method"},
	)

	cacheRequests = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_requests_total",
			Help: "Cache lookups by cache name and result (hit/miss).",
		},
		[]string{"cache", "result"},
	)

	watcherTickDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "deadline_watcher_tick_duration_seconds",
			Help:    "Duration of a single deadline watcher scan tick.",
			Buckets: prometheus.DefBuckets,
		},
	)
	watcherTasksProcessed = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "deadline_watcher_tasks_processed_total",
			Help: "Total tasks found within their deadline window by the watcher.",
		},
	)
	watcherEventsPublished = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "deadline_watcher_events_published_total",
			Help: "Deadline events published to NATS by result (ok/error).",
		},
		[]string{"result"},
	)

	natsConsumed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nats_messages_consumed_total",
			Help: "Messages consumed from NATS by result (ok/error).",
		},
		[]string{"status"},
	)
	natsProcessingLag = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "nats_processing_lag_seconds",
			Help:    "Lag between an event's timestamp and the moment it was consumed.",
			Buckets: prometheus.DefBuckets,
		},
	)

	telegramSent = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "telegram_messages_sent_total",
			Help: "Telegram notifications sent by result (ok/error).",
		},
		[]string{"result"},
	)
)

func Handler() http.Handler { return promhttp.Handler() }

func HTTPMiddleware(service string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			start := time.Now()

			next.ServeHTTP(rec, r)

			route := chi.RouteContext(r.Context()).RoutePattern()
			if route == "" {
				route = "unmatched"
			}
			httpRequests.WithLabelValues(service, r.Method, route, strconv.Itoa(rec.status)).Inc()
			httpDuration.WithLabelValues(service, r.Method, route).Observe(time.Since(start).Seconds())
		})
	}
}

func GRPCUnaryInterceptor(service string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		grpcRequests.WithLabelValues(service, info.FullMethod, status.Code(err).String()).Inc()
		grpcDuration.WithLabelValues(service, info.FullMethod).Observe(time.Since(start).Seconds())
		return resp, err
	}
}

func CacheHit(cache string)  { cacheRequests.WithLabelValues(cache, "hit").Inc() }
func CacheMiss(cache string) { cacheRequests.WithLabelValues(cache, "miss").Inc() }

func WatcherTick(d time.Duration) { watcherTickDuration.Observe(d.Seconds()) }
func WatcherTasksProcessed(n int) { watcherTasksProcessed.Add(float64(n)) }
func WatcherEventPublished(err error) {
	watcherEventsPublished.WithLabelValues(result(err)).Inc()
}

func NATSConsumed(err error)            { natsConsumed.WithLabelValues(result(err)).Inc() }
func NATSProcessingLag(d time.Duration) { natsProcessingLag.Observe(d.Seconds()) }

func TelegramSent(err error) { telegramSent.WithLabelValues(result(err)).Inc() }

func result(err error) string {
	if err != nil {
		return "error"
	}
	return "ok"
}

// RegisterDBPool exposes pgx pool stats as gauges scraped live via Stat().
func RegisterDBPool(service string, pool *pgxpool.Pool) {
	labels := prometheus.Labels{"service": service}
	promauto.NewGaugeFunc(prometheus.GaugeOpts{
		Name:        "pgx_pool_total_conns",
		Help:        "Total connections currently in the pgx pool.",
		ConstLabels: labels,
	}, func() float64 { return float64(pool.Stat().TotalConns()) })
	promauto.NewGaugeFunc(prometheus.GaugeOpts{
		Name:        "pgx_pool_acquired_conns",
		Help:        "Connections currently in use.",
		ConstLabels: labels,
	}, func() float64 { return float64(pool.Stat().AcquiredConns()) })
	promauto.NewGaugeFunc(prometheus.GaugeOpts{
		Name:        "pgx_pool_idle_conns",
		Help:        "Idle connections in the pgx pool.",
		ConstLabels: labels,
	}, func() float64 { return float64(pool.Stat().IdleConns()) })
	promauto.NewGaugeFunc(prometheus.GaugeOpts{
		Name:        "pgx_pool_max_conns",
		Help:        "Configured maximum connections for the pgx pool.",
		ConstLabels: labels,
	}, func() float64 { return float64(pool.Stat().MaxConns()) })
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusRecorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }
