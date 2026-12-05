package outbound

import (
	"sync"
	"time"

	"github.com/ori-pyro/homework-4/internal/domain"
)

type Metrics struct {
	mu     sync.Mutex
	values domain.MetricsSnapshot
}

func (m *Metrics) RecordManualReview() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values.ManualReviews++
}

func (m *Metrics) RecordRequest(elapsed time.Duration, failed bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values.Requests++
	if failed {
		m.values.Errors++
	}
	m.values.TotalDuration += elapsed
}

func (m *Metrics) Snapshot() domain.MetricsSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.values
}
