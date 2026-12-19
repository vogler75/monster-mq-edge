# MonsterMQ Edge · GraphQL result types and nested operations

[Manual](README.md) · Edge 0.1.22-dev

See [GraphQL operations](graphql.md) for how to read these signatures and [application examples](applications.md) for executable requests.

## MonsterMQ Edge · AclRuleInfo

```text
id: String!
username: String!
topicPattern: String!
canSubscribe: Boolean!
canPublish: Boolean!
priority: Int!
createdAt: String
```

## MonsterMQ Edge · AggregatedResult

```text
columns: [String!]!
rows: [[JSON]!]!
interval: AggregationInterval!
startTime: String!
endTime: String!
topicCount: Int!
rowCount: Int!
```

## MonsterMQ Edge · ArchivedMessage

```text
topic: String!
payload: String!
format: DataFormat!
timestamp: Long!
qos: Int!
clientId: String
messageExpiryInterval: Long
contentType: String
responseTopic: String
payloadFormatIndicator: Boolean
userProperties: [UserProperty!]
```

## MonsterMQ Edge · ArchiveGroupInfo

```text
name: String!
enabled: Boolean!
deployed: Boolean!
deploymentId: String
topicFilter: [String!]!
retainedOnly: Boolean!
lastValType: MessageStoreType!
archiveType: MessageArchiveType!
databaseConnectionName: String
redisDbNumber: Int
payloadFormat: PayloadFormat!
lastValRetention: String
archiveRetention: String
purgeInterval: String
queueType: String
queueSize: Int
bulkSize: Int
bulkTimeoutMs: Long
queueDiskPath: String
createdAt: String
updatedAt: String
lastValReadOnly: Boolean!
archiveReadOnly: Boolean!
connectionStatus: [NodeConnectionStatus!]!
metrics: [ArchiveGroupMetrics!]!
metricsHistory(from: String, to: String, lastMinutes: Int): [ArchiveGroupMetrics!]!
```

## MonsterMQ Edge · ArchiveGroupMetrics

```text
messagesOut: Float!
bufferSize: Int!
timestamp: String!
```

## MonsterMQ Edge · ArchiveGroupMutations

```text
create(input: CreateArchiveGroupInput!): ArchiveGroupResult!
update(input: UpdateArchiveGroupInput!): ArchiveGroupResult!
delete(name: String!): ArchiveGroupResult!
enable(name: String!): ArchiveGroupResult!
disable(name: String!): ArchiveGroupResult!
createDatabaseConnection(input: CreateDatabaseConnectionInput!): DatabaseConnectionResult!
updateDatabaseConnection(input: UpdateDatabaseConnectionInput!): DatabaseConnectionResult!
deleteDatabaseConnection(name: String!): DatabaseConnectionResult!
```

## MonsterMQ Edge · ArchiveGroupResult

```text
success: Boolean!
message: String
archiveGroup: ArchiveGroupInfo
```

## MonsterMQ Edge · ArchiveStats

```text
minTimestamp: String
dailyCounts: [DailyCount!]!
```

## MonsterMQ Edge · Broker

```text
nodeId: String!
version: String!
userManagementEnabled: Boolean!
anonymousEnabled: Boolean!
isLeader: Boolean!
isCurrent: Boolean!
enabledFeatures: [String!]!
metrics: [BrokerMetrics!]!
metricsHistory(from: String, to: String, lastMinutes: Int): [BrokerMetrics!]!
sessions(cleanSession: Boolean, connected: Boolean, clientId: String): [Session!]!
```

## MonsterMQ Edge · BrokerConfig

```text
nodeId: String!
version: String!
clustered: Boolean!
tcpPort: Int!
wsPort: Int!
tcpsPort: Int!
wssPort: Int!
natsPort: Int!
sessionStoreType: String!
retainedStoreType: String!
configStoreType: String!
userManagementEnabled: Boolean!
anonymousEnabled: Boolean!
postgresUrl: String!
postgresUser: String!
crateDbUrl: String!
crateDbUser: String!
questDbUrl: String!
questDbUser: String!
mongoDbUrl: String!
mongoDbDatabase: String!
sqlitePath: String!
kafkaServers: String!
```

## MonsterMQ Edge · BrokerMetrics

