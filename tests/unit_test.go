package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"smsparser/adapters/outbound"
	"smsparser/application"
	"smsparser/domain"
)

const testMaxSMSTextLength = 1000

var parseSMSForTest = outbound.NewParser(testMaxSMSTextLength)

// Проверяет распознавание номера карты и причины ручного разбора
func TestParseCardNumber(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		operation string
		last4     string
		status    string
		reason    string
	}{
		{
			name:      "four digits by card label",
			text:      "Заблокируйте карту 1234",
			operation: "block",
			last4:     "1234",
			status:    "parsed",
		},
		{
			name:      "full card number",
			text:      "Разблокируйте карту 1111222233335678",
			operation: "unblock",
			last4:     "5678",
			status:    "parsed",
		},
		{
			name:      "unrelated case code",
			text:      "Заблокируйте карту, код заявки 1234",
			operation: "block",
			status:    "manual_review",
			reason:    "Не указан номер карты",
		},
		{
			name:      "two card alternatives",
			text:      "Заблокируйте карту 1234 или 5678",
			operation: "block",
			status:    "manual_review",
			reason:    "Указано несколько возможных карт",
		},
		{
			name:      "leading zeroes in masked suffix",
			text:      "Заблокируйте карту: ****0007",
			operation: "block",
			last4:     "0007",
			status:    "parsed",
		},
		{
			name:      "phone number without a card",
			text:      "Заблокируйте карту, мой телефон +79161234567",
			operation: "block",
			status:    "manual_review",
			reason:    "Не указан номер карты",
		},
		{
			name:      "seventeen digits are not a card",
			text:      "Заблокируйте карту 11112222333356789",
			operation: "block",
			status:    "manual_review",
			reason:    "Не указан номер карты",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseSMSForTest(test.text)
			if err != nil {
				t.Fatalf("parseSMSForTest() returned an error: %v", err)
			}
			if got.Type != test.operation || got.Last4 != test.last4 || got.Status != test.status || got.Reason != test.reason {
				t.Errorf("parseSMSForTest() = {type: %q, last4: %q, status: %q, reason: %q}, want {%q, %q, %q, %q}",
					got.Type, got.Last4, got.Status, got.Reason, test.operation, test.last4, test.status, test.reason)
			}
		})
	}
}

// Проверяет ручной разбор при двух операциях в одной SMS
func TestParseConflictingOperations(t *testing.T) {
	for _, text := range []string{
		"Заблокируйте или разблокируйте карту 1234",
		"Разблокируйте или заблокируйте карту 1234",
	} {
		t.Run(text, func(t *testing.T) {
			want := domain.Result{Status: "manual_review", Reason: "Указаны блокировка и разблокировка"}
			got, err := parseSMSForTest(text)
			if err != nil || got != want {
				t.Fatalf("parseSMSForTest() = (%+v, %v), want (%+v, nil)", got, err, want)
			}
		})
	}
}

// Проверяет пустой текст и границу длины SMS
func TestParseValidatesText(t *testing.T) {
	const prefix = "Заблокируйте карту 1234 "
	atLimit := prefix + strings.Repeat("я", testMaxSMSTextLength-len([]rune(prefix)))

	tests := []struct {
		name      string
		text      string
		wantError string
	}{
		{
			name:      "empty",
			text:      "",
			wantError: "Поле text должно содержать текст SMS",
		},
		{
			name:      "whitespace",
			text:      " \t\u00a0",
			wantError: "Поле text должно содержать текст SMS",
		},
		{
			name:      "1000 characters",
			text:      atLimit,
			wantError: "",
		},
		{
			name:      "1001 characters",
			text:      atLimit + "я",
			wantError: "Поле text должно содержать не более 1000 символов",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseSMSForTest(test.text)
			if test.wantError != "" {
				if err == nil || err.Error() != test.wantError || got != (domain.Result{}) {
					t.Fatalf("parseSMSForTest() = (%+v, %v), want an empty result and error %q", got, err, test.wantError)
				}
				return
			}
			if err != nil || got.Status != "parsed" || got.Last4 != "1234" {
				t.Fatalf("parseSMSForTest() = (%+v, %v), want a parsed SMS with last4 1234", got, err)
			}
		})
	}
}

