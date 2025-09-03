package tests

import (
	"context"
	"log/slog"
	"testing"

	"git.pingocean.com/pasport/pinglog"
	"github.com/ClickHouse/clickhouse-go/v2/lib/chcol"
	"github.com/stretchr/testify/assert"
)

func TestClickhouseHandler(t *testing.T) {
	ctx := context.Background()
	conn, close := getChConn(t, ctx)
	defer close()

	var serviceName = "pasport-admin"
	opts := &pinglog.ClickhouseHandlerOptions{
		Service: serviceName,
	}

	logger := slog.New(pinglog.NewClickhouseHandler(conn, opts))

	var msg = "this is an info log"
	logger.Info(msg)

	log := pinglog.Log{
		Attrs: &chcol.JSON{},
	}
	err := conn.QueryRow(ctx, "select * from logs where message = ?", msg).ScanStruct(&log)
	assert.NoError(t, err)

	assertLog(t, log, serviceName, slog.LevelInfo, msg, map[string]any{})
}
