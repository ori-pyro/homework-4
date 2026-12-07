package tests

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/iotest"

	"smsparser/adapters/inbound"
	"smsparser/adapters/outbound"
	"smsparser/application"
	"smsparser/domain"
)

const testMaxJSONBodyBytes = 1 << 20

func openTestLogs(t *testing.T, path string) *outbound.LogStorage {
	t.Helper()
	logs, err := outbound.OpenLogStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { logs.Close() })
	return logs
}

func newTestHTTPHandler(parse domain.Parser, logs *outbound.LogStorage) http.Handler {
	return inbound.NewHTTPHandler(
		application.NewParseSMS(parse, logs),
		application.NewGetLogs(logs),
		application.NewGetMetrics(outbound.NewMetrics(logs)),
		testMaxJSONBodyBytes,
	)
}

// Проверяет коды и JSON-ответы POST при разборе и ошибках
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
			body:   strings.Repeat(" ", testMaxJSONBodyBytes) + `{"id":"sms-42","text":"Заблокируйте карту 1234"}`,
			status: http.StatusBadRequest,
			want:   map[string]string{"error": "Некорректный JSON"},
		},
		{
			name:   "internal error",
			body:   `{"id":"sms-42","text":"Заблокируйте карту 1234"}`,
			status: http.StatusInternalServerError,
			want:   map[string]string{"error": "Не удалось обработать SMS"},

			parserError: errors.New("internal parser details"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			logs := openTestLogs(t, filepath.Join(t.TempDir(), "log_storage.log"))
			parse := parseSMSForTest
			if test.parserError != nil {
				parse = func(string) (domain.Result, error) {
					return domain.Result{}, test.parserError
				}
			}
			handler := newTestHTTPHandler(parse, logs)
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

// Проверяет записи и метрики при параллельных запросах
func TestHTTPMetricsWithConcurrentRequests(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log_storage.log")
	logs := openTestLogs(t, path)
	handler := newTestHTTPHandler(parseSMSForTest, logs)
	inputs := []struct {
		text   string
		status int
	}{
		{
			text:   "Заблокируйте карту 1234",
			status: http.StatusOK,
		},
		{
			text:   "Заблокируйте карту",
			status: http.StatusOK,
		},
		{
			text:   "",
			status: http.StatusBadRequest,
		},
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

	wantRequests := rounds * len(inputs)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	var snapshot struct {
		Requests          int      `json:"requests"`
		Errors            int      `json:"errors"`
		ManualReviews     int      `json:"manual_reviews"`
		AverageResponseMS *float64 `json:"average_response_ms"`
	}
	if response.Code != http.StatusOK {
		t.Fatalf("GET /metrics status = %d", response.Code)
	}
	if err := json.Unmarshal(response.Body.Bytes(), &snapshot); err != nil {
		t.Fatalf("invalid metrics JSON: %v", err)
	}
	if snapshot.Requests != wantRequests || snapshot.Errors != rounds || snapshot.ManualReviews != rounds {
		t.Errorf("metrics = %+v, want %d requests, %d errors and %d manual reviews", snapshot, wantRequests, rounds, rounds)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]bool)
	counts := make(map[string]int)
	var totalDuration float64
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var entry domain.LogEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("invalid journal line: %v", err)
		}
		if entry.ID == "" || ids[entry.ID] || entry.Time.IsZero() || entry.DurationMS < 0 {
			t.Errorf("unexpected journal entry %v", entry)
		}
		ids[entry.ID] = true
		counts[entry.Status]++
		totalDuration += entry.DurationMS
	}
	if len(ids) != wantRequests || counts["parsed"] != rounds || counts["manual_review"] != rounds || counts[""] != rounds {
		t.Errorf("journal recorded %d unique IDs with statuses %v", len(ids), counts)
	}
	if snapshot.AverageResponseMS == nil || *snapshot.AverageResponseMS != totalDuration/float64(wantRequests) {
		t.Errorf("average response time in %s, want %v", response.Body, totalDuration/float64(wantRequests))
	}
}

