package inbound

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"smsparser/application"
	"smsparser/domain"
)

const internalErrorMessage = "Не удалось обработать SMS"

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

type logResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type metricsResponse struct {
	Requests          uint64   `json:"requests"`
	Errors            uint64   `json:"errors"`
	ManualReviews     uint64   `json:"manual_reviews"`
	AverageResponseMS *float64 `json:"average_response_ms"`
}

// NewHTTPHandler связывает три маршрута со сценариями
func NewHTTPHandler(parseSMS application.ParseSMS, getLogs application.GetLogs, getMetrics application.GetMetrics, maxJSONBodyBytes int64) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /sms/parse", func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		body := http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
		id, status, response := parseRequest(body, parseSMS.Execute)
		entry := domain.LogEntry{
			Time:       started.UTC(),
			ID:         id,
			HTTPStatus: status,
			DurationMS: float64(time.Since(started)) / float64(time.Millisecond),
		}
		if parsed, ok := response.(smsResponse); ok {
			entry.Status = parsed.Status
		}
		// Отправляем результат разбора после записи в журнал
		if err := parseSMS.Record(entry); err != nil {
			slog.Error("Ошибка записи журнала", "error", err)
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: internalErrorMessage})
			return
		}
		writeJSON(w, status, response)
	})
	mux.HandleFunc("GET /logs", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "Укажите id сообщения"})
			return
		}
		status, found, err := getLogs.Execute(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "Не удалось прочитать журнал"})
			return
		}
		if !found {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "Запись не найдена"})
			return
		}
		writeJSON(w, http.StatusOK, logResponse{ID: id, Status: status})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		snapshot, err := getMetrics.Execute()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "Не удалось прочитать журнал"})
			return
		}
		response := metricsResponse{
			Requests:      snapshot.Requests,
			Errors:        snapshot.Errors,
			ManualReviews: snapshot.ManualReviews,
		}
		if snapshot.Requests > 0 {
			average := snapshot.TotalDurationMS / float64(snapshot.Requests)
			response.AverageResponseMS = &average
		}
		writeJSON(w, http.StatusOK, response)
	})
	return mux
}

func parseRequest(body io.Reader, execute func(id, text string) (domain.Result, error)) (string, int, any) {
	var request smsRequest
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&request); err != nil {
		return "", http.StatusBadRequest, errorResponse{Error: "Некорректный JSON"}
	}
	// Допускаем один JSON-объект в теле запроса
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return "", http.StatusBadRequest, errorResponse{Error: "Некорректный JSON"}
	}

	result, err := execute(request.ID, request.Text)
	if err != nil {
		var inputError domain.InputError
		if errors.As(err, &inputError) {
			return request.ID, http.StatusBadRequest, errorResponse{Error: inputError.Error()}
		}
		return request.ID, http.StatusInternalServerError, errorResponse{Error: internalErrorMessage}
	}

	switch result.Status {
	case domain.StatusParsed:
		return request.ID, http.StatusOK, smsResponse{Status: result.Status, Operation: result.Type, Last4: result.Last4}
	case domain.StatusManualReview:
		return request.ID, http.StatusOK, smsResponse{Status: result.Status, Reason: result.Reason}
	default:
		return request.ID, http.StatusInternalServerError, errorResponse{Error: internalErrorMessage}
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Warn("Ошибка отправки HTTP-ответа", "error", err)
	}
}
