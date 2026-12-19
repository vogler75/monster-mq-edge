# MonsterMQ Edge · YAML for services and feature flags

[Manual](README.md) · Edge 0.1.22-dev

Paths use dots for nesting and `[]` for an item in a YAML sequence. Use nested mappings in the file. An em dash means unset, optional, conditional or no fixed value documented. Defaults are for omitted settings in this snapshot. Treat schema-only entries as compatibility notes. Verify effective behavior on the installed build. Keep credentials and key files private.

Edge overlays YAML onto built-ins. Unknown keys outside PeerLink may be ignored. Inside PeerLink the parser rejects unknown keys even while disabled. The listener reference shows applicable fields. Feature switches default off. HMI, MCP, Redfish and GenAI also check their own Enabled setting. Redis requires both switches.

1. With the entire GraphQL block omitted, HTTP uses 4000 and HTTPS uses 4443. Inside an explicit block an omitted port is zero and disables that listener.
2. MaxQueueMessages defaults to 1000 for memory and zero for persistent queues.

## MonsterMQ Edge configuration · GraphQL

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `GraphQL.Enabled` | boolean | `true` | Start the management web server. |
| `GraphQL.Address` | string | `0.0.0.0` | HTTP bind address. |
| `GraphQL.Port` | integer 0–65535 | `4000 or 0¹` | HTTP port. Supply explicitly when the GraphQL block is present. |
| `GraphQL.TLSPort` | integer 0–65535 | `4443 or 0¹` | HTTPS port. Supply explicitly when the GraphQL block is present. |
| `GraphQL.TLSAddress` | string | `0.0.0.0` | HTTPS bind address. |
| `GraphQL.RequireHTTPSFromOutside` | boolean | `false` | Require HTTPS for external connections, allowing plain HTTP only from localhost |
| `GraphQL.KeyStorePath` | string | — | PEM certificate chain path for this listener or shared TLS configuration. |
| `GraphQL.KeyPath` | string | — | Path to TLS private key (defaults to SSL.KeyPath or data/server.key) |
| `GraphQL.KeyStorePassword` | string | — | Compatibility field. The PEM server key loader does not decrypt keys with this password. |

## MonsterMQ Edge configuration · Dashboard

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `Dashboard.Enabled` | boolean | `true` | Enable serving the web dashboard UI |
| `Dashboard.Path` | string | — | Filesystem path to override dashboard files for live UI development. Leave empty to serve from embedded bundle. |
| `Dashboard.Branding.Brand` | `monstermq`, `nexusmq`, `MonsterMQ`, `NexusMQ` | — | Logo and favicon pack shipped with the dashboard (case-insensitive). |
| `Dashboard.Branding.ProductName` | string | — | Replaces every "MonsterMQ" in titles, header, menu, login page and page text (including "MonsterMQ Edge/Core"), e.g. "WinCCMQ". |
| `Dashboard.Branding.DashboardName` | string | — | Name in the About dialog. Defaults to "&lt;ProductName&gt; Dashboard". |
| `Dashboard.Branding.Tagline` | string | — | Subtitle in the About dialog. |

## MonsterMQ Edge configuration · RestApi

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `RestApi.Enabled` | boolean | `true` | Serve /api/v1 on the GraphQL HTTP listener. |

## MonsterMQ Edge configuration · HMI

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `HMI.Enabled` | boolean | `false` | Activate HMI project hosting. Also check Features.Hmi. |
| `HMI.Path` | string | `./data/hmi` | Filesystem directory for hosted projects. |
| `HMI.MountPath` | string | `/hmi` | Web route for HMI projects. |
| `HMI.SyncEnabled` | boolean | `true` | Enable MQTT-based file synchronization for HMI assets. |
| `HMI.SyncBaseTopic` | string | `monstermq/hmi/sync` | Base topic prefix for HMI synchronization channels. |

## MonsterMQ Edge configuration · MCP

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `MCP.Enabled` | boolean | `false` | Enable the Model Context Protocol (MCP) server mounted at /mcp. |