```text
messagesIn: Float!
messagesOut: Float!
nodeSessionCount: Int!
clusterSessionCount: Int!
queuedMessagesCount: Long!
subscriptionCount: Int!
clientNodeMappingSize: Int!
topicNodeMappingSize: Int!
messageBusIn: Float!
messageBusOut: Float!
mqttClientIn: Float!
mqttClientOut: Float!
kafkaClientIn: Float!
kafkaClientOut: Float!
opcUaClientIn: Float!
opcUaClientOut: Float!
winCCOaClientIn: Float!
winCCUaClientIn: Float!
natsClientIn: Float!
natsClientOut: Float!
redisClientIn: Float!
redisClientOut: Float!
neo4jClientIn: Float!
timestamp: String!
```

## MonsterMQ Edge · CurrentUser

```text
username: String!
isAdmin: Boolean!
```

## MonsterMQ Edge · DailyCount

```text
date: String!
count: Long!
```

## MonsterMQ Edge · DashboardFile

```text
path: String!
sizeBytes: Long!
```

## MonsterMQ Edge · DatabaseConnectionInfo

```text
name: String!
type: DatabaseConnectionType!
url: String!
username: String
database: String
schema: String
readOnly: Boolean!
createdAt: String
updatedAt: String
```

## MonsterMQ Edge · DatabaseConnectionResult

```text
success: Boolean!
message: String
connection: DatabaseConnectionInfo
```

## MonsterMQ Edge · DataCatalogInstance

```text
id: String!
typeId: String!
name: String!
baseTopic: String!
properties: JSON!
createdAt: String
updatedAt: String
```

## MonsterMQ Edge · DataCatalogProposal

```text
types: [DataCatalogType!]!
instances: [DataCatalogInstance!]!
relations: [DataCatalogRelation!]!
topicsAnalyzed: Int!
summary: String
error: String
```

## MonsterMQ Edge · DataCatalogRelation

```text
sourceId: String!
targetId: String!
relationType: String!
```

## MonsterMQ Edge · DataCatalogType

```text
id: String!
namespace: String!
name: String!
description: String
structure: JSON!
topicPattern: String
createdAt: String
updatedAt: String
```

## MonsterMQ Edge · Device

```text
name: String!
namespace: String!
nodeId: String!
config: JSON
enabled: Boolean!
type: String!
createdAt: String
updatedAt: String
```

## MonsterMQ Edge · ExceptionInfo

```text
class: String!
message: String
stackTrace: String!
```

## MonsterMQ Edge · GenAiProvider

```text
name: String!
type: String!
model: String
apiKey: String
endpoint: String
serviceVersion: String
baseUrl: String
temperature: Float!
maxTokens: Int
enabled: Boolean!
source: String!
createdAt: String!
updatedAt: String!
```

## MonsterMQ Edge · GenAiProviderMutations

```text
create(name: String!, input: GenAiProviderInput!): GenAiProvider!
update(name: String!, input: GenAiProviderInput!): GenAiProvider!
delete(name: String!): Boolean!
```

## MonsterMQ Edge · GenAiQuery

```text
generate(prompt: String!, context: String, docs: [String!]): GenAiResponse!
analyzeTopics(archiveGroup: String, topicPattern: String, topicData: [TopicDataInput!], question: String!, systemPrompt: String, maxTopics: Int, maxValueLength: Int, chatHistory: [ChatMessage!]): TopicAnalysisResponse!
proposeDataCatalog(archiveGroup: String, topicPattern: String!, prompt: String, maxTopics: Int): DataCatalogProposal!
```

## MonsterMQ Edge · GenAiResponse

```text
response: String!
model: String
error: String
```

## MonsterMQ Edge · Hmi

```text
name: String!
nodeId: String!
enabled: Boolean!
config: HmiConfig!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
fileCount: Int
sizeBytes: Long
```

## MonsterMQ Edge · HmiConfig

```text
urlPath: String!
isMain: Boolean!
title: String
description: String
entryPoint: String
```

## MonsterMQ Edge · HmiMutations

```text
create(input: HmiInput!): HmiResult!
update(name: String!, input: HmiInput!): HmiResult!
delete(name: String!): HmiResult!
start(name: String!): HmiResult!
stop(name: String!): HmiResult!
toggle(name: String!, enabled: Boolean!): HmiResult!
reassign(name: String!, nodeId: String!): HmiResult!
uploadZip(name: String!, zipBase64: String!, setAsMain: Boolean): HmiResult!
```

## MonsterMQ Edge · HmiResult

```text
hmi: Hmi
success: Boolean!
message: String
```

## MonsterMQ Edge · ImportDeviceConfigResult

```text
success: Boolean!
imported: Int!
failed: Int!
total: Int!
errors: [String!]!
```

## MonsterMQ Edge · KafkaClient

