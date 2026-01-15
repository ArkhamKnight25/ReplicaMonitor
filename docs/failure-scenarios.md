# Failure Scenarios

These notes describe the small validation matrix used for ReplicaMonitor.

The Docker Compose lab runs two topologies against one source:

- **async** (`mysql-async-replica`, port 3308): the source commits without
  waiting for the replica.
- **semi-sync** (`mysql-semisync-replica`, port 3309): the source waits for the
  replica to acknowledge each transaction before returning, up to
  `rpl_semi_sync_source_timeout`. Enable it with
  [examples/setup-semisync.sql](../examples/setup-semisync.sql).

Each scenario below was checked against both topologies unless noted.

## Semi-Sync Acknowledgement

With semi-sync enabled, confirm the source sees the replica:

```sql
SHOW STATUS LIKE 'Rpl_semi_sync_source_clients';   -- expect 1
SHOW STATUS LIKE 'Rpl_semi_sync_source_status';    -- expect ON
```

Expected checks:

- both replicas report healthy IO and SQL threads
- semi-sync replica lag stays near zero under normal write load
- when the semi-sync replica IO thread is stopped, the source falls back to
  async after `rpl_semi_sync_source_timeout` (10s here) and
  `Rpl_semi_sync_source_status` flips to `OFF`, which is visible as rising lag
  on the affected replica

## Healthy Replica

Expected checks:

- IO thread reports running
- SQL thread reports running
- lag is near zero
- last IO and SQL error numbers are zero

## Replica Lag

Create lag by pausing writes on the source and adding delayed or long-running work on the replica.

Expected checks:

- `mysql_slave_status_seconds_behind_master` or the MySQL 8 source equivalent increases
- heartbeat timestamp difference increases when the heartbeat collector is enabled
- IO and SQL thread gauges can still be healthy while lag is non-zero

## Stopped IO Thread

Stop the replica IO thread:

```sql
STOP REPLICA IO_THREAD;
```

Expected checks:

- IO thread metric becomes unhealthy
- SQL thread may remain healthy until relay logs are drained
- last IO error fields help identify the connection failure

## Stopped SQL Thread

Stop the replica SQL thread:

```sql
STOP REPLICA SQL_THREAD;
```

Expected checks:

- SQL thread metric becomes unhealthy
- lag increases while the source continues writing
- last SQL error fields show apply failures when the stop is caused by a data conflict

## Recovery

Restart replication:

```sql
START REPLICA;
```

Expected checks:

- IO and SQL thread metrics return to healthy values
- lag trends back down
- error fields stop changing after the issue is fixed
