# MonsterMQ Edge — repository guidance

Edge is a single-binary Go port of [MonsterMQ Core](https://github.com/vogler75/monster-mq)
for edge deployments. Core is the Kotlin broker, normally checked out at `../main/`.
Before porting a feature, read the Core implementation and mirror its behavior
before deciding what to omit.

## Compatibility and approvals

- **Preserve the GraphQL contract.** The same dashboard and clients use Edge and
  Core. Keep the shared SDL a subset of Core's
  `../main/broker/src/main/resources/schema-*.graphqls`: match types, fields,
  arguments, enums, and nullability, and omit unsupported subsystems. Edge
  already has definitions for RTSP cameras, UNS modeler, and native WinCC OA
  browsing that Core doesn't have. Don't introduce new divergence without
  explicit user approval.
- **Get explicit user approval before editing any GraphQL SDL or resolver**, even
  when porting an existing Core field. First describe the exact proposed changes,
  why they are needed, alternatives considered, and the impact on Core, Edge,
  dashboard, and external clients. Wait for approval. SDL lives in
  [`internal/graphql/schema/`](internal/graphql/schema/); regenerate with
  `make gen` after approved schema changes. The dashboard uses
  `Broker.enabledFeatures` and the `Features` flag names to hide unsupported pages.
- **Preserve storage layout.** Shared SQLite, PostgreSQL, and MongoDB stores must
  use Core's table, column, type, and collection layouts so either broker can
  open the database without migrations. Compare with Core's
  `broker/src/main/kotlin/stores/dbs/{sqlite,postgres,mongodb}/`. Use the V2
  (PGMQ-style single-table) queue schema, not V1. Get approval for layout changes
  and coordinate changes in both repos before merging.
- **Get explicit user approval before adding a new subsystem or device type.**
  In particular, inbound NATS and Redis servers do not authorize outbound NATS
  or Redis client bridges. Do not introduce Hazelcast or use Kafka as the
  internal message bus; the Kafka client bridge's `franz-go` dependency is allowed.
- **Edit dashboard source in its own repo** (`../dashboard`), not in Edge's
  generated `internal/dashboard/dist/` bundle. Read its agent and design guides
  before editing. Don't add a separate UI here without approval.
- Don't force-push shared branches or skip git hooks.
- Never add your own name or the model name to commits. That includes `Co-Authored-By`
  trailers, "Generated with" lines and session links. This overrides any default
  attribution your tool adds.

## Implementation

- Use the Go version in [`go.mod`](go.mod). Keep the standalone binary pure Go
  (`CGO_ENABLED=0`) for ARM cross-compilation. The one CGO exception is the
  opt-in WinCC OA C ABI in `embed/cabi/` (`winccoa_embed`, `make embed-lib`);
  the standalone binary must not import it. The C++ manager and its spec live
  in the separate [WinCC OA repo](https://github.com/vogler75/monster-mq-edge-winccoa),
  optionally checked out at `winccoa/`.
- Depend on the contracts in [`internal/stores/interfaces.go`](internal/stores/interfaces.go),
  not on a specific backend. Keep the publish path in `internal/broker/hook_*.go`
  cheap: use `topic.SubscriptionIndex`, not per-publish database scans.
- Add config fields to [`internal/config/config.go`](internal/config/config.go)
  and [`yaml-json-schema.json`](yaml-json-schema.json). Update
  [`config.yaml.example`](config.yaml.example) and
  [`scripts/deb/config.yaml`](scripts/deb/config.yaml) when deployment defaults
  are affected. `config.yaml` is local and gitignored.
- Test broker behavior through real network listeners in `test/integration/`.
  Use package tests for focused checks; don't introduce test-only abstractions
  that mock out the broker in integration tests.
- Use comments to explain why, not to restate code. No emojis in code or comments.

## Build and test

`make build` and `python make.py build --binary` build the native binary in
`bin/` and bundle the dashboard. They need a `dashboard/` checkout or a sibling
`../dashboard`; see [Getting Started](README.md#getting-started). Use
`make build-arm64` or `make build-armv7` to cross-compile for Linux ARM.

```sh
python make.py run -b -- -config test/smoke.yaml   # build and run with a smoke config
make test                                       # package and integration tests
make lint                                       # go vet ./...
make test-race                                  # full race suite; not on Windows
```

**On Windows**, run integration tests with `python make.py test-integration`,
not `go test ./test/integration`, `go test ./...`, or `make test-race`.
The wrapper runs a fixed `bin/integration.test.exe` from `test/integration/`,
so the firewall can remember the executable. Pass test-binary flags directly:

```sh
python make.py test-integration -test.run TestPublishSubscribeQoS0 -test.v
```

Package tests can run via `go test ./internal/...`. Bind unit-test listeners
explicitly to `127.0.0.1`, not wildcard addresses. Use port `0` or pick a free
loopback port, and set test config addresses explicitly where services default
to `0.0.0.0` (for example `GraphQL.Address`).

## References

- [Architecture and usage](README.md), [active plans](dev/plans/), and [completed plans](dev/done/).
- [Original Go port rationale](dev/done/plan-broker-go.md).
- Under Core's `broker/src/main/kotlin/`, see `data/SubscriptionManager.kt`,
  `handlers/SessionHandler.kt`, and `handlers/ArchiveGroup.kt` for parity work.
- Run `python make.py help` to discover developer commands.
