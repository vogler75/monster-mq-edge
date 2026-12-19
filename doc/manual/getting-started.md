# MonsterMQ Edge · Installation and first connection

[Manual](README.md) · Edge 0.1.22-dev

## Edge starter configuration and launch commands

Save the following as `edge-lab.yaml`. It binds the test services to IPv4 loopback. The web settings are explicit because an Edge `GraphQL` block enables only the ports present with positive values.

```yaml
NodeId: edge-lab
TCP: {Enabled: true, Address: "127.0.0.1", Port: 1883}
WS: {Enabled: true, Address: "127.0.0.1", Port: 1884}
TCPS: {Enabled: false}
WSS: {Enabled: false}
NATS: 0
DefaultStoreType: SQLITE
SQLite: {Path: ./data/monstermq.db}
GraphQL:
  Enabled: true
  Address: "127.0.0.1"
  Port: 4000
  TLSPort: 0
RestApi: {Enabled: true}
Dashboard: {Enabled: true}
```

Run the standalone executable from a directory with writable data storage.

```sh
./monstermq-edge -version
./monstermq-edge -config edge-lab.yaml
```

On Windows use `.\monstermq-edge.exe -config edge-lab.yaml`. Omitting `-config` selects built-in defaults, even if a file named `config.yaml` is present in the working directory. `-log-level DEBUG` overrides the configured level. `-dashboardPath` points at a built dashboard directory. MQTT over WebSocket in this example uses `ws://127.0.0.1:1884/mqtt`. The GraphQL playground is at `/playground`.

## Edge listener defaults

| Endpoint | Built-in setting | How to enable or change it |
|---|---|---|
| MQTT TCP | On, 1883 | `TCP.Enabled`, `TCP.Address` and `TCP.Port` |
| TLS, WS and WSS | Off, ports 8883, 1884 and 8884 respectively | Use the corresponding listener object and configure TLS where applicable |
| NATS | Off | Set numeric `NATS` and `NATSAddress` |
| Web services | HTTP 4000 and HTTPS 4443 if the entire GraphQL block is absent | In an explicit block supply `Port` or `TLSPort`, or both. The dashboard, REST, MCP and HMI can share the web listener. |
| MCP | Off | Enable `MCP.Enabled` or `Features.Mcp` for `/mcp` |
| Prometheus API | Off | `Prometheus.Enabled` and `Prometheus.Port`, normally 3001 |
| Redfish | Off | Enable `Redfish.Enabled` or `Features.Redfish`. Review `Redfish.Port`, initially 8000. |
| Redis protocol | Off | Enable the feature and listener, default port 6379 |
| Kafka protocol | Device controlled | Enable the feature and create a server device, normally on port 9092 |
| PeerLink | Off | `PeerLink.Enabled`, listener normally 1890 |

## Edge builds, containers and service deployment

Use the Go version in `go.mod` (Go 1.26 in this snapshot), Python 3.9+ and Node.js with npm for a dashboard build. Check out [Edge](https://github.com/vogler75/monster-mq-edge) and the [dashboard](https://github.com/vogler75/monster-mq-dashboard) next to one another with the latter named `dashboard`. Run these commands from the Edge repository root.

```sh
python make.py build --binary
./bin/monstermq-edge -config edge-lab.yaml
```

Make targets `build-arm64`, `build-armv7` and `build-amd64` produce Linux builds. Match architecture to the target OS. The standalone binary embeds the dashboard and uses pure Go SQLite. Native WinCC OA embedding is a separate build.

For `rocworks/monstermq-edge`, mount the configuration read-only at `/etc/monstermq/config.yaml`. Inside the container set listener addresses to `0.0.0.0`, publish only the necessary host ports and restrict host bindings. Set `SQLite.Path` to `/data/monstermq.db` and mount writable persistent storage at `/data`. The container runs as a non-root user. A host loopback address inside a container refers to that container. Check certificate and HMI paths in the same filesystem namespace.

For a service installation, inspect the service's command line and working directory. Use absolute paths to the active configuration, certificates and database. Confirm the service user can read the certificate chain and write the database directory. After a controlled restart, verify the same `NodeId` and previously saved devices.

## Verify MQTT delivery on MonsterMQ Edge

Use a disposable broker on an isolated network. The starter profile omits authentication. Install the Mosquitto client utilities on the test machine. Start the subscriber in one terminal and wait for the connection before publishing from a second terminal.

```sh
mosquitto_sub -h 127.0.0.1 -p 1883 -V mqttv5 -t 'lab/+/temperature' -v -C 1
```

```sh
mosquitto_pub -h 127.0.0.1 -p 1883 -V mqttv5 -q 1 -t lab/oven1/temperature -m '21.5' -r
```

Expect `lab/oven1/temperature 21.5`. Running the subscriber again should immediately replay the retained value. With the web API enabled, compare three independent reads after the broker has processed the message.

```sh
curl -fsS 'http://127.0.0.1:4000/api/v1/topics/lab/oven1/temperature?retained&raw'
curl -fsS 'http://127.0.0.1:4000/api/v1/topics/lab/oven1/temperature?raw'
curl -fsS 'http://127.0.0.1:4000/api/v1/topics/lab/%2B/temperature'
```

The first request reads retained bytes. The second requires a matching last-value store. The third returns matching values as JSON. Publish `22.0` without `-r`. The retained read should still return `21.5` while the last-value read advances to `22.0`. To clear only this test topic's retained value, send an empty retained publication.

```sh
mosquitto_pub -h 127.0.0.1 -p 1883 -t lab/oven1/temperature -r -n
```

## Identify a running MonsterMQ Edge node

Open the dashboard at `http://127.0.0.1:4000/`. The following request uses the default GraphQL path. The POSIX shell examples assume the isolated starter profile. For protected instances supply an authorized bearer token over HTTPS.

```sh
curl -fsS http://127.0.0.1:4000/graphql -H 'Content-Type: application/json' \
  --data '{"query":"{ brokers { nodeId version isCurrent userManagementEnabled anonymousEnabled enabledFeatures } }"}'
```

Edge reports `local` in `brokers.nodeId`. Query `{ brokerConfig { nodeId } }` for the configured identity, such as `edge-lab`. Use that stable ID for device placement. A device assigned to `local` or `*` can run on multiple hosts sharing a configuration store. A feature in `enabledFeatures` indicates capability. Check the associated listener, enabled device, connection status and traffic separately. A GraphQL HTTP 200 can contain top-level `errors` or a mutation result with `success: false`.

## Related guides

- [Users, ACLs and TLS](security.md)
- [MQTT delivery and sessions](mqtt.md)
- [YAML for listeners, security and storage](yaml-runtime.md)
