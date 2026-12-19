# MonsterMQ Edge · YAML for listeners, security and storage

[Manual](README.md) · Edge 0.1.22-dev

Paths use dots for nesting and `[]` for an item in a YAML sequence. Use nested mappings in the file. An em dash means unset, optional, conditional or no fixed value documented. Defaults are for omitted settings in this snapshot. Treat schema-only entries as compatibility notes. Verify effective behavior on the installed build. Keep credentials and key files private.

Edge overlays YAML onto built-ins. Unknown keys outside PeerLink may be ignored. Inside PeerLink the parser rejects unknown keys even while disabled. The listener reference shows applicable fields. Feature switches default off. HMI, MCP, Redfish and GenAI also check their own Enabled setting. Redis requires both switches.

1. With the entire GraphQL block omitted, HTTP uses 4000 and HTTPS uses 4443. Inside an explicit block an omitted port is zero and disables that listener.
2. MaxQueueMessages defaults to 1000 for memory and zero for persistent queues.

## MonsterMQ Edge configuration · Top-level settings

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `NodeId` | string | `hostname` | Identifier for this broker instance, recorded with sessions and metrics. Devices run on the node whose NodeId they name. Empty (default) = the hostname, or 'edge' when the hostname is unknown (rejected with PeerLink enabled). Must differ per host when PeerLink is used. PeerLink compares it in lower case and needs 1-64 characters out of [a-z0-9._-]. |
| `NATS` | integer 0–65535 | `0` | NATS protocol listener port (0=disabled, default: 0) |
| `NATSAddress` | string | `0.0.0.0` | Bind address for the NATS listener, e.g. 127.0.0.1 for loopback only. Defaults to 0.0.0.0 (all interfaces). |
| `MaxMessageSize` | integer ≥ 0 | `1048576` | Maximum MQTT packet size in bytes. |
| `MaxPublishRate` | integer ≥ 0 | `0` | Maximum inbound PUBLISH messages per second per MQTT client before the client is disconnected. 0 = unlimited. |
| `MaxSubscribeRate` | integer ≥ 0 | `0` | Maximum outbound PUBLISH messages per second delivered to an MQTT client before the client is disconnected. 0 = unlimited. |
| `ClientWriteQueueSize` | integer ≥ 0 | `0` | Live publishes queued per MQTT client before new ones are dropped. The queue grows on demand (8 bytes per entry) and is released once drained, so the limit costs memory only while a client is backlogged. 0 = engine default (65536). |
| `ClientReadBufferSize` | integer ≥ 0 | `0` | Read buffer per MQTT connection in bytes. 0 = engine default (16384). |
| `ClientWriteBufferSize` | integer ≥ 0 | `0` | Write buffer per MQTT connection in bytes. Packets are written in batches of about this size. 0 = engine default (16384). |
| `DefaultStoreType` | `SQLITE`, `POSTGRES`, `MONGODB`, `WINCCOA` | `SQLITE` | Backend used by every store unless overridden below. WINCCOA (WinCC OA manager only): configs, sessions, retained messages and users in WinCC OA datapoints, queue and metrics in memory, no database file. |
| `UserStoreType` | `SQLITE`, `POSTGRES`, `MONGODB`, `WINCCOA` | `inherit` | Store of MQTT users and ACL rules. Falls back to DefaultStoreType. Only WINCCOA (MMQUsers datapoints, WinCC OA manager only) may differ from DefaultStoreType. |
| `SessionStoreType` | `SQLITE`, `POSTGRES`, `MONGODB`, `MEMORY`, `WINCCOA` | `inherit` | Override for the session/subscription store. Falls back to DefaultStoreType. MEMORY uses an in-memory SQLite database. WINCCOA keeps them in MMQSessions datapoints (WinCC OA manager only). |
| `RetainedStoreType` | `SQLITE`, `POSTGRES`, `MONGODB`, `MEMORY`, `WINCCOA` | `inherit` | Override for the retained-message store. Falls back to DefaultStoreType. MEMORY = built-in in-memory map only, no DB persistence and no startup load. WINCCOA = one MMQRetained datapoint per retained topic (WinCC OA manager only). |
| `ConfigStoreType` | `SQLITE`, `POSTGRES`, `MONGODB`, `WINCCOA` | `inherit` | Override for the device-config and archive-config store. Falls back to DefaultStoreType. WINCCOA keeps them in MMQConfigs datapoints (WinCC OA manager only). |
| `QueueStoreType` | `SQLITE`, `POSTGRES`, `MONGODB`, `MEMORY` | `inherit` | Override for the queued-message store. Falls back to DefaultStoreType. MEMORY uses an in-memory SQLite database and does not survive restart. |
| `AllowRootWildcardSubscription` | boolean | `true` | Allow subscriptions to the root wildcard '#'. When false, '#' is rejected (SUBACK 0x8F), and so are native WinCC OA wildcard filters that cover every datapoint (winccoa/&lt;scope&gt;/tags/#, tags/+/..., types/#). |
| `QueuedMessagesEnabled` | boolean | `true` | true: store messages for offline persistent (clean=false) sessions in the QueueStore so they survive broker restart. False: rely on the in-memory inflight buffer (lost on restart). |
| `MaxQueueMessages` | integer | `1000 or 0²` | Max offline messages queued per client. 0 means unlimited. |
| `QueueBatchSize` | integer | `1000` | The maximum number of queued messages to buffer before flushing to the database. |
| `QueueFlushIntervalMs` | integer | `50` | The interval in milliseconds to wait before flushing buffered queued messages to the database. |

## MonsterMQ Edge configuration · TCP

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `TCP.Enabled` | boolean | `true` | Start the TCP listener. |
| `TCP.Address` | string | `0.0.0.0` | Bind address. Defaults to 0.0.0.0 (IPv4). Use '::' for IPv6 dual-stack. |
| `TCP.Port` | integer 1–65535 | `1883` | Port for the TCP listener. |

## MonsterMQ Edge configuration · TCPS

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `TCPS.Enabled` | boolean | `false` | Start the TCPS listener. |
| `TCPS.Address` | string | `0.0.0.0` | Bind address. Defaults to 0.0.0.0 (IPv4). Use '::' for IPv6 dual-stack. |
| `TCPS.Port` | integer 1–65535 | `8883` | Port for the TCPS listener. |
| `TCPS.KeyStorePath` | string | — | PEM certificate chain path for this listener or shared TLS configuration. |
| `TCPS.KeyStorePassword` | string | — | Compatibility field. The PEM server key loader does not decrypt keys with this password. |
| `TCPS.ClientAuth` | `NONE`, `REQUEST`, `REQUIRED` | — | Client certificate verification mode (TCPS listener only). |
| `TCPS.TrustStorePath` | string | — | Path to truststore or CA certificate file (TCPS listener only). |
| `TCPS.TrustStorePassword` | string | — | Password for the truststore (TCPS listener only). |
| `TCPS.TrustStoreType` | `PEM`, `PKCS12`, `PFX`, `P12` | — | Format for trusted client CA certificates. Use PEM or a PKCS12 trust store. |
| `TCPS.UseIdentityAsUsername` | boolean | — | Use verified client certificate Common Name as authenticated username (TCPS listener only). |
| `TCPS.AutoCreateUser` | boolean | — | Auto-create user account on first connect when UseIdentityAsUsername is enabled (TCPS listener only). |

## MonsterMQ Edge configuration · WS

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `WS.Enabled` | boolean | `false` | Start the WS listener. |
| `WS.Address` | string | `0.0.0.0` | Bind address. Defaults to 0.0.0.0 (IPv4). Use '::' for IPv6 dual-stack. |
| `WS.Port` | integer 1–65535 | `1884` | Port for the WS listener. |

## MonsterMQ Edge configuration · WSS

The schema reuses a listener definition. TCP and WS are plaintext. TLS settings on those listeners have no effect. WSS uses a server certificate, while client certificate checks, identity mapping and automatic account creation apply only to TCPS.

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `WSS.Enabled` | boolean | `false` | Start the WSS listener. |
| `WSS.Address` | string | `0.0.0.0` | Bind address. Defaults to 0.0.0.0 (IPv4). Use '::' for IPv6 dual-stack. |
| `WSS.Port` | integer 1–65535 | `8884` | Port for the WSS listener. |
| `WSS.KeyStorePath` | string | — | PEM certificate chain path for this listener or shared TLS configuration. |
| `WSS.KeyStorePassword` | string | — | Compatibility field. The PEM server key loader does not decrypt keys with this password. |

## MonsterMQ Edge configuration · SSL

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `SSL.KeyStorePath` | string | — | PEM certificate chain path for this listener or shared TLS configuration. |
| `SSL.KeyStorePassword` | string | — | Compatibility field. The PEM server key loader does not decrypt keys with this password. |
| `SSL.KeyStoreType` | `PEM` | `PEM` | Edge loads the server certificate and private key as PEM. Other formats in the editor schema do not change the key loader. |
| `SSL.KeyPath` | string | — | Path to the private key PEM file. Only used when KeyStoreType is PEM. |
| `SSL.ClientAuth` | `NONE`, `REQUEST`, `REQUIRED` | `NONE` | Enables mutual TLS (mTLS) on the MQTTS (TCPS) listener by requesting/requiring a client certificate, verified against TrustStorePath. NONE is the default and matches prior behavior (no client certificate requested). Not applied to the WSS listener. |
| `SSL.TrustStorePath` | string | — | Path to a truststore (JKS/PKCS12) or a CA certificate PEM file (when TrustStoreType is PEM) used to verify client certificates when ClientAuth is REQUEST or REQUIRED. |
| `SSL.TrustStorePassword` | string | — | Password for accessing the truststore file. Ignored when TrustStoreType is PEM. |
| `SSL.TrustStoreType` | `PEM`, `PKCS12`, `PFX`, `P12` | `PEM` | Format for trusted client CA certificates. Use PEM or a PKCS12 trust store. |
| `SSL.UseIdentityAsUsername` | boolean | `false` | When ClientAuth is REQUEST or REQUIRED and the client presents a valid certificate, its Common Name (CN) is used as the authenticated identity and the password check is skipped. The matching user account still governs permissions and ACL rules, and a disabled account is rejected. Only applies to the MQTTS (TCPS) listener. Has no effect if the client presents no certificate or if UserManagement is disabled. |
| `SSL.AutoCreateUser` | boolean | `false` | Only used together with UseIdentityAsUsername. When false (default), a certificate whose Common Name has no user account is rejected, so accounts must be created up front. When true, the account is created automatically on first connect with default, non-admin permissions. |
| `SSL.WSS.KeyStorePath` | string | — | PEM certificate chain path for this listener or shared TLS configuration. |
| `SSL.WSS.KeyStorePassword` | string | — | Compatibility field. The PEM server key loader does not decrypt keys with this password. |
| `SSL.WSS.KeyPath` | string | — | Path to the private key PEM file for WSS. |

## MonsterMQ Edge configuration · SQLite

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `SQLite.Path` | string | `./data/monstermq.db` | Database file path. |

## MonsterMQ Edge configuration · Postgres

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `Postgres.Url` | string | — | Postgres connection URL (postgres://host:port/db). |
| `Postgres.User` | string | — | Database username. |
| `Postgres.Pass` | string | — | Private database password. |

## MonsterMQ Edge configuration · CrateDB

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `CrateDB.Url` | string | — | CrateDB PostgreSQL-wire URL (postgres://host:5432/doc or the Java form jdbc:postgresql://host:5432/doc). Default connection of archive groups with archiveType CRATEDB. |
| `CrateDB.User` | string | — | Defaults to crate. |
| `CrateDB.Pass` | string | — | Private database password. |

## MonsterMQ Edge configuration · QuestDB

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `QuestDB.Url` | string | — | QuestDB connection URL (ws::addr=host:9000. Or http://host:9000). |
| `QuestDB.User` | string | — | Database username. |
| `QuestDB.Pass` | string | — | Private database password. |

## MonsterMQ Edge configuration · MongoDB

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `MongoDB.Url` | string | — | MongoDB connection URL. |
| `MongoDB.Database` | string | — | Database name. |

## MonsterMQ Edge configuration · UserManagement

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `UserManagement.Enabled` | boolean | `false` | When false, all clients are accepted (anonymous). |
| `UserManagement.PasswordAlgorithm` | `BCRYPT`, `PLAIN` | `BCRYPT` | Account password hashing algorithm. Use bcrypt. |
| `UserManagement.AnonymousEnabled` | boolean | `true` | When true, missing credentials are allowed even with UserManagement.Enabled=true. If a user named Anonymous exists (as created by the Kotlin broker), anonymous clients get its enabled state, permissions and ACL rules. Otherwise anonymous access is unrestricted. |
| `UserManagement.AclCacheEnabled` | boolean | `true` | ACL cache configuration. Verify permission changes after cache refresh. |
| `UserManagement.AclCheckOnSubscription` | boolean | `true` | When true (default), ACL is checked at subscribe time against the topic filter. When false, wildcard subscriptions (e.g. #) are admitted without an ACL check. In both modes every delivered message is checked against its concrete topic for non-admin users. |
| `UserManagement.AllowAnonymousLocalhost` | boolean | `false` | When true, requests and connections originating from 127.0.0.1 (localhost) are allowed without authentication for MQTT, GraphQL, and HMI. |

## MonsterMQ Edge configuration · Metrics

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `Metrics.Enabled` | boolean | `true` | Collect broker metrics periodically. |
| `Metrics.StoreType` | `NONE`, `MEMORY`, `SQLITE`, `POSTGRES`, `MONGODB` | `inherit` | Where metrics history is stored. Omit to use DefaultStoreType. MEMORY avoids flash writes. NONE disables history storage while keeping live metrics. |
| `Metrics.CollectionIntervalSeconds` | integer ≥ 1 | `5` | Seconds between broker metric samples. |
| `Metrics.RetentionHours` | integer ≥ 0 | `168` | Hours of metrics to retain. 0 disables retention pruning. |
| `Metrics.MaxHistoryRows` | integer ≥ 0 | `3600` | Maximum in-memory metric rows retained when StoreType=MEMORY. 0 uses the built-in default. |

## MonsterMQ Edge configuration · Logging

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `Logging.Level` | `DEBUG`, `INFO`, `WARN`, `ERROR` | `INFO` | Minimum process log level. |
| `Logging.MqttSyslogEnabled` | boolean | `false` | Forward log records to a $SYS/log topic. |
| `Logging.RingBufferSize` | integer ≥ 0 | `1000` | In-memory log ring buffer size, surfaced via GraphQL logTail. |

## MonsterMQ Edge configuration · Runtime

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `Runtime.MemoryLimitMB` | integer ≥ 0 | `0` | Soft memory limit in MiB (debug.SetMemoryLimit). 0 keeps the Go default. With PeerLink, at least 2.2 x PeerLink.Log.MaxBytes + 150 MiB is recommended (startup WARN otherwise). |

## Related guides

- [YAML for services and feature flags](yaml-services.md)
- [PeerLink YAML settings](yaml-peerlink.md)
