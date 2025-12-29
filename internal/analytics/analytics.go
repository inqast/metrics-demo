package analytics

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/inqast/metrics-demo/internal/domain"
)

type (
	metrics interface {
		SetRollingAverage(rollingAvg float64)
		IncAnomaliesTotal()
	}

	AnalyticsService struct {
		mu             sync.RWMutex
		metricsService metrics

		windowSize    int
		anomalyZScore float64
		metricsBuffer []float64
		allMetrics    []domain.Metric
		metricsChan   chan domain.Metric

		totalMetrics     int64
		anomaliesCount   int64
		rollingAvg       float64
		currentZScore    float64
		isCurrentAnomaly bool
		startTime        time.Time
	}
)

func New(
	metricsService metrics,
	windowSize int,
	anomalyZScore float64,
) *AnalyticsService {
	return &AnalyticsService{
		windowSize:     windowSize,
		anomalyZScore:  anomalyZScore,
		metricsBuffer:  make([]float64, 0, windowSize),
		allMetrics:     make([]domain.Metric, 0),
		metricsChan:    make(chan domain.Metric, 1000),
		metricsService: metricsService,
		startTime:      time.Now(),
	}
}

func (a *AnalyticsService) Start(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case metric := <-a.metricsChan:
			a.processMetric(metric)
		}
	}
}

func (a *AnalyticsService) SendMetric(metric domain.Metric) {
	select {
	case a.metricsChan <- metric:
	default:
	}
}

func (a *AnalyticsService) processMetric(metric domain.Metric) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.metricsBuffer = append(a.metricsBuffer, metric.Value)
	a.allMetrics = append(a.allMetrics, metric)
	a.totalMetrics++

	if len(a.metricsBuffer) > a.windowSize {
		a.metricsBuffer = a.metricsBuffer[1:]
	}

	a.rollingAvg = a.calculateRollingAverage()

	a.metricsService.SetRollingAverage(a.rollingAvg)

	if len(a.metricsBuffer) >= 10 { // Минимум 10 точек для статистики
		a.currentZScore = a.calculateZScore(metric.Value)
		a.isCurrentAnomaly = math.Abs(a.currentZScore) > a.anomalyZScore

		if a.isCurrentAnomaly {
			a.anomaliesCount++
			a.metricsService.IncAnomaliesTotal()
		}
	}
}

func (a *AnalyticsService) calculateRollingAverage() float64 {
	if len(a.metricsBuffer) == 0 {
		return 0
	}

	sum := 0.0
	for _, value := range a.metricsBuffer {
		sum += value
	}
	return sum / float64(len(a.metricsBuffer))
}

func (a *AnalyticsService) calculateZScore(value float64) float64 {
	if len(a.metricsBuffer) < 2 {
		return 0
	}

	mean := a.rollingAvg

	varianceSum := 0.0
	for _, v := range a.metricsBuffer {
		diff := v - mean
		varianceSum += diff * diff
	}
	stdDev := math.Sqrt(varianceSum / float64(len(a.metricsBuffer)))

	if stdDev < 0.0001 {
		return 0
	}

	return (value - mean) / stdDev
}

func (a *AnalyticsService) GetStats() domain.Stats {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return domain.Stats{
		RollingAverage:    a.rollingAvg,
		CurrentZScore:     a.currentZScore,
		IsAnomaly:         a.isCurrentAnomaly,
		TotalMetrics:      a.totalMetrics,
		AnomaliesDetected: a.anomaliesCount,
	}
}

func (a *AnalyticsService) GetWindowSize() int {
	return a.windowSize
}

func (a *AnalyticsService) GetStartTime() time.Time {
	return a.startTime
}

func (a *AnalyticsService) PredictNext() float64 {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.rollingAvg
}

func (a *AnalyticsService) GetRecentMetrics(n int) []domain.Metric {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if len(a.allMetrics) == 0 {
		return []domain.Metric{}
	}

	start := len(a.allMetrics) - n
	if start < 0 {
		start = 0
	}

	result := make([]domain.Metric, len(a.allMetrics[start:]))
	copy(result, a.allMetrics[start:])
	return result
}
