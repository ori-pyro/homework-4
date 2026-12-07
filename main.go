package main

import (
	"context"
	"fmt"
	"github.com/ori-pyro/homework-4/internal/monitoring"
	"github.com/ori-pyro/homework-4/internal/platform"
	"net/http"
	"os"
	"time"

	"github.com/ori-pyro/homework-4/internal/adapters/inbound"
	"github.com/ori-pyro/homework-4/internal/adapters/outbound"
	"github.com/ori-pyro/homework-4/internal/application"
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

	journal, err := outbound.NewRemoteJournal(platform.Env("LOG_URL", "https://127.0.0.1:8444/logs"), platform.Env("LOG_CA_FILE", platform.CertFile()), timeout)
	if err != nil {
		return err
	}
	metrics := &outbound.Metrics{}
	parseSMS := application.NewParseSMS(outbound.ParseByRules, journal, metrics)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go monitoring.Publish(ctx, platform.Env("MONITOR_URL", "http://127.0.0.1:8081/metrics"), 2*time.Second, &http.Client{Timeout: timeout}, metrics.Snapshot)
	server := platform.Server(addr, inbound.NewHTTPHandler(parseSMS.Execute, metrics), timeout)
	return server.ListenAndServeTLS(platform.CertFile(), platform.KeyFile())
}
