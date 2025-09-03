package pinglog

import (
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/chcol"
)

type Log struct {
	Timestamp *time.Time  `ch:"timestamp"`
	Service   *string     `ch:"service"`
	Level     *string     `ch:"level"`
	Message   *string     `ch:"message"`
	Attrs     *chcol.JSON `ch:"attrs"`
}
