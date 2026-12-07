package outbound

import "smsparser/domain"

type Metrics struct {
	logs *LogStorage
}

func NewMetrics(logs *LogStorage) Metrics {
	return Metrics{logs: logs}
}

// Snapshot считает показатели по записям журнала
func (m Metrics) Snapshot() (domain.MetricsSnapshot, error) {
	var snapshot domain.MetricsSnapshot
	err := m.logs.read(func(entry domain.LogEntry) {
		snapshot.Requests++
		if entry.HTTPStatus >= 400 {
			snapshot.Errors++
		}
		if entry.Status == domain.StatusManualReview {
			snapshot.ManualReviews++
		}
		snapshot.TotalDurationMS += entry.DurationMS
	})
	if err != nil {
		return domain.MetricsSnapshot{}, err
	}
	return snapshot, nil
}
