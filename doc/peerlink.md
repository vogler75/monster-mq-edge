# PeerLink

PeerLink links MonsterMQ brokers so that a message published on one broker is
also delivered by the others, with the same MQTT semantics. It is generic: any
two or more brokers can be linked, with or without WinCC OA, and Go Edge
brokers can be linked with the Kotlin MonsterMQ broker (same protocol
`mmq-peer/1`, same configuration keys).

Typical uses:

- **Redundant pair**: two brokers on two hosts, clients may connect to either
  (active-active). For WinCC OA redundant systems see
  [WinCC OA redundant pairs](#wincc-oa-redundant-pairs).
- **Mesh**: three or more brokers that all see each other's messages.
- **Edge to central**: an edge broker forwards to a central broker, in one or
  both directions, optionally filtered.

The protocol details are in `winccoa/doc/spec-peerlink-redundancy.md`; this
document covers concepts, configuration and operation.

---

## 1. How it works

```
   clients ──► broker A                          broker B ◄── clients
               │ capture                          ▲ inject
               ▼                                  │
           in-memory log  ◄──── FETCH (long poll) ─┤  puller of B
           (offsets)      ────► BATCH ───────────►┘
```

- **Capture.** Every publish a broker accepts (network clients, wills,
  broker-internal publishers) is appended to an in-memory log with a
  monotonically increasing offset. Nothing is written to disk.
- **Pull.** Each peer that consumes from this broker runs a *puller*: it opens
  one TCP connection (port 1890 by default, optionally TLS), authenticates,
  and fetches batches with long polls. The broker serving its log is the
  *source*, the pulling broker the *consumer*.
- **Inject.** The consumer applies the records to its local engine with the
  original publisher's client id, username, QoS, retain flag, MQTT 5
  properties and publish time, then commits the offset back to the source.
- **Free.** A record is freed once every configured consumer has committed it.
  When the log is full (`Log.MaxBytes` / `Log.MaxMessages`), the oldest
  records are dropped anyway and counted.
- **Resume.** After a reconnect the consumer resumes at its committed offset.
  If the source restarted, its log has a new *epoch*; the consumer notices it
  and counts what was lost.
- **Snapshot.** On first contact (and after a source restart), the consumer can
  fetch the source's retained messages and fill topics that are missing
  locally (`Snapshot.Mode: FILL`).
- **One hop (split horizon).** A broker never captures what it received from a
  peer. PeerLink alone therefore cannot loop, but a chain or ring delivers one
  hop only: **with more than two brokers configure a full mesh**, in which
  every broker lists every other one.

The two directions of a pair are separate, independent links: A pulls from B,
and B pulls from A.

---

## 2. What is forwarded

Every publish a broker accepts: from network clients, wills, and from
broker-internal publishers (REST/GraphQL publish APIs, MQTT and WinCC bridges,
scripts, host monitoring, cameras). Broker-internal publishes carry the client
id `inline`. Not forwarded:

- topics starting with `$`;
- topics outside `Capture.Include` (default `["#"]`) or inside
  `Capture.Exclude` (default: the HMI sync channel `<HMI.SyncBaseTopic>/#`,
  i.e. `monstermq/hmi/sync/#`; `[]` forwards it too);
- the WinCC OA namespace (`<TopicRoot>/...`), only while the broker runs
  embedded in WinCC OA with native mode active (`WinCCOaNative.Enabled` and
  `Namespace`). A standalone broker forwards `winccoa/...` like any topic;
- wills fired because the broker itself shuts down (`Capture.Wills: false`
  skips all wills);
- publishes larger than `Log.MaxRecordBytes` (counted as `captureDropped`).

On the receiving side, `Peers[].Receive.Include` / `Exclude` filter what this
broker accepts from that peer. Replicas always reach local subscribers and the
retained store. The other subsystems are controlled by `PeerLink.Receive`:

| Subsystem | Default | Key |
|---|---|---|
| Pubsub bus (GraphQL `topicUpdates`, scripts, REST SSE, Redfish) | gets replicas | `Bus: true` |
| Archive groups | get replicas | `Archive: true` (set `false` when both brokers archive into one shared database) |
| MQTT bridges (outbound) | do **not** forward replicas (loop guard) | `BridgeOutbound: false` |
| Offline queues of persistent sessions | queue replicas | `Queue: true` |
| Shared subscription groups | each message once, on the broker it was published on | `SharedSubscriptions: SKIP` (or `DELIVER`) |

Network clients may not use the client ids `inline` or `peerlink:*`.

### Interest routing

Without interest routing a source forwards every publish to every peer. With
`Interest.Enabled: true` on both brokers, each consumer announces what it
wants, and the source captures and serves a publish only for the peers that
want it. A publish no peer wants is not appended to the log at all
(`interestSkipped`).

A consumer announces the topic filters of:

- MQTT client subscriptions. Subscriptions of persistent sessions (MQTT 5
  `SessionExpiryInterval > 0`, MQTT 3.1.1 `CleanSession: false`) are
  announced as persistent with the session's expiry, including sessions that
  are offline; at startup the stored persistent sessions are announced before
  their clients reconnect. Other subscriptions are volatile.
- Inline subscriptions of scripts and services. Outbound MQTT bridges are not
  announced while `Receive.BridgeOutbound: false`.
- Shared subscriptions `$share/g/f`, as `f`, only with
  `Receive.SharedSubscriptions: DELIVER`.
- Pubsub bus filters (GraphQL subscriptions, REST SSE, Redfish), only with
  `Receive.Bus: true`.
- Archive group `TopicFilters`, only with `Receive.Archive: true`, persistent
  without expiry.

Filters starting with `$` and subscriptions of the PeerLink injector are never
announced. A thousand clients on one filter produce one announcement; changes
are coalesced for `FlushMs`.

Always forwarded to every peer, whatever its interest: retained publishes and
retained clears (a later subscriber must already hold the value) and retained
wills. The retained snapshot is unchanged.

When a link drops, the source keeps capturing for the peer's volatile filters
until it reconnects (bounded by the log limits), and for each persistent filter
until its session expiry runs out, measured from the link loss. On reconnect
the consumer sends a full snapshot that replaces the source's view; if the
consumer restarted (new instance id), the source first drops its volatile
filters (`volatileDropped`). After the source itself restarts, every peer is
`UNKNOWN` and gets everything (`Unknown: ALL`) until its snapshot arrives.

Interest routing pays off when peers want a small part of the traffic. It does
not when a peer wants nearly everything: a `#` filter anywhere (an archive
group on `#` such as `Default`, a Redfish bus subscription, an HMI on `#`)
makes every publish match. Set `Peers[].Interest: OFF` for such a peer, or
narrow its archive groups, or set `Receive.Archive: false` when the archive is
shared. It also makes the in-memory last-value view on the consumer (GraphQL
topic browsing) partial by design.

---

## 3. Getting started

### 3.1 NodeId and peers

Every broker needs a unique `NodeId` (top-level key). The default is the host
name; with PeerLink enabled the generic fallback `edge` is rejected. NodeIds are
compared in lower case and may contain `[a-z0-9._-]`, 1 to 64 characters.

A link is configured on **both** sides:

- a peer with an `Address` is a source: this broker pulls from it;
- a peer with `Serve: true` (the default) may pull from this broker.

The `Peers` entry whose `NodeId` equals this broker's own is ignored, so **one
file can serve every host**; only `NodeId` differs.

### 3.2 A pair with TLS and a shared secret

The simplest secure setup. Self-signed certificates are generated on first
start, and the shared secret, bound to the TLS 1.3 session, authenticates the
peers, so the certificates need not be verified.

```yaml
NodeId: edge-a                      # edge-b on the other host; the rest is identical
PeerLink:
  Enabled: true
  Tls:
    Enabled: true
    AutoGenerate: true              # certs/peer-{NodeId}.pem and .key on first start
  SharedSecrets: ["<base64, at least 16 bytes: openssl rand -base64 32>"]   # same on both hosts
  Peers:
    - { NodeId: edge-a, Address: "edge-a.local:1890" }
    - { NodeId: edge-b, Address: "edge-b.local:1890" }
```

### 3.3 mTLS with a peer CA (production, meshes)

Each broker has a certificate with the URI SAN `urn:monstermq:node:<NodeId>`
and the extended key usages serverAuth and clientAuth, issued by a dedicated
peer CA (do not reuse the CA of MQTT client certificates; system roots are
never used).

```yaml
NodeId: edge-a
PeerLink:
  Enabled: true
  Tls:
    Enabled: true
    CertPath: certs/peer-{NodeId}.pem
    KeyPath: certs/peer-{NodeId}.key
    TrustStorePath: certs/peer-ca.pem
    ClientAuth: REQUIRED
  Peers:
    - { NodeId: edge-a, Address: "edge-a.local:1890" }
    - { NodeId: edge-b, Address: "edge-b.local:1890" }
    - { NodeId: edge-c, Address: "edge-c.local:1890" }
```

A minimal peer CA with OpenSSL:

```bash
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 3650 \
  -subj "/CN=peer-ca" -keyout peer-ca.key -out peer-ca.pem
for n in edge-a edge-b edge-c; do
  openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes \
    -subj "/CN=$n" -keyout peer-$n.key -out peer-$n.csr
  openssl x509 -req -in peer-$n.csr -CA peer-ca.pem -CAkey peer-ca.key -CAcreateserial -days 825 \
    -extfile <(printf "subjectAltName=URI:urn:monstermq:node:$n,DNS:$n.local\nextendedKeyUsage=serverAuth,clientAuth") \
    -out peer-$n.pem
done
```

### 3.4 Pinned self-signed certificates (no CA)

`AutoGenerate: true` and `ClientAuth: REQUIRED` on every broker, and per peer
the SHA-256 of its public key, which each broker logs at startup
(`spkiSha256`):

```yaml
NodeId: edge-a
PeerLink:
  Enabled: true
  Tls: { Enabled: true, AutoGenerate: true, ClientAuth: REQUIRED }
  Peers:
    - NodeId: edge-b
      Address: "edge-b.local:1890"
      Tls: { PinnedSha256: ["<spkiSha256 of edge-b>"] }
```

### 3.5 One direction only

Edge forwards to central, central sends nothing back:

Use a separate configuration on each host. Generate one secret with `openssl rand -base64 32` and replace the placeholder on both hosts.

```yaml
NodeId: edge-a
PeerLink:
  Enabled: true
  Tls: { Enabled: true, AutoGenerate: true }
  SharedSecrets: ["<base64 of 32 random bytes, same on both hosts>"]
  Peers:
    - { NodeId: central, Serve: true }                  # central may pull from edge-a
```

```yaml
NodeId: central
PeerLink:
  Enabled: true
  Tls: { Enabled: true, AutoGenerate: true }
  SharedSecrets: ["<base64 of 32 random bytes, same on both hosts>"]
  Peers:
    - { NodeId: edge-a, Address: "edge-a:1890", Serve: false }   # central pulls, never serves
```

A broker that only pulls does not open the peer port on the network; it binds
`127.0.0.1:<Listener.Port>` for the status endpoint only.

### 3.6 Unauthenticated (trusted networks only)

Plain TCP without authentication is accepted only with
`AllowUnauthenticatedPeers: true` together with a non-empty
`Listener.AllowedNetworks` and `UserManagement.Enabled: false` (replicas are
injected without ACL checks). A WARN is logged on every start.

### 3.7 Rotating secrets and pins

`SharedSecrets` and `PinnedSha256` are lists. To rotate without losing the
link: add the new value on both sides, move it to the first position on both
(the first secret signs, all are accepted), then remove the old one.

### 3.8 Interest routing

By default every publish goes to every peer. With interest routing a peer only
gets what it uses: its MQTT subscriptions, script and bus subscriptions,
archive groups and standby bridges (see
[Interest routing](#interest-routing)). Enable it on **both** brokers; a link
where only one side enables it stays dense.

```yaml
NodeId: edge-a
PeerLink:
  Enabled: true
  Tls: { Enabled: true, AutoGenerate: true }
  SharedSecrets: ["<base64 of 32 random bytes, same on both hosts>"]
  Interest: { Enabled: true }       # same on every host; see 4.9 for the tuning keys
  Peers:
    - { NodeId: edge-a, Address: "edge-a.local:1890" }
    - { NodeId: edge-b, Address: "edge-b.local:1890", Interest: OFF }   # this link stays dense
```

Check before enabling it:

- An archive group on `#` (such as `Default`) makes the peer want
  everything. Narrow its `TopicFilters`, or set `Receive.Archive: false` when
  both brokers archive into one shared database.
- A peer only receives the topics something on it subscribes to. A standby
  host that must hold the full live stream after a switchover (in-memory
  last values, clients connecting only after the takeover) needs
  `Interest: OFF` on that link. Retained values are always replicated.
- `Receive.Queue` defaults to `true`: offline persistent sessions announce
  their subscriptions, so the replicas they asked for are queued for them.
- At most 64 peers with `Serve` per broker.

Verify on `GET /peerlink/v1/status`: `sources[].interest.active` is `true`,
`consumers[].interest.mode` is `FILTERED` (`ALL` means the peer still gets
everything), and the top-level `interest.interestSkipped` grows.

---

## 4. Configuration reference

All keys live under `PeerLink`. **Unknown keys fail startup, even while
`Enabled` is false.** Validation of values runs when `Enabled` is true.
`config.yaml.example` lists every key with its default; `yaml-json-schema.json`
gives editor completion.

### 4.1 General

| Key | Default | Description |
|---|---|---|
| `Enabled` | `false` | Turn PeerLink on. |
| `AllowUnauthenticatedPeers` | `false` | Admit peers without TLS identity or secret. Needs `Listener.AllowedNetworks`; not allowed with `UserManagement.Enabled`. |
| `SharedSecrets` | `[]` | Group secrets, base64, at least 16 decoded bytes. First = current (signs), others still accepted. Need `Tls.Enabled`. With more than two brokers prefer `Peers[].SharedSecrets`: a group secret lets any holder claim any NodeId of the group. |
| `KeepAliveSeconds` | `10` | Link keepalive; a silent link is closed after about three intervals. ≥ 1. |

Top level: `NodeId` (see 3.1) and `Runtime.MemoryLimitMB` (soft Go memory
limit, 0 = Go default; see [Sizing](#9-sizing)).

### 4.2 `Listener`

The peer port. It is bound on `Address` when at least one peer has
`Serve: true`.

| Key | Default | Description |
|---|---|---|
| `Address` | `0.0.0.0` | Bind address. |
| `Port` | `1890` | 1..65535. |
| `AllowedNetworks` | `[]` (all) | CIDR allow-list, checked before TLS. Also applies to the status endpoint, so include `127.0.0.1/32`. |
| `MaxPreAuthPerIp` | `2` | Concurrent connections per IP that are not yet authenticated. ≥ 1. |
| `AllowPlaintext` | `false` | A TLS listener also accepts plaintext sessions (TLS migration only). Needs `AllowUnauthenticatedPeers`. |

### 4.3 `Tls`

This broker's identity and trust. Paths may contain `{NodeId}`.

| Key | Default | Description |
|---|---|---|
| `Enabled` | `false` | TLS on the listener, and the default for outgoing connections (`Peers[].Tls.Enabled` overrides). Needs `CertPath` + `KeyPath`, or `AutoGenerate`. |
| `CertPath` / `KeyPath` | with `AutoGenerate`: `certs/peer-{NodeId}.pem` / `.key` | PEM certificate and unencrypted PEM key. |
| `AutoGenerate` | `false` | Create a self-signed certificate (URI SAN `urn:monstermq:node:<NodeId>`) when the files are missing. |
| `TrustStorePath` | – | Peer CA (PEM, or PKCS12). Empty = verify by pins or secrets only. |
| `TrustStoreType` | `PEM` | `PEM` or `PKCS12` (legacy ciphers only). |
| `TrustStorePassword` | – | For PKCS12. |
| `ClientAuth` | `NONE` | `NONE`, `REQUEST` or `REQUIRED`: whether consumers must present a certificate (mTLS). Needs `Enabled`, and `TrustStorePath` or pins for each serving peer. |
| `IdentityFallback` | `NONE` | `NONE`, `DNS` or `CN`. Only for certificates that carry no `urn:monstermq:node:` URI at all: accept a DNS SAN or the CN equal to the NodeId. |

### 4.4 `Log`

The in-memory log of captured publishes.

| Key | Default | Description |
|---|---|---|
| `MaxMessages` | `2000000` | Record limit. ≥ max(100, `Fetch.MaxRecords`). |
| `MaxBytes` | `268435456` (256 MiB) | Byte limit. ≥ 1 MiB and ≥ 4 × `MaxRecordBytes`. |
| `MaxRecordBytes` | `0` = `MaxMessageSize` + 64 KiB | Larger publishes are not captured (`captureDropped{size}`). |
| `DrainOnShutdownMs` | `2000` | On shutdown, wait up to this long for connected consumers to catch up. 0 = off. |
| `NeverConnectedWarnSec` | `300` | WARN once per consumer that has not connected after this many seconds. 0 = off. |

### 4.5 `Capture`

What this broker offers to its peers.

| Key | Default | Description |
|---|---|---|
| `Wills` | `true` | Capture wills (never the wills of this broker's own shutdown). |
| `Include` | `["#"]` | Topic filters to capture. |
| `Exclude` | unset = `["<HMI.SyncBaseTopic>/#"]` | Topic filters not to capture. `[]` captures the HMI sync channel too. |
| `EchoSuppressMs` | `0` | Skip a publish that repeats a replica (same topic, payload and retain flag) within this window; guards against external clients that republish what they receive. 0 = off. |

### 4.6 `Snapshot`

| Key | Default | Description |
|---|---|---|
| `Mode` | `FILL` | `FILL`: on first contact and after a source restart, fetch the source's retained messages and set the topics that are absent locally. `OFF`: no snapshot. |
| `MaxTopics` | `1000000` | Upper bound of topics in one snapshot. |

### 4.7 `Fetch`

How this broker pulls from its sources.

| Key | Default | Description |
|---|---|---|
| `MaxRecords` | `4096` | Records per batch. |
| `MaxBytes` | `1048576` (1 MiB) | Bytes per batch (at least one record is always returned). |
| `MaxWaitMs` | `1000` | Long-poll timeout. 10 ≤ value < `KeepAliveSeconds` × 1000. |
| `LingerMs` | `0` | The source waits up to this long to fill a batch (fewer, larger batches). |
| `Pipeline` | `1` | `1` or `2` batches in flight. |
| `CrcOnTls` | `false` | Also send and check batch CRC-32C on TLS links (TLS already protects integrity). |
| `ReconnectMaxMs` | `30000` | Ceiling of the jittered reconnect backoff. |

### 4.8 `Receive`

How replicas are applied on this broker.

| Key | Default | Description |
|---|---|---|
| `Bus` | `true` | Deliver replicas to the internal pubsub bus (GraphQL subscriptions, scripts, REST SSE, Redfish). |
| `BridgeOutbound` | `false` | Let outbound MQTT bridges forward replicas. Loop risk, see [Loop guards](#8-loop-guards). |
| `Archive` | `true` | Archive groups store replicas. |
| `Queue` | `true` | Offline persistent sessions queue replicas like local publishes. `false` skips them. |
| `SharedSubscriptions` | `SKIP` | `SKIP`: shared subscription groups get a message only on the broker it was published on. `DELIVER`: also replicas. |
| `MarkReplicas` | `false` | Add the user property `mmq-peer-src=<NodeId>` to replicas. |
| `CatchUpRateFactor` | `3` | While catching up (lag > `Fetch.MaxRecords`), apply at most this factor × the source's publish rate (at least 1000/s), so local subscribers are not flooded. 0 = no pacing, else ≥ 1.5. |
| `MaxApplyRate` | `0` | Hard cap of replicas applied per second. 0 = off. |
| `MaxRecordAgeMs` | `0` | Non-retained replicas older than this are dropped (`dropped{stale}`); retained ones only update the store. 0 = off. |
| `MaxFrameBytes` | `16842752` (16 MiB + 64 KiB) | Largest frame accepted from a source. ≥ `Fetch.MaxBytes` + 64 KiB. |
| `InjectWorkers` | `1` | Reserved. One injector per source applies records in order; values above 1 only log a WARN. |

### 4.9 `Interest`

Interest routing: a source forwards to a peer only the publishes that the
peer's subscriptions, pubsub bus and archive groups want, instead of every
publish. Both brokers must enable it; otherwise the link stays dense (today's
behaviour). See [Interest routing](#interest-routing) for how it works.

| Key | Default | Description |
|---|---|---|
| `Enabled` | `true` | Offer interest routing to all peers. |
| `Unknown` | `ALL` | What a source captures for a peer until the peer's first interest snapshot arrives (for example right after the source restarted). `ALL`: everything, so nothing is missed. `NONE`: nothing, which saves log memory when peers connect late. |
| `FlushMs` | `5` | Consumer side: subscription changes are coalesced and sent at most this often. ≥ 1. |
| `MaxScanPerFetch` | `65536` | Source side: log offsets scanned per `FETCH` for one consumer when most records are not for it. ≥ 1024. |
| `MaxFiltersPerPeer` | `100000` | A peer announcing more filters is served everything (`mode: ALL`) until its next snapshot is within the limit (`interestOverLimit`). ≥ 1. |
| `MaxFilterBytes` | `1024` | Longer filters are ignored, not announced or applied (`interestRejected`). 1..32768. |

`Peers[].Interest: OFF` keeps one link dense in both directions (default
`INHERIT`). Use it for a peer that wants everything anyway, such as a peer that
archives `#`.

### 4.10 `Peers[]`

| Key | Default | Description |
|---|---|---|
| `NodeId` | required | The peer's NodeId. Unique (case-insensitive). |
| `Address` | – | `host:port` of the peer's listener. Present = this broker pulls from the peer. |
| `Serve` | `true` | The peer may pull from this broker. A peer needs `Address` or `Serve: true`. |
| `SharedSecrets` | `[]` | Per-peer secrets; replace the group secrets for this peer. |
| `Tls.Enabled` | `PeerLink.Tls.Enabled` | TLS for the outgoing connection to this peer. |
| `Tls.PinnedSha256` | `[]` | SHA-256 of the peer's SubjectPublicKeyInfo or certificate (64 hex digits, colons/spaces allowed). A match replaces chain verification. Needs TLS. |
| `Tls.CertificateIdentity` | `urn:monstermq:node:<NodeId>` | Accepted identity instead (exact URI SAN or DNS SAN). |
| `Tls.ServerName` | – | TLS SNI only. |
| `Tls.RequireClientCert` | `false` | Require a client certificate from this peer (needs `ClientAuth` `REQUEST` or `REQUIRED`). |
| `Tls.InsecureSkipVerify` | `false` | Do not verify the peer's certificate; the pull direction then counts as unauthenticated unless a shared secret is used. |
| `Receive.Include` / `Receive.Exclude` | `["#"]` / `[]` | Topic filters for records accepted from this peer. |
| `Interest` | `INHERIT` | `OFF`: no interest routing on this link, in either direction. |
| `RedundancyPartner` | `false` | The peer is the other host of this broker's redundant WinCC OA system. See [WinCC OA redundant pairs](#wincc-oa-redundant-pairs). Edge only. |

### 4.11 Validation

Startup fails (fail-closed) when, among others:

- a peer has neither `Address` nor `Serve: true`, or two peers share a NodeId;
- no peer other than this broker is configured;
- a direction is not authenticated: a serving peer needs TLS with a client
  certificate (`ClientAuth: REQUIRED`, or `REQUEST` with `RequireClientCert`)
  or a shared secret; a pulled peer needs TLS with `TrustStorePath`, a pin or
  a shared secret (or `InsecureSkipVerify` plus a secret), unless
  `AllowUnauthenticatedPeers` is set;
- secrets or pins are used without TLS in that direction;
- a numeric value is out of range (`Fetch.MaxWaitMs` vs. `KeepAliveSeconds`,
  `Log.MaxBytes` vs. `MaxRecordBytes`, `Receive.MaxFrameBytes` vs.
  `Fetch.MaxBytes`, …);
- `Interest.Enabled` is set with more than 64 consumers (peers with `Serve`),
  or an `Interest` value is out of range (`FlushMs` < 1, `MaxScanPerFetch`
  < 1024, `MaxFilterBytes` outside 1..32768, `MaxFiltersPerPeer` < 1,
  `Unknown` not `ALL`/`NONE`, `Peers[].Interest` not `INHERIT`/`OFF`).

Startup warnings: `AllowUnauthenticatedPeers` set; group secrets with more than
two brokers; `Tls.TrustStorePath` equal to the MQTT TCPS truststore; retained
store `MEMORY` with `Snapshot.Mode: OFF`; `Runtime.MemoryLimitMB` below
2.2 × `Log.MaxBytes` + 150 MiB; no `Peers` entry matches this host; devices,
bridges or host monitoring that would duplicate or loop (see
[Loop guards](#8-loop-guards)).

---

## 5. Retained messages

- A forwarded retained message is written to the consumer's own retained
  store (memory, SQLite, PostgreSQL, MongoDB or WinCC OA), whatever store the
  source uses. An empty retained payload deletes the topic on the consumer too.
- In DB stores the replicated values are written in batches (one flush per
  received batch); until a flush, new subscribers can briefly see the old
  value.
- **Snapshot `FILL`** fills only topics that are absent locally, so it never
  overwrites a newer local value. It runs on first contact and after the
  source restarted.
- **Resync**: `POST /peerlink/v1/resync?source=<NodeId>` (loopback only)
  fetches the source's retained messages again and overwrites local values
  that are more than 1 s older (NEWER).
- Active-active conflicts resolve by arrival order: on each broker the
  retained message applied last wins. Clients publishing the same retained
  topic on both brokers at the same time can leave them with different values
  until the topic is published again.

### WinCC OA redundant pairs

With `RetainedStoreType: WINCCOA`, retained messages are `MMQRetained`
datapoints. In a redundant WinCC OA system, WinCC OA already replicates those
datapoints between the two hosts, so the broker must not write a forwarded
retained message a second time. Mark the other host as `RedundancyPartner`:

```yaml
NodeId: edge-oa-1                   # edge-oa-2 on the other host
PeerLink:
  Enabled: true
  Tls: { Enabled: true, AutoGenerate: true }
  SharedSecrets: ["<base64 of 32 random bytes, same on both hosts>"]
  Log: { DrainOnShutdownMs: 5000 }
  Peers:
    - { NodeId: edge-oa-1, Address: "oa-host-a:1890", RedundancyPartner: true }
    - { NodeId: edge-oa-2, Address: "oa-host-b:1890", RedundancyPartner: true }
```

The link then runs in **`oaRetained`** mode when all of these hold:

1. the peer is marked `RedundancyPartner: true` (set it on both hosts; each
   side decides from its own entry);
2. both brokers use `RetainedStoreType: WINCCOA`;
3. both report the same, non-empty WinCC OA system name.

In `oaRetained` mode a forwarded retained message updates only the receiver's
in-memory view, and no retained snapshot is offered. After a restart each host
loads `MMQRetained`, which WinCC OA kept in sync. The decision is logged at
INFO (`peerlink: oaRetained decision`) and shown per link in the status
(`oaRetained`).

Without `RedundancyPartner`, for example two independent WinCC OA projects
(even with the same system name) or distributed systems, the receiver writes
its own `MMQRetained`. A peer marked `RedundancyPartner` that does not qualify
logs one WARN: `RedundancyPartner set but the link is not oaRetained`, with the
reason (`peer retained store class is DB`, `WinCC OA systems differ`).

More on WinCC OA specifics (namespace, writes on the passive host, store
behaviour): `winccoa/README.md`, section "PeerLink for redundant pairs".

---

## 6. Delivery guarantees (RPO)

PeerLink is not synchronous replication: a PUBACK means the local broker
accepted the message, not that a peer has it. With the link up on a LAN, the
data at risk is the replication lag.

| Event | Result |
|---|---|
| Connection drop, both brokers running | No loss and no duplicates (resume by offset), while the backlog fits into the source's log |
| Consumer graceful restart | No loss and no duplicates; missing retained values come back through the snapshot |
| Consumer crash | Records applied after the last commit, at most one batch, are delivered again (at least once) |
| Source graceful stop | MQTT listeners close first (MQTT 5 clients get reason 0x8B and can fail over), bridges and scripts stop, then the source waits up to `Log.DrainOnShutdownMs` for connected consumers. What it could not serve is logged (`shutdownUnserved`, `uncapturedAtShutdown`). |
| Source crash | Records not yet pulled are lost; the consumer counts `sourceResets` and a lower bound in `resetLostLowerBound` |
| Consumer down longer than the log holds | The oldest records are dropped and counted on both sides (`lostTotal`, `gapLostTotal`) |

QoS 2 is not exactly-once across a consumer crash. No loss is silent: every
drop is counted in the status.

---

## 7. Security

1. **Network filter**: `Listener.AllowedNetworks` is checked before TLS.
2. **Pre-auth limit**: `Listener.MaxPreAuthPerIp` limits handshakes per IP.
3. **mTLS**: identity is the URI SAN `urn:monstermq:node:<NodeId>` (or
   `Peers[].Tls.CertificateIdentity`); the trust anchor is a dedicated peer CA.
4. **Pins**: `PinnedSha256` replaces chain verification for that peer.
5. **Shared secrets**: an HMAC challenge-response bound to the TLS 1.3 session
   (exporter), so a secret is never sent and cannot be replayed on another
   connection.
6. **Handshake checks**: a broker refuses itself (`self_connection`), a NodeId
   it does not expect (`unknown_peer`, `wrong_node`), a peer with
   `Serve: false` (`not_allowed`), and a second instance claiming the same
   NodeId (`duplicate_node`).
7. Refusals are logged as ERROR; with authentication configured, the reason is
   not sent to the remote side.

---

## 8. Loop guards

PeerLink never forwards a replica again, but other components can turn a
replica into a new publish, which is then forwarded like any other:

- Never point an MQTT bridge, inbound or outbound, at a peer broker.
- Assign every device that publishes into the broker (MQTT bridges with
  inbound subscriptions, WinCC UA/OA bridges, RTSP cameras, scripts) to one
  broker's `NodeId`. With a config store the brokers share (`ConfigStoreType:
  WINCCOA`, or one PostgreSQL/MongoDB database), a device with `local` or `*`
  runs on every broker and its output arrives twice.
- Outbound-only MQTT bridges are the exception: run them on every broker
  (`*`) with `Receive.BridgeOutbound: false` (the default), so each bridge
  forwards exactly its own broker's publishes. A broker with
  `BridgeOutbound: true` must not also run such bridges.
- Redfish gateways ignore `NodeId`: enable Redfish on one broker only, or add
  `redfish/#` to `Capture.Exclude`.
- Keep `{NodeId}` in `HostMonitoring.BaseTopic` (the default).
- An archive group that writes into a database shared by several brokers
  belongs to one broker, or set `Receive.Archive: false`.
- External clients that republish what they receive: set
  `Receive.MarkReplicas: true` so they can filter on `mmq-peer-src`, or
  `Capture.EchoSuppressMs`.
- Shared subscription groups need members on every broker.

At startup the broker logs a WARN for devices that run on every broker under a
shared config store, Redfish gateways, bridges whose remote host is a peer,
and a host-monitoring topic without `{NodeId}`.

---

## 9. Sizing

`Log.MaxBytes` (default 256 MiB) bounds the log. A 200-byte record (topic,
client id and payload) takes about 224 bytes, so the default holds about 1.2
million records, about 60 s of outage at 20,000 msg/s. The status reports the
remaining `capacitySeconds` at the current publish rate. Size the log for the
longest consumer outage that must be bridged without loss.

While the log is full the process can use about twice `MaxBytes`. Set
`Runtime.MemoryLimitMB` to at least 2.2 × `Log.MaxBytes` + 150 MiB, or lower
`Log.MaxBytes` on small devices (for example 64 MiB on a Raspberry Pi with
1 GB RAM).

With interest routing, each log record carries an 8-byte consumer mask, and
the source holds about 100–200 bytes per (peer, filter). Measured on an Apple
M-series laptop (re-measure on the target hardware): capturing a publish costs
about 100 ns with routing off, 38 ns for a publish no peer wants (no
allocation), 53 ns at 10 % interest and 185 ns at 100 % interest (1k–10k
filters, half wildcards, 2 consumers). End to end, 100 % interest runs at the
same speed and bytes as without routing; at 10 % interest a backlog drains
4.6–5.5 times faster and transfers 10 times fewer bytes, because skipped
records cost neither log memory, network nor apply.

Use the same `MaxMessageSize` on all linked brokers. A larger message than the
receiver accepts is dropped there (`dropped{size}`).

---

## 10. Monitoring

### 10.1 Status endpoint

```bash
curl -s http://127.0.0.1:1890/peerlink/v1/status
```

Served on the peer port to loopback clients, and over TLS to mTLS-authenticated
peers. A broker that only pulls binds `127.0.0.1:<Listener.Port>` for it.
Requests with an `Origin` header or a non-loopback `Host` are refused (browser
guard), so use `curl` with `127.0.0.1` or `localhost`.

| Section | Main fields |
|---|---|
| `log` | `epoch`, `lso`, `leo`, `lwm`, `records`, `bytes`, `maxBytes`, `capacitySeconds`, `appended{client,inline,will}`, `evictedUnread`, `evictedBy`, `captureDropped`, `echoSuppressed`, `uncapturedAtShutdown` |
| `admission` | `accepted`, `refusedNetwork`, `refusedBusy`, `refusedPlaintext`, `tlsFailures`, `authFailures{code}` |
| `consumers[]` (peers pulling from this broker) | `nodeId`, `state` (`NEVER_CONNECTED`, `CONNECTED`, `DISCONNECTED`), `remote`, `committed`, `lag`, `lostTotal`, `servedRecords`, `snapshotServed`, `shutdownUnserved`, `oaRetained`, `topicRootMismatch`, `retainedClassMismatch`, `interest` |
| `sources[]` (peers this broker pulls from) | `nodeId`, `address`, `state` (`STOPPED`, `BACKOFF`, `DIALING`, `HANDSHAKE`, `SNAPSHOT`, `STREAMING`), `lagRecords`, `injected`, `retainOnly`, `dupSkipped`, `dropped{malformed,size_source,namespace,filtered,size,expired,stale,will_superseded}`, `gapLostTotal`, `sourceResets`, `resetLostLowerBound`, `retainedDiverged`, `snapshotFilled`, `clockSkewMs`, `rttMs`, `applyDelayMs{p50,p99,p99_9}`, `lastError`, `oaRetained`, `interest` |
| `interest` (top level, with interest routing) | `interestSkipped`, `interestMatched`, `sparseBatches`, `volatileDropped`, `persistentExpired`, `interestBacklogDiscarded`, `interestRejected`, `interestOverLimit`, `deltasReceived`, `local{filters,generation,rejected}` |

With interest routing, each consumer has an `interest` object: `state`
(`UNKNOWN` before the first snapshot or after this source restarted, `LIVE`,
`DISCONNECTED`), `mode` (`FILTERED`; `ALL` while unknown with `Unknown: ALL`
or over `MaxFiltersPerPeer`; `NONE` while unknown with `Unknown: NONE`),
`filters`, `filtersPersistent`, `snapshotGeneration`, `lastSnapshotAt`,
`instanceId`. Each source has `interest{active, deltasSent, snapshotsSent}`;
`active` is true when the link agreed on interest routing. The top-level
counters are this node's: `interestSkipped`/`interestMatched` count publishes
captured for no peer / at least one peer, `sparseBatches` the batches that
skipped records, `local` is this node's own announced filter set.
`interestBacklogDiscarded` counts log records no longer kept for a peer after
its persistent interest expired; that is not delivery loss.

`retainedClassMismatch` is informational: replication works across different
retained store types.

`POST /peerlink/v1/resync?source=<NodeId>` (loopback only) starts a NEWER
retained resync from that source (see [Retained messages](#5-retained-messages)).

`Broker.metrics` reports the records injected and served as `messageBusIn`
and `messageBusOut`. With WinCC OA native mode, the status is also published as
the native `peerLink` status object.

The same document is available over GraphQL as `peerLink.status`, together
with the configured peers and the state of their links, for the dashboard's
PeerLink page:

```graphql
{ peerLink { enabled nodeId listen tls brokerType brokerVersion protocolVersion peers {
    nodeId address pull serve interest pullState serveState remote lastError
    brokerType brokerVersion protocolVersion source consumer } } }
```

`pull` means this broker dials the peer and receives its messages (`pullState`
is the `sources[]` state), `serve` means the peer dials this broker and
receives this broker's messages (`serveState` is the `consumers[]` state).
`source` and `consumer` are the matching status entries. The query uses the
normal GraphQL authentication instead of the loopback guard.

Each broker announces its type (`FULL` for MonsterMQ Core, `EDGE` for the
edge broker) and build version in the handshake. `brokerType`,
`brokerVersion` and `protocolVersion` on `peerLink` describe this broker; on a
peer they are what the peer announced in its last handshake, or null before
the first one. The PeerLink protocol version is `major.minor` from the
preamble, currently `1.0`. Brokers refuse a peer with another major version;
another minor version links. The status document carries the same values as
`brokerType`, `brokerVersion`, `protocolVersion` and, per link,
`peerBrokerType`, `peerBrokerVersion`, `peerProtocolVersion`.

### 10.2 Log messages

All PeerLink log lines start with `peerlink:`. Connects and decisions are INFO,
data loss and configuration hints WARN, identity and protocol errors ERROR.
Common messages:

| Message | Meaning / action |
|---|---|
| `consumer connected` / `streaming from source` | Link is up (INFO). |
| `configured consumer never connected; it pins the log` | A peer allowed to pull (`Serve`) has not connected within `Log.NeverConnectedWarnSec`. Until it does, records are kept for it until the log limits evict them. Harmless if the peer just starts later; otherwise check its config and network. Logged once. |
| `TopicRoot differs from the consumer's` / `... source's` | The WinCC OA namespaces differ; both roots are filtered. Logged once. |
| `RedundancyPartner set but the link is not oaRetained` | See [WinCC OA redundant pairs](#wincc-oa-redundant-pairs). Logged once. |
| `records lost before resume (source log overflow)` / `consumer resumes after a gap` | The consumer was away longer than the log holds. Run a resync if retained values matter. |
| `source restarted (new epoch)` | The source crashed or restarted; `resetLostLowerBound` estimates the loss. |
| `handshake refused` | Identity, secret or configuration mismatch; `code` and `reason` name it (ERROR, rate-limited). |
| `clock skew` | Clocks differ by more than 1 s; synchronise with NTP. |

---

## 11. Limitations

- The `$SYS` counters `messages/received` and `packets/received` include the
  replicas a broker applied.
- A snapshot (`FILL`) after a consumer restart can bring back a retained value
  that was deleted on that consumer while the source was unreachable.
- In a mesh, a snapshot also carries retained values the source itself
  received from other peers (harmless with `FILL`).
- A resync snapshot has no tombstones: values the source deleted are not
  removed on the consumer. After an outage longer than the log, run the
  resync, then clear or republish the remaining topics by hand.
- Retained values from snapshots and archive rows of replicas are dated with
  the source's clock. Synchronise the brokers with NTP; a difference above
  1 s is logged (`clockSkewMs`).
- A network client whose CONNECT username is not valid UTF-8 is forwarded
  without its username (`log.usernameStripped`).
- With a `WINCCOA` retained store, concurrent retained publishes of one topic
  from different clients are not serialized with their capture, so the two
  brokers can keep different values until the topic is published again.
- Interest routing: a publish on the source right after a client subscribes
  on the consumer is forwarded only once the subscription reached the source
  (`FlushMs` plus half the round trip). Retained values are not affected; they
  come from the replicated retained store.
- Interest routing: a `#` filter on the consumer (archive group `Default`,
  Redfish, an HMI) makes the peer want everything; see
  [Interest routing](#interest-routing).
- Interest routing: of the redundancy standby components only MQTT bridge
  devices are announced. A bridge with `"redundancy": "HOT_STANDBY"` or
  `"COLD_STANDBY"` in its config announces its outbound local topics, also
  while it is stopped, so a takeover finds the data already replicated. The
  key only drives this announcement; the bridge itself still runs as before.

---

## 12. Interoperability with MonsterMQ Core

MonsterMQ Core (the Kotlin/Vert.x broker) implements the same protocol and the same
`PeerLink` keys, so Go and MonsterMQ Core brokers can be linked in any combination.
Differences:

- MonsterMQ Core has no WinCC OA retained store; it always announces the
  retained class `DB` and never uses `oaRetained`. It does not know
  `Peers[].RedundancyPartner` and fails startup on that key, so a config file
  shared between both brokers must not contain it.
- Default `MaxMessageSize`: 1 MiB on Edge, `TCP.MaxMessageSizeKb` 512 on
  MonsterMQ Core. Align them.
- MonsterMQ Core refuses PeerLink together with clustering (`-cluster`) or
  the Kafka message bus.
- Interest routing works in both directions between Go and MonsterMQ Core brokers,
  with the same status layout.
