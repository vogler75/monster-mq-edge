# MonsterMQ Edge · GraphQL input objects

[Manual](README.md) · Edge 0.1.22-dev

See [GraphQL operations](graphql.md) for how to read these signatures and [application examples](applications.md) for executable requests.

## MonsterMQ Edge · ChatMessage

```text
role: String!
content: String!
```

## MonsterMQ Edge · CreateAclRuleInput

```text
username: String!
topicPattern: String!
canSubscribe: Boolean
canPublish: Boolean
priority: Int
```

## MonsterMQ Edge · CreateArchiveGroupInput

```text
name: String!
topicFilter: [String!]!
retainedOnly: Boolean = false
lastValType: MessageStoreType!
archiveType: MessageArchiveType!
databaseConnectionName: String
redisDbNumber: Int
payloadFormat: PayloadFormat = DEFAULT
lastValRetention: String
archiveRetention: String
purgeInterval: String
queueType: String = "MEMORY"
queueSize: Int = 100000
bulkSize: Int = 4000
bulkTimeoutMs: Long = 1000
queueDiskPath: String = "data/queue"
lastValReadOnly: Boolean = false
archiveReadOnly: Boolean = false
```

## MonsterMQ Edge · CreateDatabaseConnectionInput

```text
name: String!
type: DatabaseConnectionType!
url: String!
username: String
password: String
database: String
schema: String
```

## MonsterMQ Edge · CreateUserInput

```text
username: String!
password: String!
enabled: Boolean
canSubscribe: Boolean
canPublish: Boolean
isAdmin: Boolean
```

## MonsterMQ Edge · DeviceInput

```text
name: String!
namespace: String!
nodeId: String!
config: JSON
enabled: Boolean
type: String
createdAt: String
updatedAt: String
```

## MonsterMQ Edge · GenAiProviderInput

```text
type: String!
model: String
apiKey: String
endpoint: String
serviceVersion: String
baseUrl: String
temperature: Float
maxTokens: Int
enabled: Boolean
```

## MonsterMQ Edge · HmiConfigInput

```text
urlPath: String
isMain: Boolean
title: String
description: String
entryPoint: String
```

## MonsterMQ Edge · HmiInput

```text
name: String!
nodeId: String
enabled: Boolean
config: HmiConfigInput!
```

## MonsterMQ Edge · KafkaClientConfigInput

```text
bootstrapServers: String = "localhost:9092"
groupId: String = "monstermq-subscriber"
payloadFormat: KafkaPayloadFormat = DEFAULT
extraConsumerConfig: JSON
reconnectDelayMs: Long = 5000
destinationTopicPrefix: String
topicKeyRegex: String
topicKeyReplacement: String
inboundEnabled: Boolean = true
outboundEnabled: Boolean = false
outboundTopicFilters: [String!] = []
outboundKafkaTopic: String
extraProducerConfig: JSON
outboundTopicKeyRegex: String
outboundTopicKeyReplacement: String
```

## MonsterMQ Edge · KafkaClientInput

```text
name: String!
namespace: String!
nodeId: String!
enabled: Boolean = true
config: KafkaClientConfigInput!
```

## MonsterMQ Edge · KafkaServerInput

```text
name: String!
namespace: String!
nodeId: String!
enabled: Boolean = true
host: String = "0.0.0.0"
port: Int = 9092
advertisedHost: String
advertisedPort: Int
storeType: String
streams: [KafkaStreamMappingInput!]!
```

## MonsterMQ Edge · KafkaStreamMappingInput

```text
streamName: String!
topicFilter: String!
retentionHours: Int = 168
storeType: String
allowWrite: Boolean = true
```

## MonsterMQ Edge · MqttClientAddressInput

```text
mode: String!
remoteTopic: String!
localTopic: String!
removePath: Boolean = true
qos: Int = 0
noLocal: Boolean = false
retainHandling: Int = 0
retainAsPublished: Boolean = false
messageExpiryInterval: Long
contentType: String
responseTopicPattern: String
payloadFormatIndicator: Boolean = false
userProperties: [UserPropertyInput!]
```

## MonsterMQ Edge · MqttClientConnectionConfigInput