```text
name: String!
namespace: String!
nodeId: String!
config: KafkaClientConfig!
enabled: Boolean!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
metrics: [KafkaClientMetrics!]!
metricsHistory(from: String, to: String, lastMinutes: Int): [KafkaClientMetrics!]!
```

## MonsterMQ Edge · KafkaClientConfig

```text
bootstrapServers: String!
groupId: String!
payloadFormat: KafkaPayloadFormat!
extraConsumerConfig: JSON
reconnectDelayMs: Long!
destinationTopicPrefix: String
topicKeyRegex: String
topicKeyReplacement: String
inboundEnabled: Boolean!
outboundEnabled: Boolean!
outboundTopicFilters: [String!]!
outboundKafkaTopic: String
extraProducerConfig: JSON
outboundTopicKeyRegex: String
outboundTopicKeyReplacement: String
```

## MonsterMQ Edge · KafkaClientMetrics

```text
messagesIn: Float!
messagesOut: Float!
timestamp: String!
```

## MonsterMQ Edge · KafkaClientMutations

```text
create(input: KafkaClientInput!): KafkaClientResult!
update(name: String!, input: KafkaClientInput!): KafkaClientResult!
delete(name: String!): Boolean!
start(name: String!): KafkaClientResult!
stop(name: String!): KafkaClientResult!
toggle(name: String!, enabled: Boolean!): KafkaClientResult!
reassign(name: String!, nodeId: String!): KafkaClientResult!
```

## MonsterMQ Edge · KafkaClientResult

```text
success: Boolean!
client: KafkaClient
errors: [String!]!
```

## MonsterMQ Edge · KafkaConsumerGroupInfo

```text
groupId: String!
topics: [String!]!
lastCommitTime: String!
lag: Long!
```

## MonsterMQ Edge · KafkaMessageInfo

```text
offset: Long!
topic: String!
partition: Int!
timestamp: String!
key: String
value: String
size: Int!
```

## MonsterMQ Edge · KafkaServerInfo

```text
name: String!
namespace: String!
nodeId: String!
enabled: Boolean!
host: String!
port: Int!
advertisedHost: String
advertisedPort: Int
storeType: String
streams: [KafkaStreamMappingInfo!]!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
status: String!
```

## MonsterMQ Edge · KafkaServerMutations

```text
add(input: KafkaServerInput!): KafkaServerResult!
update(name: String!, input: KafkaServerInput!): KafkaServerResult!
delete(name: String!): Boolean!
toggle(name: String!, enabled: Boolean!): KafkaServerResult!
reassign(name: String!, nodeId: String!): KafkaServerResult!
deleteConsumerGroup(groupId: String!): Boolean!
```

## MonsterMQ Edge · KafkaServerResult

```text
success: Boolean!
server: KafkaServerInfo
errors: [String!]!
```

## MonsterMQ Edge · KafkaStreamMappingInfo

```text
streamName: String!
topicFilter: String!
retentionHours: Int!
storeType: String
allowWrite: Boolean!
```

## MonsterMQ Edge · KafkaTopicOffsetInfo

```text
topic: String!
earliestOffset: Long!
latestOffset: Long!
```

## MonsterMQ Edge · LoginResult

```text
success: Boolean!
message: String
token: String
username: String
isAdmin: Boolean!
```

## MonsterMQ Edge · MqttClient

```text
name: String!
namespace: String!
nodeId: String!
config: MqttClientConnectionConfig!
enabled: Boolean!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
metrics: [MqttClientMetrics!]!
metricsHistory(from: String, to: String, lastMinutes: Int): [MqttClientMetrics!]!
```

## MonsterMQ Edge · MqttClientAddress

```text
mode: String!
remoteTopic: String!
localTopic: String!
removePath: Boolean!
qos: Int
noLocal: Boolean
retainHandling: Int
retainAsPublished: Boolean
messageExpiryInterval: Long
contentType: String
responseTopicPattern: String
payloadFormatIndicator: Boolean
userProperties: [UserProperty!]
```

## MonsterMQ Edge · MqttClientConnectionConfig

```text
brokerUrl: String!
username: String
clientId: String!
cleanSession: Boolean!
keepAlive: Int!
reconnectDelay: Long!
connectionTimeout: Long!
addresses: [MqttClientAddress!]!
bufferEnabled: Boolean!
bufferImplementation: String!
bufferSize: Int!
persistBuffer: Boolean!
deleteOldestMessages: Boolean!
sslVerifyCertificate: Boolean!
protocolVersion: Int
sessionExpiryInterval: Long
receiveMaximum: Int
maximumPacketSize: Long
topicAliasMaximum: Int
tlsCaCertPath: String
tlsClientCertPath: String
tlsClientKeyPath: String
tlsClientKeyPasswordSet: Boolean!
tlsClientKeyFormat: String!
tlsAlpnProtocols: [String!]
tlsServerName: String
```

