package pinglog

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"maps"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type ClickhouseHandler struct {
	opts       ClickhouseHandlerOptions
	attrs      map[string]any
	openGroups []string
	db         driver.Conn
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
	maps.Copy(attrs, h.attrs)
	r.Attrs(func(a slog.Attr) bool {
		key := determineKey(h.openGroups, a.Key)
		attrs[key] = appendAttr(a)
		return true
	})

	attrsJSON, err := json.Marshal(attrs)
	if err != nil {
		log.Printf("Failed to marshal attributes: %v", err)
		attrsJSON = []byte("{}")
	}
	err = batch.Append(
		time.Now(),
		h.opts.Service,
		r.Level,
		r.Message,
		attrsJSON,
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

func determineKey(openGroups []string, currentKey string) string {
	key := strings.Join(openGroups, ".")
	if key != "" {
		if currentKey != "" {
			key += "." + currentKey
		}
		return key
	} else {
		return currentKey
	}
}

func appendAttr(a slog.Attr) any {
	if a.Value.Kind() == slog.KindGroup {
		group := map[string]any{}
		for _, v := range a.Value.Group() {
			group[v.Key] = appendAttr(v)
		}
		return group
	}
	return a.Value.Any()
}

func (h *ClickhouseHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h2 := *h
	for _, attr := range attrs {
		key := determineKey(h.openGroups, attr.Key)
		h2.attrs[key] = attr.Value.Any()
	}
	return &h2
}
func (h *ClickhouseHandler) WithGroup(name string) slog.Handler {
	h2 := *h
	h2.openGroups = append(h2.openGroups, name)
	return &h2
}
