package pinglog

import (
	"context"
	"log"
	"log/slog"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type ClickhouseHandler struct {
	opts ClickhouseHandlerOptions
	db   driver.Conn
}

type ClickhouseHandlerOptions struct {
	Service string
	Level   slog.Leveler
}

func NewClickhouseHandler(db driver.Conn, opts *ClickhouseHandlerOptions) *ClickhouseHandler {
	if err := db.Ping(context.Background()); err != nil {
		log.Fatal(err)
	}

	h := &ClickhouseHandler{db: db}
	if opts != nil {
		h.opts = *opts
	}
	h.applyOptDefaults()

	return h
}

func (h *ClickhouseHandler) applyOptDefaults() {
	if h.opts.Service == "" {
		h.opts.Service = "unknown"
	}
	if h.opts.Level == nil {
		h.opts.Level = slog.LevelInfo
	}
}

func (h *ClickhouseHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}
func (h *ClickhouseHandler) Handle(ctx context.Context, r slog.Record) error {
	batch, err := h.db.PrepareBatch(ctx, "INSERT INTO logs")
	if err != nil {
		log.Println(err)
		return err
	}
	defer batch.Close()

	err = batch.Append(
		time.Now(),
		h.opts.Service,
		r.Level,
		r.Message,
		"{}",
	)
	if err != nil {
		log.Println(err)
		return err
	}

	return batch.Send()
}
func (h *ClickhouseHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h2 := *h
	return &h2
}
func (h *ClickhouseHandler) WithGroup(name string) slog.Handler {
	h2 := *h
	return &h2
}
