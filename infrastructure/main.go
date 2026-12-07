package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"smsparser/adapters/inbound"
	"smsparser/adapters/outbound"
	"smsparser/application"
)

const (
	defaultHTTPAddr    = "127.0.0.1:8080"
	defaultHTTPTimeout = 10 * time.Second
)

func main() {
	if err := runServer(); err != nil { // Ошибка сервера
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

	logPath := env("LOG_FILE", "adapters/outbound/log_storage.log")
	if err := os.MkdirAll(filepath.Dir(logPath), 0700); err != nil {
		return fmt.Errorf("создание папки журнала: %w", err)
	}
	logs, err := outbound.OpenLogStorage(logPath)
	if err != nil {
		return fmt.Errorf("открытие журнала: %w", err)
	}
	defer logs.Close()

	parseSMS := application.NewParseSMS(inbound.Parse, logs)
	getLogs := application.NewGetLogs(logs)
	getMetrics := application.NewGetMetrics(outbound.NewMetrics(logs))
	server := &http.Server{
		Addr:              addr,
		Handler:           inbound.NewHTTPHandler(parseSMS, getLogs, getMetrics),
		ReadTimeout:       timeout,
		ReadHeaderTimeout: timeout,
		WriteTimeout:      timeout,
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	return serve(ctx, server, env("TLS_CERT_FILE", ".local/cert.pem"), env("TLS_KEY_FILE", ".local/key.pem"), timeout)
}
