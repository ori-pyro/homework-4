package inbound

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/ori-pyro/homework-4/internal/domain"
)

const (
	maxJSONBodyBytes     = 1 << 20
	internalErrorMessage = "Не удалось обработать SMS"
)

type HTTPMetrics interface {
	RecordRequest(elapsed time.Duration, failed bool)
	Snapshot() domain.MetricsSnapshot
}

type smsRequest struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type smsResponse struct {
	Status    string `json:"status"`
	Operation string `json:"operation,omitempty"`
	Last4     string `json:"last4,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type metricsResponse struct {
	Requests        uint64  `json:"requests"`
	Errors          uint64  `json:"errors"`
	ManualReviews   uint64  `json:"manual_reviews"`
	TotalDurationMS float64 `json:"total_duration_ms"`
}

func NewHTTPHandler(execute func(id, text string) (domain.Result, error), metrics HTTPMetrics) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /sms/parse", func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		body := http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
		status, response := parseRequest(body, execute)
		// Учитываем запрос до отправки ответа.
		metrics.RecordRequest(time.Since(started), status >= http.StatusBadRequest)
		writeJSON(w, status, response)
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		values := metrics.Snapshot()
		writeJSON(w, http.StatusOK, metricsResponse{
			Requests:        values.Requests,
			Errors:          values.Errors,
			ManualReviews:   values.ManualReviews,
			TotalDurationMS: float64(values.TotalDuration) / float64(time.Millisecond),
		})
	})
	return mux
}

func parseRequest(body io.Reader, execute func(id, text string) (domain.Result, error)) (int, any) {
	var request smsRequest
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&request); err != nil {
		return http.StatusBadRequest, errorResponse{Error: "Некорректный JSON"}
	}
	// В запросе допускается ровно один JSON-объект.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return http.StatusBadRequest, errorResponse{Error: "Некорректный JSON"}
	}

	result, err := execute(request.ID, request.Text)
	if err != nil {
		var inputError domain.InputError
		if errors.As(err, &inputError) {
			return http.StatusBadRequest, errorResponse{Error: inputError.Error()}
		}
		return http.StatusInternalServerError, errorResponse{Error: internalErrorMessage}
	}

	switch result.Status {
	case domain.StatusParsed:
		return http.StatusOK, smsResponse{Status: result.Status, Operation: result.Type, Last4: result.Last4}
	case domain.StatusManualReview:
		return http.StatusOK, smsResponse{Status: result.Status, Reason: result.Reason}
	default:
		return http.StatusInternalServerError, errorResponse{Error: internalErrorMessage}
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// Статус уже отправлен, ответ заменить нельзя.
	_ = json.NewEncoder(w).Encode(value)
}
