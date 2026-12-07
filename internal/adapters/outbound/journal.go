package outbound

import (
	"context"
	"io"
	"log/slog"
	"time"
)

type Journal struct {
	handler slog.Handler
}

func NewJournal(output io.Writer) Journal {
	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			// В журнале нужны только ID и статус.
			switch attr.Key {
			case slog.TimeKey, slog.LevelKey, slog.MessageKey:
				return slog.Attr{}
			default:
				return attr
			}
		},
	})
	return Journal{handler: handler}
}

func (j Journal) Record(id, status string) error {
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "", 0)
	record.AddAttrs(slog.String("id", id), slog.String("status", status))
	return j.handler.Handle(context.Background(), record)
}
