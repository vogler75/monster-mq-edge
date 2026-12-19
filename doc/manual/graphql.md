# MonsterMQ Edge · GraphQL operations and custom scalars

[Manual](README.md) · Edge 0.1.22-dev

Use these signatures to look up fields in the schema shipped with this version. Wrap the selected fields in a GraphQL operation before sending them. Use Query for reads, Mutation for changes and Subscription for streams. A field returning an object requires a nested selection. For example, follow `Mutation.archiveGroup` to `ArchiveGroupMutations.create`, then look up `CreateArchiveGroupInput` and `ArchiveGroupResult`.

`!` means non-null. A non-null argument without a default is required. `[T!]` is a list of non-null items. `=` introduces a schema default. Some settings are applied later by resolvers. Check enabled features, target node, backend and caller permissions before use. A shared type or enum alone does not establish support for a backend or connector.

## MonsterMQ Edge GraphQL Query · aggregatedMessages to databaseConnectionNames

```text
aggregatedMessages(topics: [String!]!, interval: AggregationInterval!, startTime: String!, endTime: String!, functions: [AggregationFunction!] = [AVG], fields: [String!], archiveGroup: String = "Default"): AggregatedResult!
archiveGroup(name: String!): ArchiveGroupInfo
archiveGroups(enabled: Boolean, lastValTypeEquals: MessageStoreType, lastValTypeNotEquals: MessageStoreType): [ArchiveGroupInfo!]!
archiveStats(archiveGroup: String!, startTime: String, endTime: String): ArchiveStats
archivedMessages(topicFilter: String!, startTime: String, endTime: String, format: DataFormat = JSON, limit: Int = 100, archiveGroup: String = "Default", includeTopic: Boolean = true): [ArchivedMessage!]!
broker(nodeId: String): Broker
brokerConfig: BrokerConfig!
brokers: [Broker!]!
browseTopics(topic: String!, archiveGroup: String = "Default"): [Topic!]!
currentUser: CurrentUser
currentValue(topic: String!, format: DataFormat = JSON, archiveGroup: String = "Default"): TopicValue
currentValues(topicFilter: String!, format: DataFormat = JSON, limit: Int = 100, archiveGroup: String = "Default"): [TopicValue!]!
databaseConnection(name: String!): DatabaseConnectionInfo
databaseConnectionNames(type: DatabaseConnectionType!): [String!]!
```

## MonsterMQ Edge GraphQL Query · databaseConnections to kafkaServers

```text
databaseConnections(type: DatabaseConnectionType): [DatabaseConnectionInfo!]!
exportHmiZip(name: String!): String!
genAiProvider(name: String!): GenAiProvider
genAiProviders: [GenAiProvider!]!
genai: GenAiQuery
getDevices(names: [String!]): [Device!]!
hmi(name: String!): Hmi
hmiFiles(name: String!): [DashboardFile!]!
hmis(name: String, nodeId: String): [Hmi!]!
kafkaClients(name: String, node: String): [KafkaClient!]!
kafkaConsumerGroups: [KafkaConsumerGroupInfo!]!
kafkaMessages(serverName: String!, topic: String!, startOffset: Long, limit: Int): [KafkaMessageInfo!]!
kafkaServer(name: String!): KafkaServerInfo
kafkaServers: [KafkaServerInfo!]!
```

## MonsterMQ Edge GraphQL Query · kafkaTopicOffsets to scriptLanguages

```text
kafkaTopicOffsets(serverName: String!, topic: String!): KafkaTopicOffsetInfo
mqttClients(name: String, node: String): [MqttClient!]!
peerLink: PeerLinkInfo!
previewVirtualTopicTree(input: VirtualTopicTreeInput!, topicOrFilter: String!, operation: VirtualTopicOperation!): VirtualTopicPreviewResult!
redfishLiveSensors(chassisId: String): [RedfishSensorStatus!]!
redfishMapping(name: String!): RedfishMapping
redfishMappings: [RedfishMapping!]!
retainedMessage(topic: String!, format: DataFormat = JSON): RetainedMessage
retainedMessages(topicFilter: String, format: DataFormat = JSON, limit: Int = 100): [RetainedMessage!]!
rtspCamera(name: String!): RtspCamera
rtspCameras(name: String, node: String): [RtspCamera!]!
script(name: String!): Script
scriptDocumentation(language: String): String!
scriptLanguages: [ScriptLanguage!]!
```

