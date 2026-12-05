package outbound

import (
	"io"
	"log/slog"
)

type Journal struct {
	logger *slog.Logger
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
	return Journal{logger: slog.New(handler)}
}

func (j Journal) Record(id, status string) {
	j.logger.Info("", "id", id, "status", status)
}
