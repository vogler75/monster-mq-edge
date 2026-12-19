# MonsterMQ Edge · GraphQL enumerations

[Manual](README.md) · Edge 0.1.22-dev

See [GraphQL operations](graphql.md) for how to read these signatures and [application examples](applications.md) for executable requests.

## MonsterMQ Edge · AggregationFunction

`AVG`, `MIN`, `MAX`, `COUNT`

## MonsterMQ Edge · AggregationInterval

`ONE_MINUTE`, `FIVE_MINUTES`, `FIFTEEN_MINUTES`, `ONE_HOUR`, `ONE_DAY`

## MonsterMQ Edge · DatabaseConnectionType

`POSTGRES`, `MONGODB`, `SQLITE`, `CRATEDB`, `QUESTDB`

## MonsterMQ Edge · DataFormat

`JSON`, `TEXT`, `BINARY`

## MonsterMQ Edge · KafkaPayloadFormat

`DEFAULT`, `JSON`, `BINARY`, `TEXT`

## MonsterMQ Edge · MessageArchiveType

`NONE`, `POSTGRES`, `CRATEDB`, `QUESTDB`, `MONGODB`, `SQLITE`, `WINCCOA`

## MonsterMQ Edge · MessageStoreType

`NONE`, `MEMORY`, `HAZELCAST`, `POSTGRES`, `CRATEDB`, `MONGODB`, `SQLITE`, `WINCCOA`

## MonsterMQ Edge · OrderDirection

`ASC`, `DESC`

## MonsterMQ Edge · PayloadFormat

`DEFAULT`, `JSON`

## MonsterMQ Edge · RtspCaptureMode

`CONTINUOUS`, `TRIGGERED`, `BOTH`

## MonsterMQ Edge · RtspH264DecodeMode

`FULL`, `KEYFRAMES_ONLY`

## MonsterMQ Edge · RtspTransport

`TCP`, `UDP`

## MonsterMQ Edge · ScriptInstanceMode

`SINGLETON`, `MULTI_INSTANCE`

## MonsterMQ Edge · ScriptTriggerType

`TOPIC`, `TIMER`, `BOTH`, `CALLABLE`

## MonsterMQ Edge · UnsModelerApprovalMode

`REVIEW`, `AUTO`

## MonsterMQ Edge · UnsModelerDirection

`WINCCOA_TO_UNS`, `MQTT_TO_WINCCOA`

## MonsterMQ Edge · UnsModelerRedundancy

`HOT_STANDBY`, `COLD_STANDBY`, `ALWAYS`

## MonsterMQ Edge · UnsModelerSeverity

`ERROR`, `WARNING`, `INFO`

## MonsterMQ Edge · VirtualTopicAccess

`READ_ONLY`, `READ_WRITE`

## MonsterMQ Edge · VirtualTopicBindingKind

`EXACT`, `SUBTREE`

## MonsterMQ Edge · VirtualTopicOperation

`PUBLISH`, `SUBSCRIBE`, `PROJECT`

## MonsterMQ Edge · WinCCOaMessageFormat

`JSON_ISO`, `JSON_MS`, `RAW_VALUE`

## MonsterMQ Edge · WinCCUaAddressType

`TAG_VALUES`, `ACTIVE_ALARMS`, `TAG_WRITE`

## MonsterMQ Edge · WinCCUaDataAccessMode

`GRAPHQL`, `OPENPIPE`

## MonsterMQ Edge · WinCCUaMessageFormat

`JSON_ISO`, `JSON_MS`, `RAW_VALUE`, `RAW_JSON`

## Related guides

- [Applications and automation](applications.md)
- [GraphQL operations and custom scalars](graphql.md)
- [GraphQL input objects](graphql-inputs.md)
- [GraphQL result types and nested operations](graphql-results.md)
