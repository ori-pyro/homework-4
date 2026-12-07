package tests

import (
	"github.com/ori-pyro/homework-4/internal/adapters/outbound"
	"slices"
	"testing"

	"github.com/ori-pyro/homework-4/internal/application"
	"github.com/ori-pyro/homework-4/internal/domain"
)

type journalRecord struct {
	id     string
	status string
}

type recordingJournal struct {
	records []journalRecord
}

func (j *recordingJournal) Record(id, status string) error {
	j.records = append(j.records, journalRecord{id: id, status: status})
	return nil
}

type countingMetrics struct {
	manualReviews int
}

func (m *countingMetrics) RecordManualReview() {
	m.manualReviews++
}

func TestParseSMSExecute(t *testing.T) {
	tests := []struct {
		name              string
		id                string
		text              string
		wantResult        domain.Result
		wantError         string
		wantParserCalls   int
		wantManualReviews int
	}{
		{
			name:            "parsed",
			id:              "sms-42",
			text:            "Заблокируйте карту 1234",
			wantResult:      domain.Result{Type: "block", Last4: "1234", Status: domain.StatusParsed},
			wantParserCalls: 1,
		},
		{
			name:              "manual review",
			id:                "sms-42",
			text:              "Заблокируйте карту",
			wantResult:        domain.Result{Type: "block", Status: domain.StatusManualReview, Reason: "Не указан номер карты"},
			wantParserCalls:   1,
			wantManualReviews: 1,
		},
		{
			name:            "invalid text",
			id:              "sms-42",
			text:            " ",
			wantError:       "Поле text должно содержать текст SMS",
			wantParserCalls: 1,
		},
		{
			name:      "missing ID",
			text:      "Заблокируйте карту 1234",
			wantError: "Поле id обязательно",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			journal := &recordingJournal{}
			metrics := &countingMetrics{}
			parserCalls := 0
			parse := func(text string) (domain.Result, error) {
				parserCalls++
				if text != test.text {
					t.Fatalf("parser text = %q, want %q", text, test.text)
				}
				return outbound.ParseByRules(text)
			}
			parseSMS := application.NewParseSMS(parse, journal, metrics)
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
			var wantRecords []journalRecord
			if test.wantError == "" {
				wantRecords = []journalRecord{{id: test.id, status: test.wantResult.Status}}
			}
			if !slices.Equal(journal.records, wantRecords) {
				t.Errorf("journal records = %+v, want %+v", journal.records, wantRecords)
			}
			if metrics.manualReviews != test.wantManualReviews {
				t.Errorf("recorded %d manual reviews, want %d", metrics.manualReviews, test.wantManualReviews)
			}
		})
	}
}
