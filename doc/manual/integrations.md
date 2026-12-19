# MonsterMQ Edge · Integrations and protocol bridges

[Manual](README.md) · Edge 0.1.22-dev

## MQTT client bridges

Enable `Features.MqttClient`. Create one bridge per broker pair on one side only. Prefer a single outbound mapping for the first test. Give each bridge a unique remote client ID. The following operations create a disabled bridge, then add a mapping. Supply the actual owning node and a TLS URL such as `ssl://upstream.example.org:8883`. Configure any credentials privately before enabling the bridge.

```graphql
mutation StageBridge($node: String!, $url: String!) {
  mqttClient {
    create(input: {
      name: "lab_upstream", namespace: "lab", nodeId: $node, enabled: false,
      config: {
        brokerUrl: $url, clientId: "lab-upstream-01",
        protocolVersion: 5, sslVerifyCertificate: true,
        cleanSession: true, keepAlive: 60
      }
    }) { success errors }
  }
}
```

```graphql
mutation AddRoute {
  mqttClient {
    addAddress(deviceName: "lab_upstream", input: {
      mode: "PUBLISH", localTopic: "lab/oven1/temperature",
      remoteTopic: "site1/oven1/temperature", qos: 1
    }) { success errors }
  }
}
```

Inspect `mqttClients(name: "lab_upstream")` and the effective topic mapping. Enable the bridge with `mqttClient.toggle`. Watch the remote topic while publishing locally. `PUBLISH` sends local messages upstream. `SUBSCRIBE` receives from a remote topic or filter. Verify path removal and namespace handling with two different leaves before mapping an entire subtree.

Set `protocolVersion` explicitly to 4 for MQTT 3.1.1 or 5 for MQTT 5. For a private CA use `tlsCaCertPath`. For client authentication, set `tlsClientCertPath`, `tlsClientKeyPath` and `tlsClientKeyFormat` as appropriate. For a PKCS12 client bundle use the certificate path and bundle password. `tlsServerName` controls the server identity. Keep certificate verification enabled and verify the service user can read the files.

Decide what should happen during an upstream outage. Review `bufferEnabled`, `bufferImplementation`, `bufferSize`, `persistBuffer` and `deleteOldestMessages`. Test disconnect, overflow, reconnect and restart with sequence numbers. Bound the backlog and allow for expiry. No Local reduces echoes on supported MQTT 5 subscriptions. Two bridges or a second forwarding mechanism between the same brokers can still create loops.

## NATS, Redis and Kafka protocol access

| Access path | How to configure it | Test and limitations |
|---|---|---|
| Native NATS | Set top-level `NATS: 4222`. Zero disables it. | Subscribe to `lab.*.temperature` in NATS and publish to `lab/oven1/temperature` in MQTT. `.` maps to `/`, `*` to `+` and `>` to `#`. Test names containing literal dots carefully. |
| [Redis protocol server](../redis-server.md) | Enable `Features.RedisServer` and `RedisServer.Enabled`. Set `Host`, `Port` and `RequireAuth` explicitly. | Map a unique `redisDbNumber` to an archive group. Test `SELECT`, `GET` and Pub/Sub with one MQTT topic. Verify `SetRetained` and `PublishQos` before sending commands. Limit scans with `KeysLimit`. |
| Kafka protocol server | Enable `Features.KafkaServer` and create a server device via `kafkaServer`. Configure bind and advertised host/port, streams and retention. | Use one stream per test filter. Verify clients can reach the advertised address. Test Fetch first with `allowWrite: false`. Check produce authorization, record keys and offsets before enabling writes. |
| Kafka client bridge | Enable `Features.Kafka`. Set bootstrap servers, group ID, payload format and direction on a Kafka client device. | Consume a test partition and verify the MQTT topic. For outbound traffic limit `outboundTopicFilters` and check the destination Kafka topic and record key. |

These interfaces implement selected protocol features. Check the commands or operations your client needs before replacing a dedicated server. Secure each listener independently and limit network reachability. A Kafka client device connects to an external cluster. A Kafka server device accepts connections from Kafka applications.

For Kafka bridge data exchange, `DEFAULT` uses a broker envelope. `JSON` carries an envelope with topic and metadata. `TEXT` and `BINARY` use record keys for topic routing and carry simpler payloads. Validate null keys, prefixing, rewrite expressions, timestamps and non-UTF-8 data with the selected client. Keep directional filters disjoint.

```graphql
mutation StageKafkaReader($node: String!) {
  kafkaServer {
    add(input: {
      name: "lab_streams", namespace: "lab", nodeId: $node, enabled: false,
      host: "127.0.0.1", port: 9092, advertisedHost: "127.0.0.1",
      streams: [{streamName: "temperatures", topicFilter: "lab/+/temperature",
                 retentionHours: 24, allowWrite: false}]
    }) { success errors }
  }
}
```

## Using NATS key-value buckets

With the NATS listener enabled, deploy an archive group with a last-value store. For example, `LabHistory` from the [history example](storage.md) appears as a JetStream KV bucket of that name. `lab.oven1.temperature` corresponds to MQTT `lab/oven1/temperature`. Configure the NATS CLI context to use this broker and an authorized account before testing.

```sh
nats kv ls
nats kv get LabHistory lab.oven1.temperature
nats kv watch LabHistory 'lab.*.temperature'
```

