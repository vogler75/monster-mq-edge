# MonsterMQ Edge operator and API manual

**Edge 0.1.22-dev** · [Source snapshot 06edf42](https://github.com/vogler75/monster-mq-edge/tree/06edf42f67a9aff3691f83c99a5233ea3f27a119) · Go standalone broker

Choose Edge for a standalone gateway with a small deployment footprint, local MQTT processing and optional forwarding. Start with a file-backed SQLite database, decide what must survive a restart and enable only the device managers the site uses. The WinCC OA embedded build adds capabilities that require a running OA manager.

[Documentation home](../README.md)

## Operating the broker

- [Core and Edge compared](comparison.md)
- [Installation and first connection](getting-started.md)
- [MQTT delivery and sessions](mqtt.md)
- [Users, ACLs and TLS](security.md)
- [Persistence and history](storage.md)
- [Integrations and protocol bridges](integrations.md)
- [Federation and recovery](federation.md)
- [Applications and automation](applications.md)
- [Monitoring and troubleshooting](operations.md)

## Installation and operation

- [Grafana Integration](../grafana.md)

## MQTT and access control

- [MQTT 5](../mqtt5.md)

## Protocol servers and bridges

- [Redis protocol server](../redis-server.md)
- [NATS Protocol Server](../nats.md)
- [Kafka client bridge](../kafka-client.md)
- [Kafka Protocol Server](../kafka-server.md)
- [PeerLink](../peerlink.md)

## YAML configuration

- [YAML for listeners, security and storage](yaml-runtime.md)
- [YAML for services and feature flags](yaml-services.md)
- [PeerLink YAML settings](yaml-peerlink.md)

## API reference

- [REST operation reference](rest.md)
- [GraphQL operations and custom scalars](graphql.md)
- [GraphQL input objects](graphql-inputs.md)
- [GraphQL enumerations](graphql-enums.md)
- [GraphQL result types and nested operations](graphql-results.md)

## Version and sources

This manual covers MonsterMQ Edge 0.1.22-dev at revision `06edf42`. For a different version, compare the installed schema and effective configuration with the matching release sources. See the [configuration schema](https://github.com/vogler75/monster-mq-edge/blob/06edf42f67a9aff3691f83c99a5233ea3f27a119/yaml-json-schema.json), [startup defaults](https://github.com/vogler75/monster-mq-edge/blob/06edf42f67a9aff3691f83c99a5233ea3f27a119/internal/config/config.go), [HTTP API](https://github.com/vogler75/monster-mq-edge/blob/06edf42f67a9aff3691f83c99a5233ea3f27a119/internal/restapi/openapi.yaml), [GraphQL schema](https://github.com/vogler75/monster-mq-edge/tree/06edf42f67a9aff3691f83c99a5233ea3f27a119/internal/graphql/schema) and [protocol guides](https://github.com/vogler75/monster-mq-edge/tree/06edf42f67a9aff3691f83c99a5233ea3f27a119/doc).
