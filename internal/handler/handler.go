package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/inqast/metrics-demo/internal/cache"
	"github.com/inqast/metrics-demo/internal/domain"
)

type (
	analytics interface {
		SendMetric(metric domain.Metric)
		GetStats() domain.Stats
		GetWindowSize() int
		GetStartTime() time.Time
	}
	Handler struct {
		cache     *cache.RedisCache
		analytics analytics
	}
)

type MetricData struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
	Memory    float64 `json:"memory,omitempty"`
	Latency   float64 `json:"latency,omitempty"`
}

type AnalyticsResponse struct {
	RollingAverage float64   `json:"rolling_average"`
	ZScore         float64   `json:"z_score"`
	IsAnomaly      bool      `json:"is_anomaly"`
	TotalMetrics   int64     `json:"total_metrics"`
	AnomaliesCount int64     `json:"anomalies_count"`
	Timestamp      time.Time `json:"timestamp"`
	WindowSize     int       `json:"window_size"`
}

type StatsResponse struct {
	TotalRequests  int64     `json:"total_requests"`
	TotalAnomalies int64     `json:"total_anomalies"`
	RollingAverage float64   `json:"rolling_average"`
	Uptime         string    `json:"uptime"`
	Timestamp      time.Time `json:"timestamp"`
}

func NewHandler(cache *cache.RedisCache, analytics analytics) *Handler {
	return &Handler{
		cache:     cache,
		analytics: analytics,
	}
}

func (h *Handler) ReceiveMetrics(w http.ResponseWriter, r *http.Request) {
	var metricData MetricData
	if err := json.NewDecoder(r.Body).Decode(&metricData); err != nil {
		http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
		return
	}

	if metricData.RPS < 0 || metricData.CPU < 0 || metricData.CPU > 100 {
		http.Error(w, "Invalid metric values", http.StatusBadRequest)
		return
	}

	if metricData.Timestamp == 0 {
		metricData.Timestamp = time.Now().Unix()
	}

	cacheKey := fmt.Sprintf("metric:%d", metricData.Timestamp)
	if err := h.cache.Set(r.Context(), cacheKey, metricData, 5*time.Minute); err != nil {
		fmt.Printf("Cache error: %v\n", err)
	}

	metric := domain.Metric{
		Timestamp: time.Unix(metricData.Timestamp, 0),
		Value:     metricData.RPS,
		CPU:       metricData.CPU,
		Metadata: map[string]interface{}{
			"memory":  metricData.Memory,
			"latency": metricData.Latency,
		},
	}

	h.analytics.SendMetric(metric)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "accepted",
		"message": "Metric received successfully",
	})
}

func (h *Handler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	var cachedResponse AnalyticsResponse
	cacheKey := "analytics:latest"

	if err := h.cache.Get(r.Context(), cacheKey, &cachedResponse); err == nil {
		if time.Since(cachedResponse.Timestamp) < 5*time.Second {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Cache", "HIT")
			json.NewEncoder(w).Encode(cachedResponse)
			return
		}
	}

	stats := h.analytics.GetStats()

	response := AnalyticsResponse{
		RollingAverage: stats.RollingAverage,
		ZScore:         stats.CurrentZScore,
		IsAnomaly:      stats.IsAnomaly,
		TotalMetrics:   stats.TotalMetrics,
		AnomaliesCount: stats.AnomaliesDetected,
		Timestamp:      time.Now(),
		WindowSize:     h.analytics.GetWindowSize(),
	}

	h.cache.Set(r.Context(), cacheKey, response, 10*time.Second)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache", "MISS")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats := h.analytics.GetStats()

	response := StatsResponse{
		TotalRequests:  stats.TotalMetrics,
		TotalAnomalies: stats.AnomaliesDetected,
		RollingAverage: stats.RollingAverage,
		Uptime:         time.Since(h.analytics.GetStartTime()).String(),
		Timestamp:      time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"service":   "metrics-demo",
	}

	if err := h.cache.Ping(r.Context()); err != nil {
		health["redis"] = "unhealthy"
		health["redis_error"] = err.Error()
	} else {
		health["redis"] = "healthy"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}
