-- +goose Up
CREATE TABLE logs
(
    timestamp  DateTime64(3),
    service    LowCardinality(String),
    level      LowCardinality(String),
    message    String,
    attrs      Nullable(JSON)
)
ENGINE = MergeTree
ORDER BY (timestamp, service, level);

-- +goose Down
DROP TABLE IF EXISTS logs;
