# MonsterMQ Edge · MQTT 5

Edge accepts MQTT 5, 3.1.1 and 3.1 on the same MQTT listeners. Choose the protocol in the client. The broker reads the protocol level in CONNECT. For a first connection see [Edge startup](manual/getting-started.md). For general QoS, offline queues and reconnect tests see [MQTT delivery and sessions](manual/mqtt.md).

## Configure an Edge listener

Merge these settings into a local test configuration. This fragment restricts MQTT TCP to IPv4 loopback. Web services and other listeners have their own addresses.

```yaml
TCP:
  Enabled: true
  Address: "127.0.0.1"
  Port: 1883
MaxMessageSize: 1048576
AllowRootWildcardSubscription: true
```

Edge uses a listener object and measures `MaxMessageSize` in **bytes**. Core uses a numeric TCP port and measures `MqttTcpServer.MaxMessageSizeKb` in KiB. When forwarding between brokers, check the smaller limit and allow room for the topic, headers and properties as well as payload bytes.

## What the client can negotiate

Inspect CONNACK after connecting. These are the Edge 0.1.22-dev engine defaults. Only the packet size in this table is a top-level YAML setting.

| Capability | Edge behavior |
|---|---|
| Maximum Packet Size | A positive `MaxMessageSize` sets the inbound packet limit advertised by Edge. The default is 1 MiB. The client can set its own receive limit in CONNECT. |
| Receive Maximum | Edge advertises 1024 concurrent QoS 1/2 publishes. The client's Receive Maximum controls the opposite direction. |
| Topic Alias Maximum | Edge advertises 65535. Establish an alias using the full topic before using it alone. Establish it again after reconnecting. |
| Maximum QoS | Up to QoS 2. A subscription can request a lower delivery level. |
| Subscription identifiers | A subscriber can associate incoming messages with matching filters using numeric identifiers. |
| Shared subscriptions | Supported on Edge. See the worker example below. |

The broker can omit properties whose MQTT 5 defaults already describe its capabilities. Check the granted QoS or failure code in each SUBACK. A successful connection alone does not grant access to every topic.

## Share a workload across MQTT clients

Start these subscribers in separate terminals against the isolated test broker. The shell quotes preserve the literal dollar sign. Use different client IDs and the same group and filter.

```sh
mosquitto_sub -h 127.0.0.1 -V mqttv5 -i worker-a -q 1 -v -t '$share/workers/lab/+/temperature'
```

```sh
mosquitto_sub -h 127.0.0.1 -V mqttv5 -i worker-b -q 1 -v -t '$share/workers/lab/+/temperature'
```

Once both are subscribed, publish from a third terminal.

```sh
mosquitto_pub -h 127.0.0.1 -V mqttv5 -q 1 -t lab/oven1/temperature -m '21.5'
```

Edge selects one member of the matching group for each publication. A separate ordinary subscription to `lab/+/temperature` still receives the message. Disconnect one worker and publish again to verify that the remaining worker receives it. Design for QoS retries and avoid assuming strict alternation.

- Never set No Local on a shared subscription. Edge rejects that combination.
- A shared group belongs to the broker serving it. With [PeerLink](peerlink.md), check `PeerLink.Receive.SharedSubscriptions` before placing workers across hosts.
- Core 1.8.37 rejects shared subscriptions. Check the target broker before migrating workers.

## Retained replay, expiry and request/reply

| Client option | How to use it |
|---|---|
| No Local | On an ordinary subscription, suppress messages published by the same client. |
| Retain Handling | Use 0 for normal retained replay, 1 for replay only on a new subscription, or 2 to skip replay. |
| Retain As Published | Preserve the incoming retain bit on live forwarding. Test retained replay separately. |
| Clean Start and Session Expiry Interval | Reconnect with the same client ID and Clean Start false before the nonzero expiry interval ends. Inspect Session Present. |
| Message Expiry Interval | Bound the useful lifetime of a particular publication in seconds. Session expiry controls a different lifetime. |
| Response Topic and Correlation Data | Subscribe to the response topic first. Have the responder return the correlation bytes. Apply a request timeout. |

For a bridge that needs MQTT 5 properties, set `protocolVersion: 5` in the [MQTT client configuration](manual/integrations.md). A 3.1.1 connection cannot transport those properties. Check topic rewrites when routing responses.

## Diagnose rejected messages

Check the [user and ACL settings](manual/security.md), the filter, MQTT version and granted subscription options. A root wildcard may be disabled by `AllowRootWildcardSubscription`. An MQTT 5 disconnect with reason `0x96` can indicate a publish or delivery rate limit. For slow consumers, inspect the [per-client buffers](manual/yaml-runtime.md) and queue depth before raising limits.
