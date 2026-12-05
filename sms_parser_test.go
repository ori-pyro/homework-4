package main

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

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
			got, err := parse(Request{Text: test.text})
			if err != nil {
				t.Fatalf("parse() returned an error: %v", err)
			}
			if got.Type != test.operation || got.Last4 != test.last4 || got.Status != test.status || got.Reason != test.reason {
				t.Errorf("parse() = {type: %q, last4: %q, status: %q, reason: %q}, want {%q, %q, %q, %q}",
					got.Type, got.Last4, got.Status, got.Reason, test.operation, test.last4, test.status, test.reason)
			}
		})
	}
}

func TestParseConflictingOperations(t *testing.T) {
	for _, text := range []string{
		"Заблокируйте или разблокируйте карту 1234",
		"Разблокируйте или заблокируйте карту 1234",
	} {
		t.Run(text, func(t *testing.T) {
			want := Result{Status: "manual_review", Reason: "Указаны блокировка и разблокировка"}
			got, err := parse(Request{Text: text})
			if err != nil || got != want {
				t.Fatalf("parse() = (%+v, %v), want (%+v, nil)", got, err, want)
			}
		})
	}
}

func TestParseValidatesText(t *testing.T) {
	const prefix = "Заблокируйте карту 1234 "
	atLimit := prefix + strings.Repeat("я", 1000-len([]rune(prefix)))

	tests := []struct {
		name      string
		text      string
		wantError string
	}{
		{name: "empty", wantError: "Поле text должно содержать текст SMS"},
		{name: "whitespace", text: " \t\u00a0", wantError: "Поле text должно содержать текст SMS"},
		{name: "1000 characters", text: atLimit},
		{name: "1001 characters", text: atLimit + "я", wantError: "Поле text должно содержать не более 1000 символов"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parse(Request{Text: test.text})
			if test.wantError != "" {
				if err == nil || err.Error() != test.wantError || got != (Result{}) {
					t.Fatalf("parse() = (%+v, %v), want an empty result and error %q", got, err, test.wantError)
				}
				return
			}
			if err != nil || got.Status != "parsed" || got.Last4 != "1234" {
				t.Fatalf("parse() = (%+v, %v), want a parsed SMS with last4 1234", got, err)
			}
		})
	}
}

func TestRunConsoleProcessesLinesIndependently(t *testing.T) {
	input := strings.NewReader("Заблокируйте карту 1234\r\n \t\r\nРазблокируйте карту 5678")
	var output strings.Builder
	if err := runConsole(input, &output); err != nil {
		t.Fatalf("runConsole() returned an error: %v", err)
	}

	want := "{Last4:1234 Type:block Status:parsed Reason:}\n" +
		"Ошибка ввода: Поле text должно содержать текст SMS\n" +
		"{Last4:5678 Type:unblock Status:parsed Reason:}\n"
	if got := output.String(); got != want {
		t.Errorf("runConsole() output = %q, want %q", got, want)
	}
}

func TestRunConsoleReportsReadError(t *testing.T) {
	readErr := errors.New("input unavailable")
	err := runConsole(iotest.ErrReader(readErr), io.Discard)
	if !errors.Is(err, readErr) {
		t.Errorf("runConsole() error = %v, want %v", err, readErr)
	}
}
