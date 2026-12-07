package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/ori-pyro/homework-4/internal/monitoring"
	"github.com/ori-pyro/homework-4/internal/platform"
)

var page = template.Must(template.New("monitor").Parse(`<!doctype html>
<html lang="ru"><meta charset="utf-8"><meta http-equiv="refresh" content="2"><title>Мониторинг SMS</title>
<h1>Мониторинг SMS</h1>{{if .Received}}
<p>Обновлено {{.Received}}</p><dl>
<dt>Запросы с запуска API</dt><dd>{{.Report.Requests}}</dd>
<dt>Ошибки</dt><dd>{{.Report.Errors}}</dd>
<dt>Среднее время разбора</dt><dd>{{printf "%.2f" .Average}} мс</dd>
<dt>Ручной разбор</dt><dd>{{.Report.ManualReviews}} ({{printf "%.1f" .Percent}} %)</dd>
</dl>{{else}}<p>Ожидание первого отчёта от API.</p>{{end}}</html>`))

func main() {
	var mu sync.Mutex
	var latest monitoring.Report
	var received string
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /metrics", func(w http.ResponseWriter, r *http.Request) {
		var report monitoring.Report
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&report); err != nil {
			http.Error(w, "Некорректный отчёт", 400)
			return
		}
		mu.Lock()
		latest = report
		received = time.Now().Format(time.RFC3339)
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		report, stamp := latest, received
		mu.Unlock()
		var average, percent float64
		if report.Requests > 0 {
			average = report.TotalDurationMS / float64(report.Requests)
			percent = 100 * float64(report.ManualReviews) / float64(report.Requests)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, struct {
			Report           monitoring.Report
			Received         string
			Average, Percent float64
		}{report, stamp, average, percent}); err != nil {
			return
		}
	})
	if err := platform.Server(platform.Env("MONITOR_ADDR", "127.0.0.1:8081"), mux, 10*time.Second).ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
