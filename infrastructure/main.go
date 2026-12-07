package main

import (
	"context"
	"encoding/json"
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

// Настройки сервера из файла JSON
type serverConfig struct {
	HTTPAddr    string `json:"http_addr"`
	HTTPTimeout string `json:"http_timeout"`
	LogFile     string `json:"log_file"`
	TLSCertFile string `json:"tls_cert_file"`
	TLSKeyFile  string `json:"tls_key_file"`
}

func main() {
	if err := runServer(); err != nil {
		// Печатаем ошибку и завершаем программу с кодом 1
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runServer() error {
	// Читаем настройки при запуске
	const configPath = "infrastructure/config.json"
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("чтение настроек: %w", err)
	}
	var config serverConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("разбор %s: %w", configPath, err)
	}

	// Проверяем обязательные настройки
	if config.HTTPAddr == "" || config.LogFile == "" || config.TLSCertFile == "" || config.TLSKeyFile == "" {
		return fmt.Errorf("в %s укажите http_addr, log_file, tls_cert_file и tls_key_file", configPath)
	}
	timeout, err := time.ParseDuration(config.HTTPTimeout)
	if err != nil || timeout <= 0 {
		return fmt.Errorf("http_timeout должен быть положительным интервалом, получено %q", config.HTTPTimeout)
	}

	// Открываем журнал и закрываем его после остановки сервера
	if err := os.MkdirAll(filepath.Dir(config.LogFile), 0700); err != nil {
		return fmt.Errorf("создание папки журнала: %w", err)
	}
	logs, err := outbound.OpenLogStorage(config.LogFile)
	if err != nil {
		return fmt.Errorf("открытие журнала: %w", err)
	}
	defer logs.Close()

	// Подключаем три сценария к HTTP-обработчику
	parseSMS := application.NewParseSMS(outbound.Parse, logs)
	getLogs := application.NewGetLogs(logs)
	getMetrics := application.NewGetMetrics(outbound.NewMetrics(logs))
	server := &http.Server{
		Addr:              config.HTTPAddr,
		Handler:           inbound.NewHTTPHandler(parseSMS, getLogs, getMetrics),
		ReadTimeout:       timeout,
		ReadHeaderTimeout: timeout,
		WriteTimeout:      timeout,
	}

	// Ctrl+C начинает остановку сервера
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	return serve(ctx, server, config.TLSCertFile, config.TLSKeyFile, timeout)
}