```text
brokerUrl: String!
username: String
password: String
clientId: String = "monstermq-client"
cleanSession: Boolean = true
keepAlive: Int = 60
reconnectDelay: Long = 5000
connectionTimeout: Long = 30000
addresses: [MqttClientAddressInput!]
bufferEnabled: Boolean = false
bufferImplementation: String = "MONSTER"
bufferSize: Int = 5000
persistBuffer: Boolean = false
deleteOldestMessages: Boolean = false
sslVerifyCertificate: Boolean = true
protocolVersion: Int = 4
sessionExpiryInterval: Long
receiveMaximum: Int
maximumPacketSize: Long
topicAliasMaximum: Int
tlsCaCertPath: String
tlsClientCertPath: String
tlsClientKeyPath: String
tlsClientKeyPassword: String
tlsClientKeyFormat: String = "PEM"
tlsAlpnProtocols: [String!]
tlsServerName: String
```

## MonsterMQ Edge · MqttClientInput

```text
name: String!
namespace: String!
nodeId: String!
enabled: Boolean = true
config: MqttClientConnectionConfigInput!
```

## MonsterMQ Edge · PublishInput

```text
topic: String!
payload: String!
format: DataFormat = JSON
qos: Int = 0
retained: Boolean = false
```

## MonsterMQ Edge · RedfishMappingConfigInput

```text
topicPrefix: String
topicFilters: [String!]!
chassisId: String
defaultReadingType: String
defaultReadingUnits: String
thresholds: RedfishThresholdsInput
jsonSchema: JSON!
```

## MonsterMQ Edge · RedfishThresholdsInput

```text
upperCaution: Float
upperCritical: Float
lowerCaution: Float
lowerCritical: Float
```

## MonsterMQ Edge · RtspCameraConfigInput

```text
url: String!
transport: RtspTransport = TCP
h264DecodeMode: RtspH264DecodeMode = FULL
topicPrefix: String!
mode: RtspCaptureMode = CONTINUOUS
intervalMs: Int = 1000
slots: Int = 5
triggerTopic: String
retain: Boolean = true
qos: Int = 0
publishMetadata: Boolean = true
```

## MonsterMQ Edge · RtspCameraInput

```text
name: String!
nodeId: String!
enabled: Boolean = true
config: RtspCameraConfigInput!
```

## MonsterMQ Edge · ScriptConfigInput

```text
language: String! = "starlark"
script: String!
triggerType: ScriptTriggerType! = TOPIC
topicFilters: [String!]! = []
triggerOnChangeOnly: Boolean = false
timerIntervalMs: Int = 0
instanceMode: ScriptInstanceMode! = SINGLETON
timeoutMs: Int = 200
description: String
```

## MonsterMQ Edge · ScriptInput

```text
name: String!
namespace: String! = "script"
nodeId: String! = "local"
enabled: Boolean = true
config: ScriptConfigInput!
```

## MonsterMQ Edge · SetPasswordInput

```text
username: String!
password: String!
```

## MonsterMQ Edge · TopicDataInput

```text
topic: String!
value: String
```

## MonsterMQ Edge · UnsModelerAiRunInput

```text
prompt: String
documentBase64: String
documentName: String
selection: [UnsModelerSelectionItemInput!]
allowBeyondSelection: Boolean
topicMode: String
archiveGroup: String
topicFilters: [String!]
maxTopics: Int
topicData: [TopicDataInput!]
```

## MonsterMQ Edge · UnsModelerConfigInput

```text
direction: UnsModelerDirection!
approvalMode: UnsModelerApprovalMode
systemPrompt: String
aiMaxSteps: Int
aiTimeoutSec: Int
aiTokenBudget: Int
redundancy: UnsModelerRedundancy
unsRoot: String
allowWrite: Boolean
topicDefaults: String
payloadDefaults: String
oaPrefix: String
flowEnabled: Boolean
oaArchiveEnabled: Boolean
oaArchiveGroup: String
```

## MonsterMQ Edge · UnsModelerDeviceInput

```text
name: String!
namespace: String
nodeId: String
enabled: Boolean = true
config: UnsModelerConfigInput!
```

## MonsterMQ Edge · UnsModelerSelectionItemInput

```text
kind: String!
system: String
type: String!
datapoint: String
path: String
pattern: String
```

## MonsterMQ Edge · UpdateAclRuleInput

