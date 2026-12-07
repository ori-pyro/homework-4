package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ori-pyro/homework-4/internal/adapters/inbound"
	"github.com/ori-pyro/homework-4/internal/adapters/outbound"
	"github.com/ori-pyro/homework-4/internal/application"
	"github.com/ori-pyro/homework-4/internal/domain"
)

func TestPostSMS(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		parserError error
		status      int
		want        map[string]string
	}{
		{
			name:   "parsed",
			body:   `{"id":"sms-42","text":"Заблокируйте карту 0007"}`,
			status: http.StatusOK,
			want:   map[string]string{"status": "parsed", "operation": "block", "last4": "0007"},
		},
		{
			name:   "manual review",
			body:   `{"id":"sms-42","text":"Заблокируйте карту"}`,
			status: http.StatusOK,
			want:   map[string]string{"status": "manual_review", "reason": "Не указан номер карты"},
		},
		{
			name:   "malformed JSON",
			body:   `{"id":`,
			status: http.StatusBadRequest,
			want:   map[string]string{"error": "Некорректный JSON"},
		},
		{
			name:   "two JSON objects",
			body:   `{"id":"sms-42","text":"Заблокируйте карту 1234"} {}`,
			status: http.StatusBadRequest,
			want:   map[string]string{"error": "Некорректный JSON"},
		},
		{
			name:   "text is a number",
			body:   `{"id":"sms-42","text":1234}`,
			status: http.StatusBadRequest,
			want:   map[string]string{"error": "Некорректный JSON"},
		},
		{
			name:   "missing ID",
			body:   `{"text":"Заблокируйте карту 1234"}`,
			status: http.StatusBadRequest,
			want:   map[string]string{"error": "Поле id обязательно"},
		},
		{
			name:   "blank text",
			body:   `{"id":"sms-42","text":" \t"}`,
			status: http.StatusBadRequest,
			want:   map[string]string{"error": "Поле text должно содержать текст SMS"},
		},
		{
			name:   "text over 1000 characters",
			body:   `{"id":"sms-42","text":"` + strings.Repeat("я", 1001) + `"}`,
			status: http.StatusBadRequest,
			want:   map[string]string{"error": "Поле text должно содержать не более 1000 символов"},
		},
		{
			name:   "body over 1 MiB",
			body:   strings.Repeat(" ", 1<<20) + `{"id":"sms-42","text":"Заблокируйте карту 1234"}`,
			status: http.StatusBadRequest,
			want:   map[string]string{"error": "Некорректный JSON"},
		},
		{
			name:        "internal error",
			body:        `{"id":"sms-42","text":"Заблокируйте карту 1234"}`,
			parserError: errors.New("internal parser details"),
			status:      http.StatusInternalServerError,
			want:        map[string]string{"error": "Не удалось обработать SMS"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			metrics := &outbound.Metrics{}
			parse := outbound.ParseByRules
			if test.parserError != nil {
				parse = func(string) (domain.Result, error) {
					return domain.Result{}, test.parserError
				}
			}
			parseSMS := application.NewParseSMS(parse, &recordingJournal{}, metrics)
			handler := inbound.NewHTTPHandler(parseSMS.Execute, metrics)
			request := httptest.NewRequest(http.MethodPost, "/sms/parse", strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.status {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, test.status, response.Body)
			}
			if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", contentType)
			}
			var body map[string]string
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid response JSON: %v", err)
			}
			if !maps.Equal(body, test.want) {
				t.Errorf("response JSON = %v, want %v", body, test.want)
			}
		})
	}
}

func TestHTTPMetricsWithConcurrentRequests(t *testing.T) {
	var journalOutput bytes.Buffer
	metrics := &outbound.Metrics{}
	parseSMS := application.NewParseSMS(outbound.ParseByRules, outbound.NewJournal(&journalOutput), metrics)
	handler := inbound.NewHTTPHandler(parseSMS.Execute, metrics)
	inputs := []struct {
		text   string
		status int
	}{
		{text: "Заблокируйте карту 1234", status: http.StatusOK},
		{text: "Заблокируйте карту", status: http.StatusOK},
		{text: "", status: http.StatusBadRequest},
	}

	const rounds = 12
	var workers sync.WaitGroup
	for round := 0; round < rounds; round++ {
		for index, input := range inputs {
			id := fmt.Sprintf("sms-%d-%d", round, index)
			workers.Add(1)
			go func() {
				defer workers.Done()
				body := fmt.Sprintf(`{"id":%q,"text":%q}`, id, input.text)
				request := httptest.NewRequest(http.MethodPost, "/sms/parse", strings.NewReader(body))
				response := httptest.NewRecorder()
				handler.ServeHTTP(response, request)
				if response.Code != input.status {
					t.Errorf("response for %s = %d, want %d", id, response.Code, input.status)
				}
			}()
		}
	}
	workers.Wait()

	// Проверяем дробные миллисекунды независимо от точности системных часов.
	metrics.RecordRequest(1500*time.Microsecond, false)
	wantDuration := float64(metrics.Snapshot().TotalDuration) / float64(time.Millisecond)
	wantRequests := rounds*len(inputs) + 1
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	var snapshot struct {
		Requests        int     `json:"requests"`
		Errors          int     `json:"errors"`
		ManualReviews   int     `json:"manual_reviews"`
		TotalDurationMS float64 `json:"total_duration_ms"`
	}
	if response.Code != http.StatusOK {
		t.Fatalf("GET /metrics status = %d", response.Code)
	}
	if err := json.Unmarshal(response.Body.Bytes(), &snapshot); err != nil {
		t.Fatalf("invalid metrics JSON: %v", err)
	}
	if snapshot.Requests != wantRequests || snapshot.Errors != rounds ||
		snapshot.ManualReviews != rounds || snapshot.TotalDurationMS != wantDuration {
		t.Errorf("metrics = %+v, want %d requests, %d errors, %d manual reviews and %v ms",
			snapshot, wantRequests, rounds, rounds, wantDuration)
	}

	ids := make(map[string]bool)
	counts := make(map[string]int)
	for _, line := range strings.Split(strings.TrimSpace(journalOutput.String()), "\n") {
		var entry map[string]string
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("invalid journal line: %v", err)
		}
		id := entry["id"]
		if len(entry) != 2 || id == "" || ids[id] {
			t.Errorf("unexpected journal entry %v", entry)
		}
		ids[id] = true
		counts[entry["status"]]++
	}
	if len(ids) != rounds*2 || counts["parsed"] != rounds || counts["manual_review"] != rounds {
		t.Errorf("journal recorded %d unique IDs with statuses %v", len(ids), counts)
	}
}
