package tests

import (
	"bytes"
	"encoding/json"
	"sync"
	"testing"

	"github.com/ori-pyro/homework-4/internal/adapters/outbound"
	"github.com/ori-pyro/homework-4/internal/domain"
)

func TestJournalRecordsOnlyIDAndStatus(t *testing.T) {
	var output bytes.Buffer
	journal := outbound.NewJournal(&output)
	journal.Record("sms-42", domain.StatusParsed)

	var entry map[string]string
	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatalf("journal wrote invalid JSON: %v", err)
	}
	if len(entry) != 2 || entry["id"] != "sms-42" || entry["status"] != domain.StatusParsed {
		t.Errorf("journal entry = %v, want only id sms-42 and status parsed", entry)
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