## MonsterMQ Edge · MqttClientMetrics

```text
messagesIn: Float!
messagesOut: Float!
timestamp: String!
```

## MonsterMQ Edge · MqttClientMutations

```text
create(input: MqttClientInput!): MqttClientResult!
update(name: String!, input: MqttClientInput!): MqttClientResult!
delete(name: String!): Boolean!
start(name: String!): MqttClientResult!
stop(name: String!): MqttClientResult!
toggle(name: String!, enabled: Boolean!): MqttClientResult!
reassign(name: String!, nodeId: String!): MqttClientResult!
addAddress(deviceName: String!, input: MqttClientAddressInput!): MqttClientResult!
updateAddress(deviceName: String!, remoteTopic: String!, input: MqttClientAddressInput!): MqttClientResult!
deleteAddress(deviceName: String!, remoteTopic: String!): MqttClientResult!
```

## MonsterMQ Edge · MqttClientResult

```text
success: Boolean!
client: MqttClient
errors: [String!]!
```

## MonsterMQ Edge · MqttSubscription

```text
topicFilter: String!
qos: Int!
noLocal: Boolean
retainHandling: Int
retainAsPublished: Boolean
```

## MonsterMQ Edge · NodeConnectionStatus

```text
nodeId: String!
messageArchive: Boolean
lastValueStore: Boolean
error: String
timestamp: Long!
```

## MonsterMQ Edge · PeerLinkInfo

```text
enabled: Boolean!
nodeId: String!
listen: String
tls: Boolean!
brokerType: String!
brokerVersion: String!
protocolVersion: String!
peers: [PeerLinkPeer!]!
status: JSON
```

## MonsterMQ Edge · PeerLinkPeer

```text
nodeId: String!
address: String
pull: Boolean!
serve: Boolean!
interest: String!
pullState: String
serveState: String
remote: String
lastError: String
brokerType: String
brokerVersion: String
protocolVersion: String
source: JSON
consumer: JSON
```

## MonsterMQ Edge · PublishResult

```text
success: Boolean!
topic: String!
timestamp: Long!
error: String
```

## MonsterMQ Edge · PurgeResult

```text
success: Boolean!
message: String
deletedCount: Long!
purgedCount: Long!
```

## MonsterMQ Edge · RedfishMapping

```text
name: String!
nodeId: String!
enabled: Boolean!
config: RedfishMappingConfig!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
```

## MonsterMQ Edge · RedfishMappingConfig

```text
topicPrefix: String!
topicFilters: [String!]!
chassisId: String
defaultReadingType: String
defaultReadingUnits: String
thresholds: RedfishThresholds
jsonSchema: JSON!
```

## MonsterMQ Edge · RedfishResult

```text
redfish: RedfishMapping
success: Boolean!
message: String
```

## MonsterMQ Edge · RedfishSensorStatus

```text
id: String!
name: String!
chassisId: String!
topic: String!
reading: Float!
readingType: String!
readingUnits: String!
health: String!
state: String!
lastUpdated: String!
```

## MonsterMQ Edge · RedfishThresholds

```text
upperCaution: Float
upperCritical: Float
lowerCaution: Float
lowerCritical: Float
```

## MonsterMQ Edge · RetainedMessage

```text
topic: String!
payload: String!
format: DataFormat!
timestamp: Long!
qos: Int!
messageExpiryInterval: Long
contentType: String
responseTopic: String
payloadFormatIndicator: Boolean
userProperties: [UserProperty!]
```

## MonsterMQ Edge · RtspCamera

```text
name: String!
nodeId: String!
enabled: Boolean!
config: RtspCameraConfig!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
metrics: [RtspCameraMetrics!]!
metricsHistory(from: String, to: String, lastMinutes: Int): [RtspCameraMetrics!]!
```

## MonsterMQ Edge · RtspCameraConfig

```text
url: String!
transport: RtspTransport!
h264DecodeMode: RtspH264DecodeMode!
topicPrefix: String!
mode: RtspCaptureMode!
intervalMs: Int!
slots: Int!
triggerTopic: String
retain: Boolean!
qos: Int!
publishMetadata: Boolean!
```

## MonsterMQ Edge · RtspCameraDeviceMutations