// Проверяет поиск по ID и метрики после повторного открытия журнала
func TestReadLogsAndMetricsAfterReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log_storage.log")
	logs, err := outbound.OpenLogStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	handler := newTestHTTPHandler(parseSMSForTest, logs)
	for _, body := range []string{
		`{"id":"sms-42","text":"Заблокируйте карту 1234"}`,
		`{"id":"sms-42","text":"Заблокируйте карту"}`,
		`{"id":`,
	} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/sms/parse", strings.NewReader(body)))
	}
	if err := logs.Close(); err != nil {
		t.Fatal(err)
	}
	logs = openTestLogs(t, path)
	handler = newTestHTTPHandler(parseSMSForTest, logs)
	for _, test := range []struct {
		path   string
		status int
		want   string
	}{
		{
			path:   "/logs?id=sms-42",
			status: 200,
			want:   `{"id":"sms-42","status":"manual_review"}`,
		},
		{
			path:   "/logs?id=missing",
			status: 404,
			want:   `"error"`,
		},
		{
			path:   "/logs",
			status: 400,
			want:   `"error"`,
		},
		{
			path:   "/metrics",
			status: 200,
			want:   `"requests":3,"errors":1,"manual_reviews":1`,
		},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != test.status || !strings.Contains(response.Body.String(), test.want) {
			t.Errorf("GET %s = %d %s, want %d and %s", test.path, response.Code, response.Body, test.status, test.want)
		}
	}
}

// Проверяет пустые метрики и ответ 500 при недоступном журнале
func TestHTTPWithEmptyOrUnavailableLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log_storage.log")
	logs, err := outbound.OpenLogStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	handler := newTestHTTPHandler(parseSMSForTest, logs)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"average_response_ms":null`) {
		t.Errorf("empty metrics = %d %s", response.Code, response.Body)
	}
	if err := logs.Close(); err != nil {
		t.Fatal(err)
	}
	response = httptest.NewRecorder()
	body := strings.NewReader(`{"id":"sms-42","text":"Заблокируйте карту 1234"}`)
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/sms/parse", body))
	if response.Code != http.StatusInternalServerError {
		t.Errorf("POST with unavailable log = %d %s", response.Code, response.Body)
	}
}

// Проверяет отдельный ID и результат для каждой строки ввода
func TestRunConsoleProcessesLinesIndependently(t *testing.T) {
	input := strings.NewReader("Заблокируйте карту 1234\r\n \t\r\nРазблокируйте карту 5678")
	var output strings.Builder
	parseSMS := application.NewParseSMS(parseSMSForTest, nil)
	var ids []string
	err := inbound.RunConsole(input, &output, func(id, text string) (domain.Result, error) {
		ids = append(ids, id)
		return parseSMS.Execute(id, text)
	})
	if err != nil {
		t.Fatalf("RunConsole() returned an error: %v", err)
	}

	want := "{Last4:1234 Type:block Status:parsed Reason:}\n" +
		"Ошибка ввода: Поле text должно содержать текст SMS\n" +
		"{Last4:5678 Type:unblock Status:parsed Reason:}\n"
	if got := output.String(); got != want {
		t.Errorf("RunConsole() output = %q, want %q", got, want)
	}
	if len(ids) != 3 {
		t.Fatalf("RunConsole() generated %d IDs, want 3", len(ids))
	}
	seen := make(map[string]bool)
	for _, id := range ids {
		if !strings.HasPrefix(id, "console-") || seen[id] {
			t.Errorf("RunConsole() generated invalid or duplicate ID %q", id)
		}
		seen[id] = true
	}
}

// Проверяет возврат ошибки чтения без вызова парсера
func TestRunConsoleReportsReadError(t *testing.T) {
	readErr := errors.New("input unavailable")
	execute := func(_, _ string) (domain.Result, error) {
		t.Fatal("RunConsole() called the parser after a read error")
		return domain.Result{}, nil
	}
	err := inbound.RunConsole(iotest.ErrReader(readErr), io.Discard, execute)
	if !errors.Is(err, readErr) {
		t.Errorf("RunConsole() error = %v, want %v", err, readErr)
	}
}