// Проверяет валидацию ID, вызов парсера и результат сценария
func TestParseSMSExecute(t *testing.T) {
	tests := []struct {
		name            string
		id              string
		text            string
		wantResult      domain.Result
		wantError       string
		wantParserCalls int
	}{
		{
			name:            "parsed",
			id:              "sms-42",
			text:            "Заблокируйте карту 1234",
			wantResult:      domain.Result{Type: "block", Last4: "1234", Status: domain.StatusParsed},
			wantParserCalls: 1,
		},
		{
			name:            "manual review",
			id:              "sms-42",
			text:            "Заблокируйте карту",
			wantResult:      domain.Result{Type: "block", Status: domain.StatusManualReview, Reason: "Не указан номер карты"},
			wantParserCalls: 1,
		},
		{
			name:            "invalid text",
			id:              "sms-42",
			text:            " ",
			wantError:       "Поле text должно содержать текст SMS",
			wantParserCalls: 1,
		},
		{
			name:            "missing ID",
			text:            "Заблокируйте карту 1234",
			wantError:       "Поле id обязательно",
			wantParserCalls: 0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parserCalls := 0
			parse := func(text string) (domain.Result, error) {
				parserCalls++
				if text != test.text {
					t.Fatalf("parser text = %q, want %q", text, test.text)
				}
				return parseSMSForTest(text)
			}
			parseSMS := application.NewParseSMS(parse, nil)
			result, err := parseSMS.Execute(test.id, test.text)
			gotError := ""
			if err != nil {
				gotError = err.Error()
			}
			if result != test.wantResult || gotError != test.wantError {
				t.Errorf("Execute() = (%+v, %q), want (%+v, %q)", result, gotError, test.wantResult, test.wantError)
			}
			if parserCalls != test.wantParserCalls {
				t.Errorf("parser called %d times, want %d", parserCalls, test.wantParserCalls)
			}
		})
	}
}

// Проверяет состав и значения технических полей журнала
func TestLogStorageWritesOnlyTechnicalFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log_storage.log")
	logs, err := outbound.OpenLogStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()

	entry := domain.LogEntry{
		Time:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		ID:         "sms-42",
		Status:     domain.StatusParsed,
		HTTPStatus: 200,
		DurationMS: 1.5,
	}
	if err := logs.Record(entry); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != 5 || fields["id"] != entry.ID || fields["status"] != entry.Status ||
		fields["time"] != entry.Time.Format(time.RFC3339) || fields["http_status"] != float64(entry.HTTPStatus) || fields["duration_ms"] != entry.DurationMS {
		t.Errorf("unexpected journal fields: %v", fields)
	}
}

// Проверяет счётчики и суммарную длительность по записям журнала
func TestMetricsReadsSavedDurations(t *testing.T) {
	logs, err := outbound.OpenLogStorage(filepath.Join(t.TempDir(), "log_storage.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	for _, entry := range []domain.LogEntry{
		{Time: time.Now(), ID: "sms-1", Status: domain.StatusManualReview, HTTPStatus: 200, DurationMS: 1.5},
		{Time: time.Now(), HTTPStatus: 400, DurationMS: 2},
	} {
		if err := logs.Record(entry); err != nil {
			t.Fatal(err)
		}
	}
	got, err := outbound.NewMetrics(logs).Snapshot()
	want := domain.MetricsSnapshot{Requests: 2, Errors: 1, ManualReviews: 1, TotalDurationMS: 3.5}
	if err != nil || got != want {
		t.Fatalf("Snapshot() = %+v, %v, want %+v", got, err, want)
	}
}