## MonsterMQ Edge configuration · Prometheus

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `Prometheus.Enabled` | boolean | `false` | Enable Prometheus metrics exporter HTTP server |
| `Prometheus.Port` | integer 1–65535 | `3001` | Port for Prometheus metrics HTTP endpoint |
| `Prometheus.Address` | string | `0.0.0.0` | Bind address for the Prometheus HTTP endpoint, e.g. 127.0.0.1 for loopback only |
| `Prometheus.RawQueryLimit` | integer ≥ 1 | `10000` | Maximum number of raw records returned for fine-grained sub-minute step queries |

## MonsterMQ Edge configuration · RedisServer

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `RedisServer.Enabled` | boolean | `false` | Enable Redis protocol adapter |
| `RedisServer.Host` | string | `0.0.0.0` | Network interface to bind to |
| `RedisServer.Port` | integer 0–65535 | `6379` | Redis port (default: 6379) |
| `RedisServer.RequireAuth` | boolean | `true` | Require authentication via AUTH command |
| `RedisServer.DefaultDb` | integer ≥ 0 | `0` | Default logical Redis DB index |
| `RedisServer.SetRetained` | boolean | `false` | Set MQTT RETAIN flag when writing via SET command |
| `RedisServer.PublishQos` | integer 0–2 | `0` | MQTT QoS level for SET publications |
| `RedisServer.KeysLimit` | integer ≥ 1 | `10000` | Maximum keys returned by KEYS command |

## MonsterMQ Edge configuration · Features

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `Features.MqttClient` | boolean | `false` | Enable the outbound MQTT bridge client manager. |
| `Features.WinCCUa` | boolean | `false` | Enable the WinCC Unified bridge (GraphQL or Open Pipe transports). |
| `Features.WinCCOa` | boolean | `false` | Enable the WinCC Open Architecture bridge (GraphQL/WebSocket transport). |
| `Features.DeviceImportExport` | boolean | `false` | Enable generic device configuration export/import GraphQL operations. |
| `Features.VirtualTopicTrees` | boolean | `false` | Enable virtual MQTT topic trees (virtual namespaces mapped onto canonical topics). |
| `Features.Mcp` | boolean | `false` | MCP feature flag. Check MCP.Enabled and the listener separately. |
| `Features.Hmi` | boolean | `false` | Enable HTML/JS HMI hosting feature toggle. |
| `Features.Redfish` | boolean | `false` | Enable DMTF Redfish REST API feature toggle. |
| `Features.RtspCamera` | boolean | `false` | Enable RTSP camera stream snapshot capture and round-robin publishing. |
| `Features.PythonScripts` | boolean | `false` | Enable standalone Python/Starlark scripting engine. |
| `Features.GenAi` | boolean | `false` | Enable Generative AI provider connections and AI assistant features. |
| `Features.Kafka` | boolean | `false` | Enable the Kafka client bridge (KAFKA-Client devices: MQTT ↔ Kafka). |
| `Features.RedisServer` | boolean | `false` | Redis-compatible protocol listener on port 6379 |
| `Features.KafkaServer` | boolean | `false` | Enable the Kafka protocol server (Kafka-Server devices: Kafka clients ↔ MQTT streams). |