A watch delivers an initial snapshot and then live updates. A KV put becomes a retained MQTT publication, so it can also update other matching groups and consumers. Manage bucket definitions through archive groups. The KV interface exposes last values. Use the broker archive API for telemetry history. NATS headers on HPUB map to MQTT 5 user properties. A reply subject becomes a response topic, allowing a request to cross protocol boundaries.

See the [Redis server guide](../redis-server.md) to select a database, read a value and subscribe to the same MQTT channel.

## Choosing Kafka stream settings

A Kafka server stream associates `streamName` with `topicFilter`. Assign unique stream names and avoid ambiguous overlapping filters. Use `advertisedHost` and `advertisedPort` that clients can reach after the initial bootstrap connection. For each consumer group, record its offsets, compare lag with retention and verify how the client behaves when the requested offset has expired. Inspect `kafkaServers`, `kafkaConsumerGroups`, `kafkaTopicOffsets` and `kafkaMessages` in GraphQL.

A Kafka client bridge has a separate recovery path through the upstream cluster. Test a known record key, payload format and destination topic first. Only then add prefixing and regular expression rewrites. A successful connection with no traffic often means that a consumer group is already at the end of the topic, a partition belongs to another consumer or the payload format disagrees with the producer.

## Edge camera snapshots

Enable `Features.RtspCamera`. Configure an RTSP or RTSPS source, HTTP multipart MJPEG, WebSocket MJPEG or a Linux V4L2 USB camera. For RTSP choose interleaved TCP or UDP based on the network. For H.264, `FULL` keeps decoding reference frames. `KEYFRAMES_ONLY` uses IDR frames to reduce CPU usage but can make a trigger wait for the next usable frame. Test stream compatibility with actual camera settings.

```graphql
mutation StageCamera($node: String!, $url: String!) {
  rtspCamera {
    create(input: {
      name: "gate", nodeId: $node, enabled: false,
      config: {
        url: $url, topicPrefix: "cameras/gate", mode: BOTH,
        intervalMs: 2000, slots: 3, publishMetadata: true
      }
    }) { success errors }
  }
}
```

Set `node` to the owning broker ID. For Linux USB, a possible `url` is `v4l2:///dev/video0?width=1280&height=720&format=MJPEG`. Verify the capture node with `v4l2-ctl --list-devices` and `v4l2-ctl -d /dev/video0 --list-formats-ext`. Choose MJPEG or YUYV. Grant the service device access and pass the device into a container if applicable. Prefer a stable path under `/dev/v4l/by-id/`. Native V4L2 does not support a Pi CSI camera directly.

After enabling the device, inspect `cameras/gate/status` for a connection. `CONTINUOUS` publishes periodically. `TRIGGERED` responds to `cameras/gate/trigger` or a snapshot mutation. `BOTH` enables both paths. Relative to `cameras/gate` the broker publishes the following data.

| Topic suffix | Contents |
|---|---|
| `capture/frames/1` through `capture/frames/3` | Rotating JPEG slots in this example. Append `/meta` for metadata. |
| `capture/latest` | Pointer with current slot, picture and metadata topic names |
| `capture/latest/pic` and `capture/latest/meta` | Latest image and metadata |
| `capture/snapshot/pic` and `capture/snapshot/meta` | Triggered snapshot and metadata |

```sh
curl -fsS -o gate.jpg 'http://127.0.0.1:4000/api/v1/topics/cameras/gate/capture/latest/pic?raw'
```

Check JPEG size against message limits. Exclude image topics from broad historical archives and peer capture unless image retention is intended. A disconnected camera can leave an older retained image. Check metadata timestamps and access permissions before displaying it.

## Edge WinCC and UNS modeler

Enable `Features.WinCCUa` for Unified tag and alarm subscriptions. Select GraphQL/WebSocket or local Open Pipe. Enable `Features.WinCCOa` for an OA client subscribing to `dpQueryConnectSingle`. Inspect the namespace, address topic and transformed datapoint name together. Test one scalar value before enabling broad queries. Names transformed into the same MQTT path can overwrite each other's last value.

The embedded `WCCOAmmq` manager can use the native OA namespace, native browsing, datapoint-backed stores and `dpGetPeriod` history. The standalone executable cannot acquire these capabilities through a YAML change alone. With a native `WINCCOA` default store, plan for volatile queue and metrics storage. Verify namespace ownership, echo policy, query limits and write batching with a non-production datapoint.

The UNS modeler requires the native WinCC OA manager and maps between MQTT and WinCC OA. Check `unsModelerSchema` and `unsModelerValidate`. Select `WINCCOA_TO_UNS` or `MQTT_TO_WINCCOA`, review the root, naming rules, payload defaults and write permissions. Start with `REVIEW` approval and writes disabled. Verify the proposed model, owner and redundancy mode before activating it.

## Edge host telemetry

```yaml
HostMonitoring:
  Enabled: true
  BaseTopic: "nodes/{NodeId}/host"
  IntervalSeconds: 10
  QoS: 0
```

Subscribe to `nodes/edge-lab/host/#` with the starter node ID. Host resource measurements describe the machine. Broker metrics describe messaging and client activity. Keep their sampling rates and archive retention independent.

## Related guides

- [Persistence and history](storage.md)
- [YAML for services and feature flags](yaml-services.md)
- [GraphQL input objects](graphql-inputs.md)
- [Kafka client bridge](../kafka-client.md)
- [Kafka Protocol Server](../kafka-server.md)
- [NATS Protocol Server](../nats.md)
- [Redis Protocol Server](../redis-server.md)