```text
create(input: RtspCameraInput!): RtspCameraResult!
update(name: String!, input: RtspCameraInput!): RtspCameraResult!
delete(name: String!): Boolean!
start(name: String!): RtspCameraResult!
stop(name: String!): RtspCameraResult!
toggle(name: String!, enabled: Boolean!): RtspCameraResult!
triggerSnapshot(name: String!): RtspCameraResult!
```

## MonsterMQ Edge · RtspCameraMetrics

```text
connected: Boolean!
framesReceived: Float!
snapshotsPublished: Float!
currentSlot: Int!
lastSnapshotAt: String
lastError: String
timestamp: String!
```

## MonsterMQ Edge · RtspCameraResult

```text
success: Boolean!
camera: RtspCamera
errors: [String!]!
```

## MonsterMQ Edge · Script

```text
name: String!
namespace: String!
nodeId: String!
enabled: Boolean!
config: ScriptConfig!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
executionCount: Long
errorCount: Long
lastExecutionTime: String
lastExecutionStatus: String
recentLogs: [String!]!
```

## MonsterMQ Edge · ScriptConfig

```text
language: String!
script: String!
triggerType: ScriptTriggerType!
topicFilters: [String!]!
triggerOnChangeOnly: Boolean
timerIntervalMs: Int
instanceMode: ScriptInstanceMode!
timeoutMs: Int
description: String
```

## MonsterMQ Edge · ScriptLanguage

```text
name: String!
displayName: String!
description: String
isDefault: Boolean
documentation: String!
skill: String!
```

## MonsterMQ Edge · ScriptMutations

```text
create(input: ScriptInput!): ScriptResult!
update(name: String!, input: ScriptInput!): ScriptResult!
delete(name: String!): Boolean!
toggle(name: String!, enabled: Boolean!): ScriptResult!
start(name: String!): ScriptResult!
stop(name: String!): ScriptResult!
test(input: ScriptInput!, testTopic: String, testPayload: String, testArgs: String): ScriptTestResult!
```

## MonsterMQ Edge · ScriptPublishedMessage

```text
topic: String!
payload: String!
qos: Int!
retain: Boolean!
```

## MonsterMQ Edge · ScriptResult

```text
script: Script
success: Boolean!
errors: [String!]!
```

## MonsterMQ Edge · ScriptTestResult

```text
success: Boolean!
returnValue: String
outputMessages: [ScriptPublishedMessage!]!
logs: [String!]!
errors: [String!]!
executionTimeMs: Float!
```

## MonsterMQ Edge · Session

```text
clientId: String!
nodeId: String!
metrics: [SessionMetrics!]!
metricsHistory(from: String, to: String, lastMinutes: Int): [SessionMetrics!]!
subscriptions: [MqttSubscription!]!
cleanSession: Boolean!
sessionExpiryInterval: Long!
clientAddress: String
connected: Boolean!
queuedMessageCount: Long!
information: String
protocolVersion: Int
receiveMaximum: Int
maximumPacketSize: Long
topicAliasMaximum: Int
```

## MonsterMQ Edge · SessionMetrics

```text
messagesIn: Float!
messagesOut: Float!
connected: Boolean
lastPing: String
inFlightMessagesRcv: Int
inFlightMessagesSnd: Int
timestamp: String!
```

## MonsterMQ Edge · SessionMutations

```text
removeSessions(clientIds: [String!]!): SessionRemovalResult!
```

## MonsterMQ Edge · SessionRemovalDetail

```text
clientId: String!
success: Boolean!
error: String
nodeId: String
```

## MonsterMQ Edge · SessionRemovalResult

```text
success: Boolean!
message: String
removedCount: Int!
results: [SessionRemovalDetail!]!
```

## MonsterMQ Edge · SystemLogEntry

```text
timestamp: String!
level: String!
logger: String!
message: String!
thread: Long!
node: String!
sourceClass: String
sourceMethod: String
parameters: [String!]
exception: ExceptionInfo
```

## MonsterMQ Edge · Topic

```text
name: String!
isLeaf: Boolean!
value(format: DataFormat = JSON): TopicValue
```

## MonsterMQ Edge · TopicAnalysisResponse

```text
response: String!
topicsAnalyzed: Int!
model: String
error: String
```

## MonsterMQ Edge · TopicUpdate

```text
topic: String!
payload: String!
format: DataFormat!
timestamp: Long!
qos: Int!
retained: Boolean!
clientId: String
```

## MonsterMQ Edge · TopicUpdateBulk

```text
updates: [TopicUpdate!]!
count: Int!
timestamp: Long!
```

