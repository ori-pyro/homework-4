package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"smsparser/adapters/inbound"
	"smsparser/adapters/outbound"
	"smsparser/application"
)

// Настройки запуска из JSON
type serverConfig struct {
	HTTPAddr         string `json:"http_addr"`
	HTTPTimeout      string `json:"http_timeout"`
	LogFile          string `json:"log_file"`
	MaxSMSTextLength int    `json:"max_sms_text_length"`
	MaxJSONBodyBytes int64  `json:"max_json_body_bytes"`
}

func main() {
	if err := runServer(); err != nil {
		// Сбой запуска или остановки даёт код выхода 1
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runServer() error {
	// Читаем настройки при запуске
	const configPath = "infrastructure/config.json"
	data, err := os.ReadFile(configPath) // Читаем файл
	if err != nil {
		return fmt.Errorf("чтение настроек: %w", err)
	}
	var config serverConfig
	if err := json.Unmarshal(data, &config); err != nil { // Записываем data в config
		return fmt.Errorf("разбор %s: %w", configPath, err)
	}

	// Проверяем обязательные поля, лимиты и тайм-аут
	if config.HTTPAddr == "" || config.LogFile == "" {
		return fmt.Errorf("в %s укажите http_addr и log_file", configPath)
	}
	if config.MaxSMSTextLength <= 0 || config.MaxJSONBodyBytes <= 0 {
		return fmt.Errorf("max_sms_text_length и max_json_body_bytes должны быть положительными")
	}
	timeout, err := time.ParseDuration(config.HTTPTimeout)
	if err != nil || timeout <= 0 {
		return fmt.Errorf("http_timeout должен быть положительным интервалом, получено %q", config.HTTPTimeout)
	}

	// Создаём папку журнала при первом запуске
	if err := os.MkdirAll(filepath.Dir(config.LogFile), 0700); err != nil {
		return fmt.Errorf("создание папки журнала: %w", err)
	}
	logs, err := outbound.OpenLogStorage(config.LogFile)
	if err != nil {
		return fmt.Errorf("открытие журнала: %w", err)
	}
	defer logs.Close() // Закрываем журнал после остановки сервера

	// Подключаем три сценария к HTTP-обработчику
	parseSMS := application.NewParseSMS(outbound.NewParser(config.MaxSMSTextLength), logs)
	getLogs := application.NewGetLogs(logs)
	getMetrics := application.NewGetMetrics(outbound.NewMetrics(logs))
	server := &http.Server{
		Addr:              config.HTTPAddr,
		Handler:           inbound.NewHTTPHandler(parseSMS, getLogs, getMetrics, config.MaxJSONBodyBytes),
		ReadTimeout:       timeout,
		ReadHeaderTimeout: timeout,
		WriteTimeout:      timeout,
	}

	return serve(server)
}