## MonsterMQ Edge configuration · GenAI

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `GenAI.Enabled` | boolean | `false` | Enable Generative AI providers and AI assistant features |
| `GenAI.Assistant.Provider` | `gemini`, `claude`, `openai`, `ollama`, `llamacpp`, `openrouter` | `gemini` | AI provider used by the assistant |
| `GenAI.Assistant.Model` | string | Provider-dependent | Edge falls back to `gemini-2.5-flash` for Gemini, `claude-3-7-sonnet-20250219` for Claude, `gpt-4o` for OpenAI and `llama3` for Ollama. For llama.cpp and OpenRouter, set the assistant or provider model. Verify availability with your provider. |
| `GenAI.Assistant.Temperature` | number 0.0–2.0 | `0.7` | Sampling temperature (0.0 to 2.0, lower = more deterministic, higher = creative) |
| `GenAI.Assistant.DocsPath` | string | `docs` | Local path to markdown documentation directory for RAG context |
| `GenAI.Providers.Gemini.ApiKey` | string | — | Google Gemini API key (e.g. '${GEMINI_API_KEY}') |
| `GenAI.Providers.Gemini.Endpoint` | string | — | Custom OpenAI-compatible Gemini base URL, e.g. a gateway/proxy (default: https://generativelanguage.googleapis.com/v1beta/openai) |
| `GenAI.Providers.Claude.ApiKey` | string | — | Anthropic API key (e.g. '${ANTHROPIC_API_KEY}') |
| `GenAI.Providers.Claude.Endpoint` | string | — | Custom Anthropic base URL, e.g. a gateway/proxy (default: https://api.anthropic.com. Falls back to ANTHROPIC_BASE_URL) |
| `GenAI.Providers.OpenAI.ApiKey` | string | — | OpenAI API key (e.g. '${OPENAI_API_KEY}') |
| `GenAI.Providers.OpenAI.Endpoint` | string | — | Custom OpenAI-compatible endpoint URL (e.g. http://localhost:8080/v1) |
| `GenAI.Providers.OpenAI.TimeoutSeconds` | integer | — | HTTP request timeout in seconds |
| `GenAI.Providers.Ollama.BaseUrl` | string | `http://localhost:11434` | Ollama HTTP endpoint URL |
| `GenAI.Providers.Ollama.TimeoutSeconds` | integer | `120` | HTTP request timeout in seconds |
| `GenAI.Providers.LlamaCpp.Endpoint` | string | — | llama.cpp server endpoint (e.g. http://localhost:8080/v1) |
| `GenAI.Providers.LlamaCpp.Model` | string | — | Default model name |
| `GenAI.Providers.LlamaCpp.ApiKey` | string | — | Optional API Key |
| `GenAI.Providers.LlamaCpp.TimeoutSeconds` | integer | — | HTTP timeout in seconds |
| `GenAI.Providers.OpenRouter.Type` | `chat`, `decision` | `chat` | Provider operational type: 'chat' for conversational LLMs or 'decision' for System-1 decision models (e.g. Jev) |
| `GenAI.Providers.OpenRouter.ApiKey` | string | — | OpenRouter API key (e.g. '${OPENROUTER_API_KEY}') |
| `GenAI.Providers.OpenRouter.Model` | string | — | Default model name (e.g. 'anthropic/claude-3.5-sonnet' or 'typesafe/jev-1.13') |
| `GenAI.Providers.OpenRouter.Endpoint` | string | `https://openrouter.ai/api/v1` | OpenRouter endpoint URL (default: https://openrouter.ai/api/v1) |
| `GenAI.Providers.OpenRouter.TimeoutSeconds` | integer | `60` | HTTP request timeout in seconds |

## MonsterMQ Edge configuration · PythonScripts

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `PythonScripts.WorkerPoolSize` | integer ≥ 1 | `4` | Number of concurrent worker threads for script execution. |
| `PythonScripts.QueueBufferSize` | integer ≥ 16 | `1024` | Buffer capacity for pending script execution tasks. |
| `PythonScripts.DefaultTimeoutMs` | integer ≥ 10 | `200` | Default timeout in milliseconds per script execution. |

## MonsterMQ Edge configuration · WinCCOaNative

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `WinCCOaNative.Enabled` | boolean | `false` | Enable the native WinCC OA embedding features. |
| `WinCCOaNative.Namespace` | boolean | `false` | Expose &lt;TopicRoot&gt;/&lt;SystemsName&gt;/&lt;system&gt;/&lt;TagsName&gt;\|&lt;TypesName&gt; topics, validated subscriptions and typed writes. |
| `WinCCOaNative.TopicRoot` | string | `winccoa` | First topic level(s) of the native namespace, e.g. winccoa or plant/oa. The status topic is &lt;TopicRoot&gt;/&lt;SystemsName&gt;/&lt;system&gt;. |
| `WinCCOaNative.TagsName` | string | `tags` | Topic level for tag access: &lt;TopicRoot&gt;/&lt;SystemsName&gt;/&lt;system&gt;/&lt;TagsName&gt;/&lt;dp&gt;/... |
| `WinCCOaNative.TypesName` | string | `types` | Topic level for access through the datapoint type: &lt;TopicRoot&gt;/&lt;SystemsName&gt;/&lt;system&gt;/&lt;TypesName&gt;/&lt;dpt&gt;/&lt;dp&gt;/... |
| `WinCCOaNative.SystemsName` | string | `systems` | Topic level before every system name: &lt;TopicRoot&gt;/&lt;SystemsName&gt;/&lt;system&gt;/... |
| `WinCCOaNative.TopicDpNames` | `HASH`, `NAME` | `HASH` | Datapoint names of the topics branch: HASH = MMQTopic_k&lt;hash of the topic&gt;, NAME = MMQTopic_&lt;topic&gt; with characters not allowed in datapoint names (and %) as %XX (hex). Names over 128 characters fall back to the hash. All brokers of a distributed system must use the same naming. |
| `WinCCOaNative.TopicsName` | string | `topics` | Topic level for MQTT topics kept in MMQTopic datapoints and replicated through WinCC OA: &lt;TopicRoot&gt;/&lt;SystemsName&gt;/&lt;system&gt;/&lt;TopicsName&gt;/&lt;topic&gt;. |
| `WinCCOaNative.LocalShortcut` | boolean | `true` | Also offer the local system without the system part: &lt;TopicRoot&gt;/&lt;TagsName&gt;/..., &lt;TopicRoot&gt;/&lt;TypesName&gt;/..., status on &lt;TopicRoot&gt;. |
| `WinCCOaNative.EchoPolicy` | `BROKER_TAG`, `NO_SOURCE` | `BROKER_TAG` | How values written through MQTT are echoed to native subscribers. |
| `WinCCOaNative.QueryMaxRows` | integer 100–1000000 | `10000` | Row limit of one dpQuery issued by a WINCCOA store, used for wildcard reads, topic search and browse. |
| `WinCCOaNative.WriteBatchMs` | integer 0–60000 | `10` | Collect dpSet writes over this window in milliseconds into one bulk dpSet call. 0 sends each write immediately in a single dpSet. |

## MonsterMQ Edge configuration · Redfish

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `Redfish.Enabled` | boolean | `false` | Enable the Redfish service. Check the feature gate too. |
| `Redfish.Port` | integer 0–65535 | `8000` | Port for standalone Redfish REST server. Set to 0 to mount on main GraphQL port. |
| `Redfish.Address` | string | `0.0.0.0` | Bind address for the standalone Redfish REST server, e.g. 127.0.0.1 for loopback only. Ignored when mounted on the GraphQL port. |
| `Redfish.MountPath` | string | `/redfish/v1` | HTTP URL prefix for Redfish REST API. |
| `Redfish.DefaultChassisId` | string | `EdgeNode` | Chassis identifier exposed by Redfish. |
| `Redfish.DefaultSystemId` | string | `edge-node` | System identifier exposed by Redfish. |
| `Redfish.DefaultManagerId` | string | `monstermq-edge` | Manager identifier exposed by Redfish. |
| `Redfish.AnonymousEnabled` | boolean | `true` | Allow anonymous Redfish access. |

## MonsterMQ Edge configuration · HostMonitoring

| YAML path | Type or values | Default | Purpose |
|---|---|---|---|
| `HostMonitoring.Enabled` | boolean | `false` | Enable host monitoring to periodically publish CPU, memory, and disk stats to MQTT. |
| `HostMonitoring.BaseTopic` | string | `nodes/{NodeId}/host` | The topic format to publish metrics to. Replaces {NodeId} or {node_id}. |
| `HostMonitoring.IntervalSeconds` | integer ≥ 1 | `10` | The frequency in seconds to collect and publish stats. |
| `HostMonitoring.QoS` | integer 0–2 | `0` | The MQTT QoS level to publish messages with (0, 1, or 2). |

## Related guides

- [YAML for listeners, security and storage](yaml-runtime.md)
- [PeerLink YAML settings](yaml-peerlink.md)
