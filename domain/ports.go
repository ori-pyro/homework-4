package domain

import "time"

const (
	StatusParsed       = "parsed"
	StatusManualReview = "manual_review"
)

// Parser задаёт сигнатуру функции разбора SMS
type Parser func(text string) (Result, error)

// Result содержит операцию и цифры карты либо причину ручного разбора
type Result struct {
	Last4  string
	Type   string
	Status string
	Reason string
}

// InputError обозначает ошибку во входных данных
type InputError string

func (err InputError) Error() string {
	return string(err)
}

// LogEntry содержит технические данные одного запроса разбора
type LogEntry struct {
	Time       time.Time `json:"time"`
	ID         string    `json:"id,omitempty"`
	Status     string    `json:"status,omitempty"`
	HTTPStatus int       `json:"http_status"`
	DurationMS float64   `json:"duration_ms"`
}

// LogStorage сохраняет записи и ищет статус разбора по ID
type LogStorage interface {
	Record(entry LogEntry) error
	FindStatus(id string) (string, bool, error)
}

// Metrics возвращает сводку по обработке SMS
type Metrics interface {
	Snapshot() (MetricsSnapshot, error)
}

type MetricsSnapshot struct {
	Requests        uint64
	Errors          uint64
	ManualReviews   uint64
	TotalDurationMS float64
}
