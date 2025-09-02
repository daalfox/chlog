-- +goose Up
CREATE TABLE logs
(
    timestamp  DateTime DEFAULT now(),
    level      LowCardinality(String),
    service    LowCardinality(String),
    message    String,
    attrs      JSON
)
ENGINE = MergeTree
ORDER BY (timestamp, service, level);

-- +goose Down
DROP TABLE IF EXISTS logs;
