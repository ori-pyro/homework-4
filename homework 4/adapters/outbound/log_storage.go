package outbound

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"

	"smsparser/domain"
)

// LogStorage дописывает технические записи в файл журнала
type LogStorage struct {
	file    *os.File
	handler slog.Handler
	mu      sync.Mutex
}

func OpenLogStorage(path string) (*LogStorage, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	handler := slog.NewJSONHandler(file, &slog.HandlerOptions{ // Задаём формат таблицы в файле логов
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			switch attr.Key {
			case slog.LevelKey, slog.MessageKey:
				return slog.Attr{}
			default:
				return attr
			}
		},
	})
	return &LogStorage{file: file, handler: handler}, nil
}

func (s *LogStorage) Close() error {
	return s.file.Close()
}

func (s *LogStorage) Record(entry domain.LogEntry) error {
	record := slog.NewRecord(entry.Time, slog.LevelInfo, "", 0)
	record.AddAttrs(slog.Int("http_status", entry.HTTPStatus), slog.Float64("duration_ms", entry.DurationMS))
	if entry.ID != "" {
		record.AddAttrs(slog.String("id", entry.ID))
	}
	if entry.Status != "" {
		record.AddAttrs(slog.String("status", entry.Status))
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.handler.Handle(context.Background(), record); err != nil {
		return err
	}
	return s.file.Sync() // Ждём сохранения записи на диск
}

// FindStatus возвращает последний статус разбора по ID
func (s *LogStorage) FindStatus(id string) (string, bool, error) {
	var status string
	err := s.read(func(entry domain.LogEntry) {
		if entry.ID == id && entry.Status != "" {
			status = entry.Status
		}
	})
	return status, status != "", err
}

func (s *LogStorage) read(visit func(domain.LogEntry)) error {
	// Фиксируем границу чтения под блокировкой записи
	s.mu.Lock()
	info, err := s.file.Stat()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(io.NewSectionReader(s.file, 0, info.Size()))
	for {
		var entry domain.LogEntry
		err := decoder.Decode(&entry)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("чтение журнала: %w", err)
		}
		visit(entry)
	}
}
