package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/ori-pyro/homework-4/internal/adapters/outbound"
	"github.com/ori-pyro/homework-4/internal/domain"
	"github.com/ori-pyro/homework-4/internal/platform"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	path := platform.Env("LOG_FILE", ".local/journal.jsonl")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer file.Close()
	journal := outbound.NewJournal(file)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /logs", func(w http.ResponseWriter, r *http.Request) {
		var entry outbound.JournalEntry
		// ID с экранированием может быть длиннее исходного JSON.
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&entry); err != nil || !errors.Is(dec.Decode(&struct{}{}), io.EOF) || entry.ID == "" || (entry.Status != domain.StatusParsed && entry.Status != domain.StatusManualReview) {
			http.Error(w, "Некорректная запись", 400)
			return
		}
		if err := journal.Record(entry.ID, entry.Status); err != nil {
			http.Error(w, "Ошибка записи", 500)
			return
		}
		// Подтверждаем запись после сохранения на диск.
		if err := file.Sync(); err != nil {
			http.Error(w, "Ошибка сохранения", 500)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return platform.Server(platform.Env("LOG_ADDR", "127.0.0.1:8444"), mux, 10*time.Second).ListenAndServeTLS(platform.CertFile(), platform.KeyFile())
}
