# ReplicaMonitor

ReplicaMonitor is a small Go daemon for checking MySQL replication health and exposing the result as Prometheus metrics.

It focuses on the operational signals that matter during replica incidents:

- replica lag from `Seconds_Behind_Master` / `Seconds_Behind_Source`
- IO and SQL thread state
- replication error numbers and timestamps
- GTID position metrics for MariaDB-style GTID fields
- optional heartbeat-table lag checks for tighter delay detection

## Why This Exists

General MySQL exporters expose hundreds of metrics. This project intentionally keeps the scope smaller: it is a replication health checker that can be dropped beside a replica and scraped by Prometheus.

That makes the repo suitable for a personal portfolio while still showing real systems work: Go, MySQL internals, Prometheus collectors, Docker-based validation, and production-style logging.

## Origin

ReplicaMonitor is built on top of [prometheus/mysqld_exporter](https://github.com/prometheus/mysqld_exporter) (Apache 2.0), adapted for a specific use case: running beside a MySQL replica to watch replication health alone, rather than exporting hundreds of general server metrics. The general-purpose exporter was stripped down to a replication-only core — roughly 40 collectors removed — and then extended with a two-replica async/semi-sync Docker validation lab, semi-sync acknowledgement checks, and structured JSON logging by default. Upstream copyright headers are retained as required by the license.

## Quick Start

Create a `.my.cnf` file:

```ini
[client]
user=replicamonitor
password=replicamonitor_password
host=127.0.0.1
port=3306
```

Grant the monitor user read-only replication visibility:

```sql
CREATE USER 'replicamonitor'@'%' IDENTIFIED BY 'replicamonitor_password';
GRANT PROCESS, REPLICATION CLIENT, SELECT ON *.* TO 'replicamonitor'@'%';
```

Run the daemon:

```sh
make run
```

Scrape metrics:

```sh
curl http://localhost:9104/metrics
```

## Metrics Endpoint

ReplicaMonitor exposes a Prometheus-compatible endpoint at:

```text
/metrics
```

The main replication collector reads `SHOW SLAVE STATUS` / `SHOW REPLICA STATUS`, so metric names follow the fields returned by the MySQL or MariaDB server.

Useful examples include:

```text
mysql_slave_status_seconds_behind_master
mysql_slave_status_slave_io_running
mysql_slave_status_slave_sql_running
mysql_slave_status_last_io_errno
mysql_slave_status_last_sql_errno
mysql_heartbeat_stored_timestamp_seconds
mysql_heartbeat_now_timestamp_seconds
```

## Docker Replication Lab

The repo includes a compact Docker Compose lab with one source and two replicas
(async and semi-sync) for local validation:

```sh
docker compose up -d
```

Semi-sync is enabled at runtime with [examples/setup-semisync.sql](examples/setup-semisync.sql).

Use it to test:

- healthy async and semi-sync replication
- stopped IO or SQL thread
- artificial replica lag
- semi-sync fallback to async on replica acknowledgement timeout
- broken credentials or network paths
- recovery after replication restart

Notes for the tested scenarios are in [docs/failure-scenarios.md](docs/failure-scenarios.md).

## Build And Test

```sh
make build
make test
```

## Project Scope

ReplicaMonitor intentionally keeps only the pieces needed for the resume bullets:

- Go daemon
- MySQL replication collectors
- Prometheus `/metrics` endpoint
- structured `slog` logging through the Prometheus logging config
- Docker-based replication validation notes

It is not trying to be a full replacement for a general MySQL exporter.
