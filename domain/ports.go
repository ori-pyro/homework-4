package domain

import "time"

const (
	StatusParsed       = "parsed"
	StatusManualReview = "manual_review"
)

type Parser func(text string) (Result, error)

type Result struct {
	Last4  string
	Type   string
	Status string
	Reason string
}

type InputError string

func (err InputError) Error() string {
	return string(err)
}

type LogEntry struct {
	Time       time.Time `json:"time"`
	ID         string    `json:"id,omitempty"`
	Status     string    `json:"status,omitempty"`
	HTTPStatus int       `json:"http_status"`
	DurationMS float64   `json:"duration_ms"`
}

type LogStorage interface {
	Record(entry LogEntry) error
	FindStatus(id string) (string, bool, error)
}

type Metrics interface {
	Snapshot() (MetricsSnapshot, error)
}

type MetricsSnapshot struct {
	Requests        uint64
	Errors          uint64
	ManualReviews   uint64
	TotalDurationMS float64
}