## MonsterMQ Edge · TopicValue

```text
topic: String!
payload: String!
format: DataFormat!
timestamp: Long!
qos: Int!
messageExpiryInterval: Long
contentType: String
responseTopic: String
payloadFormatIndicator: Boolean
userProperties: [UserProperty!]
```

## MonsterMQ Edge · UnsModelerAiEvent

```text
time: String!
kind: String!
name: String
detail: String
error: String
```

## MonsterMQ Edge · UnsModelerAiRun

```text
id: String!
status: String!
provider: String!
model: String
startedAt: String!
finishedAt: String
steps: Int!
toolCalls: Int!
inputTokens: Int!
outputTokens: Int!
error: String
applied: Boolean!
issues: [UnsModelerIssue!]!
events: [UnsModelerAiEvent!]!
```

## MonsterMQ Edge · UnsModelerAiRunResult

```text
success: Boolean!
errors: [String!]!
run: UnsModelerAiRun
```

## MonsterMQ Edge · UnsModelerConfig

```text
direction: UnsModelerDirection!
approvalMode: UnsModelerApprovalMode!
systemPrompt: String
aiMaxSteps: Int!
aiTimeoutSec: Int!
aiTokenBudget: Int!
redundancy: UnsModelerRedundancy!
unsRoot: String
allowWrite: Boolean!
topicDefaults: String
payloadDefaults: String
oaPrefix: String
flowEnabled: Boolean!
oaArchiveEnabled: Boolean!
oaArchiveGroup: String
```

## MonsterMQ Edge · UnsModelerCreatePlan

```text
types: Int!
datapoints: Int!
configWrites: Int!
excluded: Int!
```

## MonsterMQ Edge · UnsModelerCreateResult

```text
success: Boolean!
errors: [String!]!
issues: [UnsModelerIssue!]!
objects: [UnsModelerObjectResult!]!
configWrites: Int!
```

## MonsterMQ Edge · UnsModelerDevice

```text
name: String!
namespace: String!
nodeId: String!
enabled: Boolean!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
config: UnsModelerConfig!
status: UnsModelerStatus!
draft: String
applied: String
liveTopics: [UnsModelerTopicStatus!]!
aiRun: UnsModelerAiRun
createPlan: UnsModelerCreatePlan
```

## MonsterMQ Edge · UnsModelerIssue

```text
severity: UnsModelerSeverity!
path: String!
message: String!
```

## MonsterMQ Edge · UnsModelerMappingResult

```text
success: Boolean!
stored: Boolean!
document: String
errors: [String!]!
issues: [UnsModelerIssue!]!
```

## MonsterMQ Edge · UnsModelerMutations

```text
create(input: UnsModelerDeviceInput!): UnsModelerResult!
update(name: String!, input: UnsModelerDeviceInput!): UnsModelerResult!
delete(name: String!): Boolean!
toggle(name: String!, enabled: Boolean!): UnsModelerResult!
saveDraft(name: String!, document: String!): UnsModelerMappingResult!
apply(name: String!): UnsModelerMappingResult!
createInWinCCOa(name: String!): UnsModelerCreateResult!
importProposal(name: String!, document: String!, topicMode: String, archiveGroup: String, topicFilters: [String!]!, topicData: [TopicDataInput!]): UnsModelerMappingResult!
startAiRun(name: String!, input: UnsModelerAiRunInput!): UnsModelerAiRunResult!
cancelAiRun(name: String!): UnsModelerAiRunResult!
```

## MonsterMQ Edge · UnsModelerObjectResult

```text
kind: String!
name: String!
status: String!
message: String
configWrites: Int!
```

## MonsterMQ Edge · UnsModelerResult

```text
success: Boolean!
device: UnsModelerDevice
errors: [String!]!
issues: [UnsModelerIssue!]!
```

## MonsterMQ Edge · UnsModelerStatus

```text
running: Boolean!
active: Boolean!
topics: Int!
dpes: Long!
published: Long!
writes: Long!
errors: Long!
lastApplied: String
applyError: String
```

## MonsterMQ Edge · UnsModelerTopicStatus

```text
topic: String!
dpe: String!
value: String
status: Long
published: Long!
lastPublish: String
sourceTime: String
lastError: String
lastErrorAt: String
```

## MonsterMQ Edge · UserInfo

```text
username: String!
enabled: Boolean!
canSubscribe: Boolean!
canPublish: Boolean!
isAdmin: Boolean!
createdAt: String
updatedAt: String
aclRules: [AclRuleInfo!]!
```

## MonsterMQ Edge · UserManagementMutations

