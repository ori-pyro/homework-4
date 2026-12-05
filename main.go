package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/ori-pyro/homework-4/internal/adapters/inbound"
	"github.com/ori-pyro/homework-4/internal/adapters/outbound"
	"github.com/ori-pyro/homework-4/internal/application"
	"github.com/ori-pyro/homework-4/internal/domain"
)

const (
	defaultHTTPAddr    = "127.0.0.1:8080"
	defaultHTTPTimeout = 10 * time.Second
)

func main() {
	if err := runServer(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runServer() error {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = defaultHTTPAddr
	}
	timeout := defaultHTTPTimeout
	if value := os.Getenv("HTTP_TIMEOUT"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			return fmt.Errorf("HTTP_TIMEOUT должен быть положительным интервалом, получено %q", value)
		}
		timeout = parsed
	}

	journal := outbound.NewJournal(os.Stderr)
	metrics := &outbound.Metrics{}
	parseSMS := application.NewParseSMS(domain.Parse, journal, metrics)
	server := &http.Server{
		Addr:              addr,
		Handler:           inbound.NewHTTPHandler(parseSMS.Execute, metrics),
		ReadHeaderTimeout: timeout,
		ReadTimeout:       timeout,
		WriteTimeout:      timeout,
	}
	return server.ListenAndServe()
}
