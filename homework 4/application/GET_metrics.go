package application

import "smsparser/domain"

// GetMetrics запрашивает сводку по обработке SMS
type GetMetrics struct {
	metrics domain.Metrics
}

func NewGetMetrics(metrics domain.Metrics) GetMetrics {
	return GetMetrics{metrics: metrics}
}

func (g GetMetrics) Execute() (domain.MetricsSnapshot, error) {
	return g.metrics.Snapshot()
}
