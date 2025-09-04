package tests

import (
	"context"
	"log/slog"
	"testing"

	"git.pingocean.com/pasport/pinglog"
	"github.com/ClickHouse/clickhouse-go/v2/lib/chcol"
	"github.com/stretchr/testify/assert"
)

type Case struct {
	logCall       func(slog.Level, string)
	msg           string
	level         slog.Level
	expectedAttrs map[string]any
}

func TestClickhouseHandler(t *testing.T) {
	ctx := context.Background()
	conn, close := getChConn(t, ctx)
	defer close()

	var serviceName = "pasport-admin"
	opts := &pinglog.ClickhouseHandlerOptions{
		Service: serviceName,
	}
	cases := []Case{
		{
			logCall: func(level slog.Level, msg string) {
				logger := makeLogger(t, conn, opts)
				logger.Log(ctx, level, msg)
			},
			msg:           "with message",
			level:         slog.LevelInfo,
			expectedAttrs: map[string]any{},
		},
		{
			logCall: func(level slog.Level, msg string) {
				logger := makeLogger(t, conn, opts)
				logger.Log(ctx, level, msg, slog.String("k1", "v1"), slog.String("k2", "v2"))
			},
			msg:           "with sring attributes",
			level:         slog.LevelInfo,
			expectedAttrs: map[string]any{"k1": "v1", "k2": "v2"},
		},
		{
			logCall: func(level slog.Level, msg string) {
				logger := makeLogger(t, conn, opts)
				logger.Log(ctx, level, msg, slog.Int("k1", 21), slog.Int("k2", 31))
			},
			msg:           "with number attributes",
			level:         slog.LevelInfo,
			expectedAttrs: map[string]any{"k1": 21, "k2": 31},
		},
		{
			logCall: func(level slog.Level, msg string) {
				logger := makeLogger(t, conn, opts)
				logger.Log(ctx, level, msg, slog.Group("g1", slog.String("k1", "v1"), slog.Int("k2", 1)))
			},
			msg:           "with group attributes",
			level:         slog.LevelInfo,
			expectedAttrs: map[string]any{"g1": map[string]any{"k1": "v1", "k2": 1}},
		},
		{
			logCall: func(level slog.Level, msg string) {
				logger := makeLogger(t, conn, opts)
				logger.Log(ctx, level, msg, slog.Group("g1", slog.Group("g2", slog.String("k1", "v1"), slog.Int("k2", 1))))
			},
			msg:           "with nested group attributes",
			level:         slog.LevelInfo,
			expectedAttrs: map[string]any{"g1": map[string]any{"g2": map[string]any{"k1": "v1", "k2": 1}}},
		},
		{
			logCall: func(level slog.Level, msg string) {
				logger := makeLogger(t, conn, opts).With("k1", "v1")
				logger.Log(ctx, level, msg)
			},
			msg:           "with preset attributes",
			level:         slog.LevelInfo,
			expectedAttrs: map[string]any{"k1": "v1"},
		},
		{
			logCall: func(level slog.Level, msg string) {
				logger := makeLogger(t, conn, opts).WithGroup("g1")
				logger.Log(ctx, level, msg, "k1", "v1")
			},
			msg:           "with preset group",
			level:         slog.LevelInfo,
			expectedAttrs: map[string]any{"g1": map[string]any{"k1": "v1"}},
		},
		{
			logCall: func(level slog.Level, msg string) {
				logger := makeLogger(t, conn, opts).WithGroup("g1")
				logger = logger.With("k1", "v1")
				logger = logger.WithGroup("g2")
				logger.Log(ctx, level, msg, slog.Group("g3", "k2", 2))
			},
			msg:   "complex case 1",
			level: slog.LevelInfo,
			expectedAttrs: map[string]any{
				"g1": map[string]any{
					"g2": map[string]any{
						"g3": map[string]any{
							"k2": 2,
						},
					},
					"k1": "v1",
				},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.msg, func(t *testing.T) {
			c.logCall(c.level, c.msg)

			log := pinglog.Log{
				Attrs: &chcol.JSON{},
			}
			err := conn.QueryRow(ctx, "select * from logs where message = ?", c.msg).ScanStruct(&log)
			assert.NoError(t, err)

			assertLog(t, log, serviceName, c.level, c.msg, c.expectedAttrs)
		})
	}
}
