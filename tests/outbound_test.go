package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/ori-pyro/homework-4/internal/adapters/outbound"
	"github.com/ori-pyro/homework-4/internal/application"
	"github.com/ori-pyro/homework-4/internal/domain"
)

func TestJournalRecordsOnlyIDAndStatus(t *testing.T) {
	var output bytes.Buffer
	journal := outbound.NewJournal(&output)
	if err := journal.Record("sms-42", domain.StatusParsed); err != nil {
		t.Fatal(err)
	}

	var entry map[string]string
	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatalf("journal wrote invalid JSON: %v", err)
	}
	if len(entry) != 2 || entry["id"] != "sms-42" || entry["status"] != domain.StatusParsed {
		t.Errorf("journal entry = %v, want only id sms-42 and status parsed", entry)
	}
}

type failedLogFile struct{}

func (failedLogFile) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

func TestFailedJournalFailsRequest(t *testing.T) {
	metrics := &outbound.Metrics{}
	scenario := application.NewParseSMS(outbound.ParseByRules, outbound.NewJournal(failedLogFile{}), metrics)
	result, err := scenario.Execute("sms-42", "Заблокируйте карту")
	if err == nil || result != (domain.Result{}) || metrics.Snapshot().ManualReviews != 0 {
		t.Fatalf("unexpected result after write failure: %+v, %v", result, err)
	}
}

func TestMetricsCountsManualReviewsConcurrently(t *testing.T) {
	var metrics outbound.Metrics
	const reviews = 100
	var workers sync.WaitGroup
	workers.Add(reviews)
	for i := 0; i < reviews; i++ {
		go func() {
			defer workers.Done()
			metrics.RecordManualReview()
		}()
	}
	workers.Wait()
	if got := metrics.Snapshot().ManualReviews; got != reviews {
		t.Errorf("Snapshot().ManualReviews = %d, want %d", got, reviews)
	}
}
