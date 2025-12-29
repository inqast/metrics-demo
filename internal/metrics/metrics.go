package metrics

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type service struct {
	requestsTotal     *prometheus.CounterVec
	requestDuration   *prometheus.HistogramVec
	anomaliesTotal    prometheus.Counter
	rollingAverage    prometheus.Gauge
	activeConnections prometheus.Gauge
}

func New() *service {
	return &service{
		requestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "endpoint", "status"},
		),
		requestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "HTTP request latencies in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "endpoint"},
		),
		anomaliesTotal: prometheus.NewCounter(
			prometheus.CounterOpts{
				Name: "anomalies_detected_total",
				Help: "Total number of anomalies detected",
			},
		),
		rollingAverage: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "metrics_rolling_average",
				Help: "Current rolling average of RPS metrics",
			},
		),
		activeConnections: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "active_connections",
				Help: "Number of active HTTP connections",
			},
		),
	}
}

func (s *service) Register() {
	prometheus.MustRegister(s.requestsTotal)
	prometheus.MustRegister(s.requestDuration)
	prometheus.MustRegister(s.anomaliesTotal)
	prometheus.MustRegister(s.rollingAverage)
	prometheus.MustRegister(s.activeConnections)
}

func (s *service) SetRollingAverage(rollingAvg float64) {
	s.rollingAverage.Set(rollingAvg)
}

func (s *service) IncAnomaliesTotal() {
	s.anomaliesTotal.Inc()
}

func (s *service) IncActiveConnections() {
	s.activeConnections.Inc()
}

func (s *service) DecActiveConnections() {
	s.activeConnections.Dec()
}

func (s *service) ObserveRequestDuration(method string, url string, duration time.Duration) {
	s.requestDuration.WithLabelValues(method, url).Observe(duration.Seconds())
}

func (s *service) IncRequestsTotal(method string, url string, statusCode int) {
	s.requestsTotal.WithLabelValues(method, url, strconv.Itoa(statusCode)).Inc()
}
