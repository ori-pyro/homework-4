package tests

import (
	"errors"
	"github.com/ori-pyro/homework-4/internal/adapters/outbound"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ori-pyro/homework-4/internal/adapters/inbound"
	"github.com/ori-pyro/homework-4/internal/application"
	"github.com/ori-pyro/homework-4/internal/domain"
)

func TestRunConsoleProcessesLinesIndependently(t *testing.T) {
	input := strings.NewReader("Заблокируйте карту 1234\r\n \t\r\nРазблокируйте карту 5678")
	var output strings.Builder
	journal := &recordingJournal{}
	parseSMS := application.NewParseSMS(outbound.ParseByRules, journal, &countingMetrics{})
	if err := inbound.RunConsole(input, &output, parseSMS.Execute); err != nil {
		t.Fatalf("RunConsole() returned an error: %v", err)
	}

	want := "{Last4:1234 Type:block Status:parsed Reason:}\n" +
		"Ошибка ввода: Поле text должно содержать текст SMS\n" +
		"{Last4:5678 Type:unblock Status:parsed Reason:}\n"
	if got := output.String(); got != want {
		t.Errorf("RunConsole() output = %q, want %q", got, want)
	}
	if len(journal.records) != 2 {
		t.Fatalf("journal recorded %d SMS, want 2", len(journal.records))
	}
	firstID, secondID := journal.records[0].id, journal.records[1].id
	if !strings.HasPrefix(firstID, "console-") || !strings.HasPrefix(secondID, "console-") || firstID == secondID {
		t.Errorf("RunConsole() generated ID values %q and %q, want distinct console IDs", firstID, secondID)
	}
}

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