```text
id: String!
username: String
topicPattern: String
canSubscribe: Boolean
canPublish: Boolean
priority: Int
```

## MonsterMQ Edge · UpdateArchiveGroupInput

```text
name: String!
topicFilter: [String!]
retainedOnly: Boolean
lastValType: MessageStoreType
archiveType: MessageArchiveType
databaseConnectionName: String
redisDbNumber: Int
payloadFormat: PayloadFormat
lastValRetention: String
archiveRetention: String
purgeInterval: String
queueType: String
queueSize: Int
bulkSize: Int
bulkTimeoutMs: Long
queueDiskPath: String
lastValReadOnly: Boolean
archiveReadOnly: Boolean
```

## MonsterMQ Edge · UpdateDatabaseConnectionInput

```text
name: String!
type: DatabaseConnectionType
url: String
username: String
password: String
database: String
schema: String
```

## MonsterMQ Edge · UpdateUserInput

```text
username: String!
enabled: Boolean
canSubscribe: Boolean
canPublish: Boolean
isAdmin: Boolean
```

## MonsterMQ Edge · UserPropertyInput

```text
key: String!
value: String!
```

## MonsterMQ Edge · VirtualTopicBindingInput

```text
kind: VirtualTopicBindingKind!
target: String!
access: VirtualTopicAccess = READ_ONLY
```

## MonsterMQ Edge · VirtualTopicNodeInput

```text
id: ID!
parentId: ID
segment: String!
description: String
binding: VirtualTopicBindingInput
```

## MonsterMQ Edge · VirtualTopicTreeInput

```text
schemaVersion: Int!
id: ID!
name: String!
rootPath: String!
description: String
enabled: Boolean = true
nodes: [VirtualTopicNodeInput!]!
```

## MonsterMQ Edge · WinCCOaAddressInput

```text
query: String!
topic: String!
description: String
answer: Boolean = false
retained: Boolean = false
```

## MonsterMQ Edge · WinCCOaClientInput

```text
name: String!
namespace: String!
nodeId: String!
enabled: Boolean = true
config: WinCCOaConnectionConfigInput!
```

## MonsterMQ Edge · WinCCOaConnectionConfigInput

```text
graphqlEndpoint: String
websocketEndpoint: String
username: String
password: String
token: String
reconnectDelay: Long = 5000
connectionTimeout: Long = 10000
messageFormat: WinCCOaMessageFormat = JSON_ISO
transformConfig: WinCCOaTransformConfigInput
addresses: [WinCCOaAddressInput!]
```

## MonsterMQ Edge · WinCCOaTransformConfigInput

```text
removeSystemName: Boolean = true
convertDotToSlash: Boolean = true
convertUnderscoreToSlash: Boolean = false
regexPattern: String
regexReplacement: String
```

## MonsterMQ Edge · WinCCUaAddressInput

```text
type: WinCCUaAddressType!
topic: String!
description: String
retained: Boolean = false
nameFilters: [String!]
includeQuality: Boolean = false
systemNames: [String!]
filterString: String
pipeTagMode: String = "SINGLE"
tagName: String
jsonPath: String
timestampJsonPath: String
timestampFormat: String
```

## MonsterMQ Edge · WinCCUaClientInput

```text
name: String!
namespace: String!
nodeId: String!
enabled: Boolean = true
config: WinCCUaConnectionConfigInput!
```

## MonsterMQ Edge · WinCCUaConnectionConfigInput

```text
dataAccessMode: WinCCUaDataAccessMode = GRAPHQL
graphqlEndpoint: String
websocketEndpoint: String
trustAllCertificates: Boolean = false
username: String
password: String
pipePath: String
reconnectDelay: Long = 5000
connectionTimeout: Long = 10000
messageFormat: String = "JSON_ISO"
transformConfig: WinCCUaTransformConfigInput
```

## MonsterMQ Edge · WinCCUaTransformConfigInput

```text
convertDotToSlash: Boolean = true
convertUnderscoreToSlash: Boolean = false
regexPattern: String
regexReplacement: String
```

## Related guides

- [Applications and automation](applications.md)
- [GraphQL operations and custom scalars](graphql.md)
- [GraphQL enumerations](graphql-enums.md)
- [GraphQL result types and nested operations](graphql-results.md)
