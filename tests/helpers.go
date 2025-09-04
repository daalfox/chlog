package tests

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"git.pingocean.com/pasport/pinglog"
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	chm "github.com/testcontainers/testcontainers-go/modules/clickhouse"
)

func getChConn(t testing.TB, ctx context.Context) (driver.Conn, func()) {
	t.Helper()

	ctr, err := chm.Run(ctx, "clickhouse/clickhouse-server:25.7-alpine", chm.WithYamlConfigFile("./test_config.yml"))
	assert.NoError(t, err)
	close := func() {
		err = testcontainers.TerminateContainer(ctr)
		assert.NoError(t, err)
	}

	connString, err := ctr.ConnectionString(ctx, "debug=true")
	assert.NoError(t, err)

	db, err := goose.OpenDBWithDriver("clickhouse", connString)
	assert.NoError(t, err)
	goose.Up(db, "../migrations")

	addr, err := ctr.ConnectionHost(ctx)
	assert.NoError(t, err)
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{
			Database: ctr.DbName,
			Username: ctr.User,
			Password: ctr.Password,
		},
	})
	assert.NoError(t, err)
	return conn, close
}

func assertLog(t testing.TB, log pinglog.Log, svc string, level slog.Level, message string, attrs map[string]any) {
	t.Helper()

	marshalledLog, err := log.Attrs.MarshalJSON()
	assert.NoError(t, err)
	marshalledExpectedAttrs, err := json.Marshal(attrs)
	assert.NoError(t, err)

	assert.WithinDuration(t, time.Now(), *log.Timestamp, 5*time.Second)
	assert.Equal(t, svc, *log.Service)
	assert.Equal(t, level.String(), *log.Level)
	assert.Equal(t, message, *log.Message)
	assert.Equal(t, string(marshalledExpectedAttrs), string(marshalledLog))
}

func buildAttrsSlice(t testing.TB, attrs map[string]any) []any {
	t.Helper()

	attrsSlice := []any{}
	for k, v := range attrs {
		attrsSlice = append(attrsSlice, k, v)
	}
	return attrsSlice
}

func makeLogger(t testing.TB, conn driver.Conn, opts *pinglog.ClickhouseHandlerOptions) *slog.Logger {
	t.Helper()
	return slog.New(pinglog.NewClickhouseHandler(conn, opts))
}
