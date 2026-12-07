package domain

import "time"

type Parser func(text string) (Result, error)

type Journal interface {
	Record(id, status string) error
}

type Metrics interface {
	RecordManualReview()
}

type MetricsSnapshot struct {
	Requests      uint64
	Errors        uint64
	ManualReviews uint64
	TotalDuration time.Duration
}