```text
createUser(input: CreateUserInput!): UserManagementResult!
updateUser(input: UpdateUserInput!): UserManagementResult!
deleteUser(username: String!): UserManagementResult!
setPassword(input: SetPasswordInput!): UserManagementResult!
createAclRule(input: CreateAclRuleInput!): UserManagementResult!
updateAclRule(input: UpdateAclRuleInput!): UserManagementResult!
deleteAclRule(id: String!): UserManagementResult!
```

## MonsterMQ Edge · UserManagementResult

```text
success: Boolean!
message: String
user: UserInfo
aclRule: AclRuleInfo
```

## MonsterMQ Edge · UserProperty

```text
key: String!
value: String!
```

## MonsterMQ Edge · VirtualTopicBinding

```text
kind: VirtualTopicBindingKind!
target: String!
access: VirtualTopicAccess!
```

## MonsterMQ Edge · VirtualTopicIssue

```text
code: String!
nodeId: ID
path: String
message: String!
```

## MonsterMQ Edge · VirtualTopicNode

```text
id: ID!
parentId: ID
segment: String!
description: String
binding: VirtualTopicBinding
```

## MonsterMQ Edge · VirtualTopicPreviewResult

```text
routes: [VirtualTopicRoute!]!
errors: [VirtualTopicIssue!]!
```

## MonsterMQ Edge · VirtualTopicRoute

```text
nodeId: ID!
virtualPath: String!
canonicalPath: String!
access: VirtualTopicAccess!
```

## MonsterMQ Edge · VirtualTopicTree

```text
schemaVersion: Int!
id: ID!
name: String!
rootPath: String!
description: String
enabled: Boolean!
revision: String!
nodes: [VirtualTopicNode!]!
```

## MonsterMQ Edge · VirtualTopicTreeMutationResult

```text
success: Boolean!
tree: VirtualTopicTree
appliedRevision: String
errors: [VirtualTopicIssue!]!
```

## MonsterMQ Edge · VirtualTopicValidationResult

```text
valid: Boolean!
errors: [VirtualTopicIssue!]!
warnings: [VirtualTopicIssue!]!
```

## MonsterMQ Edge · WinCCOaAddress

```text
query: String!
topic: String!
description: String!
answer: Boolean!
retained: Boolean!
```

## MonsterMQ Edge · WinCCOaArchiveGroup

```text
name: String!
dpName: String!
displayName: String!
kind: String!
```

## MonsterMQ Edge · WinCCOaClient

```text
name: String!
namespace: String!
nodeId: String!
config: WinCCOaConnectionConfig!
enabled: Boolean!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
metrics: [WinCCOaClientMetrics!]!
metricsHistory(from: String, to: String, lastMinutes: Int): [WinCCOaClientMetrics!]!
```

## MonsterMQ Edge · WinCCOaClientMetrics

```text
messagesIn: Float!
connected: Boolean!
timestamp: String!
```

## MonsterMQ Edge · WinCCOaClientResult

```text
success: Boolean!
client: WinCCOaClient
errors: [String!]!
```

## MonsterMQ Edge · WinCCOaConnectionConfig

```text
graphqlEndpoint: String!
websocketEndpoint: String
username: String
token: String
reconnectDelay: Long!
connectionTimeout: Long!
messageFormat: WinCCOaMessageFormat!
transformConfig: WinCCOaTransformConfig!
addresses: [WinCCOaAddress!]!
```

## MonsterMQ Edge · WinCCOaDatapoint

```text
name: String!
system: String!
type: String!
```

## MonsterMQ Edge · WinCCOaDatapointPage

```text
items: [WinCCOaDatapoint!]!
total: Int!
offset: Int!
limit: Int!
```

## MonsterMQ Edge · WinCCOaDeviceMutations

```text
create(input: WinCCOaClientInput!): WinCCOaClientResult!
update(name: String!, input: WinCCOaClientInput!): WinCCOaClientResult!
delete(name: String!): Boolean!
start(name: String!): WinCCOaClientResult!
stop(name: String!): WinCCOaClientResult!
toggle(name: String!, enabled: Boolean!): WinCCOaClientResult!
reassign(name: String!, nodeId: String!): WinCCOaClientResult!
addAddress(deviceName: String!, input: WinCCOaAddressInput!): WinCCOaClientResult!
updateAddress(deviceName: String!, query: String!, input: WinCCOaAddressInput!): WinCCOaClientResult!
deleteAddress(deviceName: String!, query: String!): WinCCOaClientResult!
```

