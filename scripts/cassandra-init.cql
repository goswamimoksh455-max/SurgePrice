-- FILE: scripts/cassandra-init.cql

CREATE KEYSPACE IF NOT EXISTS atlasride
  WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};

USE atlasride;

CREATE TABLE IF NOT EXISTS surge_history (
    h3_cell_id    text,
    date          date,
    window_start  timestamp,
    demand        int,
    supply        int,
    ratio         float,
    surge_multiplier float,
    computed_at   timestamp,
    PRIMARY KEY ((h3_cell_id, date), window_start)
) WITH CLUSTERING ORDER BY (window_start DESC)
  AND default_time_to_live = 2592000;

CREATE TABLE IF NOT EXISTS cell_daily_stats (
    h3_cell_id       text,
    date             date,
    avg_surge        float,
    max_surge        float,
    total_demand     bigint,
    total_supply     bigint,
    surge_minutes    int,
    peak_hour        int,
    PRIMARY KEY (h3_cell_id, date)
) WITH CLUSTERING ORDER BY (date DESC);
