package monitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/ori-pyro/homework-4/internal/domain"
)

type Report struct {
	Requests        uint64  `json:"requests"`
	Errors          uint64  `json:"errors"`
	ManualReviews   uint64  `json:"manual_reviews"`
	TotalDurationMS float64 `json:"total_duration_ms"`
}

func FromSnapshot(s domain.MetricsSnapshot) Report {
	return Report{s.Requests, s.Errors, s.ManualReviews, float64(s.TotalDuration) / float64(time.Millisecond)}
}

func Publish(ctx context.Context, endpoint string, interval time.Duration, client *http.Client, snapshot func() domain.MetricsSnapshot) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := send(ctx, endpoint, client, FromSnapshot(snapshot())); err != nil {
				slog.Warn("Ошибка отправки метрик", "error", err)
			}
		}
	}
}

func send(ctx context.Context, endpoint string, client *http.Client, report Report) error {
	data, err := json.Marshal(report)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("мониторинг вернул %s", resp.Status)
	}
	return nil
}