## MonsterMQ Edge · WinCCOaElement

```text
dpe: String!
path: String!
name: String!
parent: String!
depth: Int!
elementType: String!
valueElement: Boolean!
typeReference: String
childCount: Int!
```

## MonsterMQ Edge · WinCCOaElementInfo

```text
dpe: String!
exists: Boolean!
error: String
type: String
elementType: String
valueElement: Boolean!
unit: String
description: String
format: String
value: String
stime: String
status: Long
```

## MonsterMQ Edge · WinCCOaQuery

```text
systems: [WinCCOaSystem!]!
types(system: String, pattern: String = "*"): [String!]!
typeStructure(system: String, type: String!): WinCCOaTypeStructure!
datapoints(system: String, pattern: String = "*", type: String, limit: Int = 500, offset: Int = 0): WinCCOaDatapointPage!
elements(dp: String!): [WinCCOaElement!]!
elementInfo(dpes: [String!]!): [WinCCOaElementInfo!]!
archiveGroups(system: String): [WinCCOaArchiveGroup!]!
```

## MonsterMQ Edge · WinCCOaSystem

```text
name: String!
local: Boolean!
connected: Boolean!
```

## MonsterMQ Edge · WinCCOaTransformConfig

```text
removeSystemName: Boolean!
convertDotToSlash: Boolean!
convertUnderscoreToSlash: Boolean!
regexPattern: String
regexReplacement: String
```

## MonsterMQ Edge · WinCCOaTypeElement

```text
path: String!
name: String!
parent: String!
depth: Int!
elementType: String!
valueElement: Boolean!
typeReference: String
childCount: Int!
```

## MonsterMQ Edge · WinCCOaTypeStructure

```text
system: String!
type: String!
elements: [WinCCOaTypeElement!]!
```

## MonsterMQ Edge · WinCCUaAddress

```text
type: WinCCUaAddressType!
topic: String!
description: String
retained: Boolean!
nameFilters: [String!]
includeQuality: Boolean
systemNames: [String!]
filterString: String
pipeTagMode: String
tagName: String
jsonPath: String
timestampJsonPath: String
timestampFormat: String
```

## MonsterMQ Edge · WinCCUaClient

```text
name: String!
namespace: String!
nodeId: String!
config: WinCCUaConnectionConfig!
enabled: Boolean!
createdAt: String!
updatedAt: String!
isOnCurrentNode: Boolean!
metrics: [WinCCUaClientMetrics!]!
metricsHistory(from: String, to: String, lastMinutes: Int): [WinCCUaClientMetrics!]!
```

## MonsterMQ Edge · WinCCUaClientMetrics

```text
messagesIn: Float!
connected: Boolean!
timestamp: String!
```

## MonsterMQ Edge · WinCCUaClientResult

```text
success: Boolean!
client: WinCCUaClient
errors: [String!]!
```

## MonsterMQ Edge · WinCCUaConnectionConfig

```text
dataAccessMode: WinCCUaDataAccessMode!
graphqlEndpoint: String
websocketEndpoint: String
trustAllCertificates: Boolean!
username: String
password: String
pipePath: String
reconnectDelay: Long!
connectionTimeout: Long!
messageFormat: WinCCUaMessageFormat!
transformConfig: WinCCUaTransformConfig!
addresses: [WinCCUaAddress!]!
```

## MonsterMQ Edge · WinCCUaDeviceMutations

```text
create(input: WinCCUaClientInput!): WinCCUaClientResult!
update(name: String!, input: WinCCUaClientInput!): WinCCUaClientResult!
delete(name: String!): Boolean!
start(name: String!): WinCCUaClientResult!
stop(name: String!): WinCCUaClientResult!
toggle(name: String!, enabled: Boolean!): WinCCUaClientResult!
reassign(name: String!, nodeId: String!): WinCCUaClientResult!
addAddress(deviceName: String!, input: WinCCUaAddressInput!): WinCCUaClientResult!
updateAddress(deviceName: String!, topic: String!, input: WinCCUaAddressInput!): WinCCUaClientResult!
deleteAddress(deviceName: String!, topic: String!): WinCCUaClientResult!
```

## MonsterMQ Edge · WinCCUaTransformConfig

```text
convertDotToSlash: Boolean!
convertUnderscoreToSlash: Boolean!
regexPattern: String
regexReplacement: String
```

## Related guides

- [Applications and automation](applications.md)
- [GraphQL operations and custom scalars](graphql.md)
- [GraphQL input objects](graphql-inputs.md)
- [GraphQL enumerations](graphql-enums.md)