## MonsterMQ Edge GraphQL Query · scriptSkill to virtualTopicTrees

```text
scriptSkill(language: String): String!
scripts(name: String, nodeId: String): [Script!]!
searchTopics(pattern: String!, limit: Int = 100, archiveGroup: String = "Default"): [String!]!
session(clientId: String!, nodeId: String): Session
sessions(nodeId: String, cleanSession: Boolean, connected: Boolean, clientId: String): [Session!]!
systemLogs(startTime: String, endTime: String, lastMinutes: Int, node: String, level: [String!], logger: String, sourceClass: String, sourceMethod: String, message: String, limit: Int = 100, orderByTime: OrderDirection = DESC): [SystemLogEntry!]!
unsModelerDefaultPrompt(direction: UnsModelerDirection!): String!
unsModelerSchema(direction: UnsModelerDirection): String!
unsModelerValidate(name: String!, document: String!): [UnsModelerIssue!]!
unsModelers(name: String): [UnsModelerDevice!]!
users(username: String): [UserInfo!]!
validateVirtualTopicTree(input: VirtualTopicTreeInput!): VirtualTopicValidationResult!
virtualTopicTree(id: ID!): VirtualTopicTree
virtualTopicTrees: [VirtualTopicTree!]!
```

## MonsterMQ Edge GraphQL Query · winCCOaClients to winccoa

```text
winCCOaClients(name: String, node: String): [WinCCOaClient!]!
winCCUaClients(name: String, node: String): [WinCCUaClient!]!
winccoa: WinCCOaQuery
```

## MonsterMQ Edge GraphQL Mutation · archiveGroup to rtspCamera

```text
archiveGroup: ArchiveGroupMutations!
deleteRedfishMapping(name: String!): Boolean!
deleteVirtualTopicTree(id: ID!, expectedRevision: String!): VirtualTopicTreeMutationResult!
genAiProvider: GenAiProviderMutations
hmi: HmiMutations!
importDevices(configs: [DeviceInput!]!): ImportDeviceConfigResult!
kafkaClient: KafkaClientMutations!
kafkaServer: KafkaServerMutations!
login(username: String!, password: String!): LoginResult
mqttClient: MqttClientMutations!
publish(input: PublishInput!): PublishResult!
publishBatch(inputs: [PublishInput!]!): [PublishResult!]!
purgeQueuedMessages(clientId: String): PurgeResult!
rtspCamera: RtspCameraDeviceMutations!
```

## MonsterMQ Edge GraphQL Mutation · saveRedfishMapping to winCCUaDevice

```text
saveRedfishMapping(name: String!, config: RedfishMappingConfigInput!, enabled: Boolean): RedfishResult!
saveVirtualTopicTree(input: VirtualTopicTreeInput!, expectedRevision: String): VirtualTopicTreeMutationResult!
script: ScriptMutations!
session: SessionMutations!
toggleRedfishMapping(name: String!, enabled: Boolean!): RedfishResult!
unsModeler: UnsModelerMutations!
user: UserManagementMutations!
winCCOaDevice: WinCCOaDeviceMutations!
winCCUaDevice: WinCCUaDeviceMutations!
```

## MonsterMQ Edge GraphQL Subscription · systemLogs to topicUpdatesBulk

```text
systemLogs(node: String = "+", level: [String!], logger: String, thread: Long, sourceClass: String, sourceMethod: String, message: String): SystemLogEntry!
topicUpdates(topicFilters: [String!]!, format: DataFormat = JSON): TopicUpdate!
topicUpdatesBulk(topicFilters: [String!]!, format: DataFormat = JSON, timeoutMs: Int! = 1000, maxSize: Int! = 100): TopicUpdateBulk!
```



## MonsterMQ Edge GraphQL custom scalars

`JSON`, `Long`

## Related guides

- [Applications and automation](applications.md)
- [GraphQL input objects](graphql-inputs.md)
- [GraphQL enumerations](graphql-enums.md)
- [GraphQL result types and nested operations](graphql-results.md)
