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
			got := parse(Request{Text: test.text})
			if got.Type != test.operation || got.Last4 != test.last4 || got.Status != test.status || got.Reason != test.reason {
				t.Errorf("parse() = {type: %q, last4: %q, status: %q, reason: %q}, want {%q, %q, %q, %q}",
					got.Type, got.Last4, got.Status, got.Reason, test.operation, test.last4, test.status, test.reason)
			}
		})
	}
}

func TestRunConsoleReadsWholeLines(t *testing.T) {
	input := strings.NewReader("Заблокируйте карту 1234\r\nРазблокируйте карту 5678")
	var output strings.Builder
	if err := runConsole(input, &output); err != nil {
		t.Fatalf("runConsole() returned an error: %v", err)
	}

	want := "{Last4:1234 Type:block Status:parsed Reason:}\n" +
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
