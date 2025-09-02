package pinglog

import (
	"context"
	"log/slog"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type ClickhouseHandler struct {
	opts ClickhouseHandlerOptions
	db   driver.Conn
}

type ClickhouseHandlerOptions struct {
	Level slog.Leveler
}

func NewClickhouseHandler(db driver.Conn, opts *ClickhouseHandlerOptions) *ClickhouseHandler {
	h := &ClickhouseHandler{db: db}
	if opts != nil {
		h.opts = *opts
	}
	if h.opts.Level == nil {
		h.opts.Level = slog.LevelInfo
	}
	return h
}

func (h *ClickhouseHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}
func (h *ClickhouseHandler) Handle(ctx context.Context, r slog.Record) error {
	return nil
}
func (h *ClickhouseHandler) WithAttrs(attrs []slog.Attr) *ClickhouseHandler {
	return &ClickhouseHandler{}
}
func (h *ClickhouseHandler) WithGroup(name string) *ClickhouseHandler {
	return &ClickhouseHandler{}
}
