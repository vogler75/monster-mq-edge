# MonsterMQ Edge · Federation and recovery

[Manual](README.md) · Edge 0.1.22-dev

## When to use PeerLink

Use PeerLink between Core and Edge, two standalone Core nodes or two Edge nodes when the receiving broker should apply published messages locally. A source retains a bounded log in RAM. Consumers pull batches and commit offsets. The link carries topic, payload, publisher information, QoS, retain, timestamps, remaining expiry and supported MQTT 5 properties. It does not transfer session ownership, users, configuration or entire history tables.

A replica travels one hop. For three brokers needing every publication, connect each pair. A chain stops after the first hop. Never add an MQTT bridge to the same peer pair. Keep one owner for each external input and avoid archiving the same message twice in a shared database.

## Two-way PeerLink with mutual TLS

Merge this fragment into each broker's YAML. Change the top-level `NodeId` to `site-b` on the second host. The entry for the current host is ignored. Use a dedicated peer CA and a unique certificate per host with both client and server usage and URI SAN `urn:monstermq:node:site-a` or `urn:monstermq:node:site-b`. Replace example hostnames and provision the files before enabling.

```yaml
NodeId: site-a
PeerLink:
  Enabled: true
  Listener: {Port: 1890}
  Tls:
    Enabled: true
    CertPath: "certs/peer-{NodeId}.pem"
    KeyPath: "certs/peer-{NodeId}.key"
    TrustStorePath: certs/peer-ca.pem
    ClientAuth: REQUIRED
  Capture:
    Include: ["plant/#"]
    Exclude: ["plant/private/#", "monstermq/hmi/sync/#"]
  Peers:
    - {NodeId: site-a, Address: "site-a.example.org:1890"}
    - {NodeId: site-b, Address: "site-b.example.org:1890"}
```

`Address` means this broker pulls from that peer. `Serve: true` permits that peer to pull from this broker. For one-way A to B, A lists B with `Serve: true` and no address. B lists A with A's address and `Serve: false`. A shared secret bound to TLS or peer certificate pins are alternative authentication arrangements. Keep secret lists private and allow overlap when rotating keys. Check unknown keys, node identity and trust configuration if startup fails.

## PeerLink filters, performance and failure modes

- Narrow `Capture.Include` and `Capture.Exclude` at the source. System topics beginning with `$` stay local. An explicit exclusion list replaces the default HMI exclusion, so preserve it where needed. `Peers[].Receive` further restricts inbound topics.
- `Receive.Bus` affects internal consumers such as subscriptions over the web APIs. `Receive.Archive` controls group ingestion. `Receive.Queue` controls offline queuing. `Receive.BridgeOutbound` defaults to false to reduce loops. `MarkReplicas` can add a source identifier for downstream applications.
- Interest routing can cut traffic when only a few filters match. It must be negotiated on both ends. A default archive filter of `#` can request everything. A new subscription can miss live traffic before its interest reaches the source. Retained updates and clears have separate forwarding behavior.
- Match message size and frame limits on both ends. Estimate log coverage from usable log bytes divided by incoming bytes per second, including metadata. Also check the record count limit. A 256 MiB budget at 4 MiB/s holds at most about 64 seconds before overhead or other limits.
- Inspect `GET /peerlink/v1/status` on the peer listener from loopback with an appropriate TLS client. Check `capacitySeconds`, `lagRecords`, `lostTotal`, `gapLostTotal`, `sourceResets` and `lastError`. Compare both directions. Use `peerLink` in GraphQL for dashboard status.

A network outage can be recovered by offset while the source log still contains the missing records. A consumer crash may replay uncommitted records. A source crash loses unpulled in-memory records. A full log evicts old records. A local MQTT PUBACK cannot guarantee replication. Track event IDs at the application boundary.

A `FILL` snapshot restores missing retained topics. A manual `POST /peerlink/v1/resync?source=site-a` on the receiving broker can replace older local values. Review clocks and conflicting updates before using it. Snapshots do not convey deletion tombstones. Reconcile stale retained data separately and use an archive or application replay for historical gaps.

## Edge failover boundaries

PeerLink forwards publications between independent Edge or Core brokers. A subscriber that fails over must establish or resume a session on the destination. Replication only queues messages for eligible sessions that exist there. Use stable IDs, reconnect backoff and an explicit application recovery strategy for gaps. With `SharedSubscriptions: SKIP`, put worker group members on every publishing broker. Enabling delivery on peers can process a job in multiple groups.

Keep `{NodeId}` in `HostMonitoring.BaseTopic` and give each shared input device one owner. A native WinCC OA namespace may be excluded from capture. The `RedundancyPartner` peer field is specific to Edge and must be omitted in a Core configuration.

## Related guides

- [PeerLink YAML settings](yaml-peerlink.md)
- [PeerLink](../peerlink.md)
