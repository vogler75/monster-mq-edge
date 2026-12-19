# MonsterMQ Edge · Persistence and history

[Manual](README.md) · Edge 0.1.22-dev

## Which store answers which question?

| Question | Data source | How to check |
|---|---|---|
| What will a new MQTT subscriber receive? | Retained store, plus matching live traffic | `retainedMessage` or REST `?retained` |
| What arrived most recently, even without retain? | Archive group's last-value store | `currentValue` or REST `?group=Default` |
| Which samples arrived yesterday? | Group's history archive | `archivedMessages` with UTC bounds |
| Which clients can resume? | Session and subscription store | `sessions`, client ID and Session Present |
| What waits for disconnected clients? | Offline queue store | Broker queue metrics and a reconnect test |
| Which devices start automatically? | Configuration store and node assignments | Saved records, enabled state and connector metrics |
| How did the broker perform? | Metrics store and log buffer | `brokers.metricsHistory` and `systemLogs` |

On a fresh database-backed configuration, the broker provisions `Default` with `#`, in-memory last values and history type `NONE`. Existing groups retain their settings. A current value can therefore disappear after restart even if MQTT retained messages survive. Changing a group's filters affects future ingestion. It does not backfill old samples.

## Edge storage and flash wear

`SQLite.Path` names a **file**. `DefaultStoreType` normally selects `SQLITE`, `POSTGRES` or `MONGODB`. For PostgreSQL use a URL such as `postgres://db.example.org:5432/plant` with separate `User` and `Pass` keys. MongoDB uses `MongoDB.Url` and `MongoDB.Database`. Put secrets in the private deployed file. The YAML loader does not perform general shell variable expansion.

Prefer the same persistent backend for configuration, users and operational state. For a standalone broker, `QueueStoreType` must be `MEMORY` or the default backend. `UserStoreType` normally matches the default. Choose CrateDB and QuestDB for archive history only, with a different supported last-value store. WinCC OA stores require native embedding.

For reduced writes, merge the following fields into the SQLite profile and review archive groups independently.

```yaml
DefaultStoreType: SQLITE
ConfigStoreType: SQLITE
SessionStoreType: MEMORY
RetainedStoreType: MEMORY
QueueStoreType: MEMORY
QueuedMessagesEnabled: true
MaxQueueMessages: 1000
Metrics:
  Enabled: true
  StoreType: MEMORY
  CollectionIntervalSeconds: 5
  MaxHistoryRows: 3600
```

Device configurations and users remain persistent. Sessions, retained values, queue contents and metrics in this profile disappear on restart. Memory sessions and queues use in-memory SQLite. `MaxQueueMessages` defaults to 1000 per client for memory queues and 0 (unlimited) for persistent queues. Choose an explicit cap. Database history, buffered bridges and other file writers can still write to disk. `Runtime.MemoryLimitMB` sets a soft process memory target. Keep headroom for database caches, bursts, image decoders and peer logs.

## Create and query a historical archive

This example assumes the [SQLite starter configuration](getting-started.md). Use an administrator account. Check for an existing group before creating `LabHistory`. For a different database select an available backend and connection. Validate retention and free space before enabling a busy filter.

```graphql
mutation CreateLabHistory {
  archiveGroup {
    create(input: {
      name: "LabHistory", topicFilter: ["lab/+/temperature"],
      retainedOnly: false, lastValType: MEMORY, archiveType: SQLITE,
      archiveRetention: "7d"
    }) { success message archiveGroup { name enabled } }
  }
}
```

```graphql
query CheckHistory {
  archiveGroup(name: "LabHistory") {
    name enabled deployed topicFilter retainedOnly lastValType archiveType
    databaseConnectionName archiveRetention purgeInterval archiveReadOnly
  }
}
```

If the group is disabled, enable it in the dashboard or use `archiveGroup.enable(name: "LabHistory")`. Wait until it is deployed. Publish two new samples on `lab/oven1/temperature` and wait for the batch to flush. Query the same group explicitly.

```graphql
query ReadLabHistory {
  currentValue(topic: "lab/oven1/temperature", archiveGroup: "LabHistory", format: TEXT) {
    topic payload timestamp
  }
  archivedMessages(topicFilter: "lab/+/temperature", archiveGroup: "LabHistory",
                   format: TEXT, limit: 20) {
    topic payload timestamp qos clientId
  }
}
```

Use `startTime` and `endTime` as ISO 8601 strings for reproducible windows. `aggregatedMessages` takes exact topics, interval, functions and optional JSON field paths. Availability depends on the archive implementation. Inspect a raw sample before selecting numeric fields. A wildcard read over a large subtree can be expensive even with an output limit.

## Archive design and retention

Give short-lived telemetry and long-term audit events separate groups. A message can match several groups and multiply writes. `retainedOnly` filters ingestion. `lastValReadOnly` and `archiveReadOnly` stop corresponding writes while preserving reads. Set last-value and historical retention independently. Edge checks retention at startup and every 15 minutes. Its scheduler does not use the GraphQL purgeInterval field to choose a per-group cadence. Use durations such as 7d or 12h. Unparseable durations can leave cleanup disabled. Check oldest and newest timestamps through at least one purge cycle.

Track ingestion rate, database write time, buffer occupancy and failures. Batch size controls how many entries can accumulate before writing. Timeout controls the wait for partial batches. An in-memory buffer can lose pending writes during a crash. Where supported, a disk buffer needs a durable writable directory and an explicit disk budget. An archive buffer is separate from the MQTT offline queue. For 10 samples/s over seven days expect 6,048,000 history rows per matching group before purging.

Before switching databases, stop writers, take a consistent backup and restore it into an isolated environment. Verify groups, device ownership, permissions, retained values, sessions, queued messages and history. Preserve keys and external files separately. The brokers share layouts for common stores, but runtime options and supported connectors differ. Avoid running two independent brokers against the same live session database as a migration strategy.

## Related guides

- [YAML for listeners, security and storage](yaml-runtime.md)
- [GraphQL input objects](graphql-inputs.md)
