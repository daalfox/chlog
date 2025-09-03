package pinglog

import (
	"context"
	"log"
	"log/slog"
	"maps"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type ClickhouseHandler struct {
	opts  ClickhouseHandlerOptions
	attrs map[string]any
	db    driver.Conn
}

type ClickhouseHandlerOptions struct {
	Service string
	Level   slog.Leveler
}

func NewClickhouseHandler(db driver.Conn, opts *ClickhouseHandlerOptions) *ClickhouseHandler {
	if err := db.Ping(context.Background()); err != nil {
		log.Fatal(err)
	}

	h := &ClickhouseHandler{db: db, attrs: map[string]any{}}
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

	attrs := map[string]any{}
	r.Attrs(func(a slog.Attr) bool {
		attrs[a.Key] = a.Value.Any()
		return true
	})
	maps.Copy(h.attrs, attrs)

	err = batch.Append(
		time.Now(),
		h.opts.Service,
		r.Level,
		r.Message,
		h.attrs,
	)
	if err != nil {
		log.Println(err)
		return err
	}

	err = batch.Send()
	if err != nil {
		log.Println(err)
		return err
	}

	return nil
}
func (h *ClickhouseHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h2 := *h
	for _, attr := range attrs {
		h2.attrs[attr.Key] = attr.Value.Any()
	}
	return &h2
}
func (h *ClickhouseHandler) WithGroup(name string) slog.Handler {
	h2 := *h
	return &h2
}
