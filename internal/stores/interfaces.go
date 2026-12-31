package stores

import (
	"context"
	"time"
)

type MessageStore interface {
	Name() string
	Type() MessageStoreType
	Get(ctx context.Context, topic string) (*BrokerMessage, error)
	AddAll(ctx context.Context, msgs []BrokerMessage) error
	DelAll(ctx context.Context, topics []string) error
	FindMatchingMessages(ctx context.Context, pattern string, yield func(BrokerMessage) bool) error
	FindMatchingTopics(ctx context.Context, pattern string, yield func(string) bool) error
	PurgeOlderThan(ctx context.Context, t time.Time) (PurgeResult, error)
	PurgeExpired(ctx context.Context) (PurgeResult, error)
	EnsureTable(ctx context.Context) error
	Close() error
}

// LevelBrowser is an optional MessageStore extension for BrowseTopics: it lists
// the names one level below pattern (literal levels plus one trailing "+").
// handled is false when the store cannot answer the pattern directly.
type LevelBrowser interface {
	BrowseLevel(ctx context.Context, pattern string, yield func(name string, leaf bool) bool) (handled bool, err error)
}

type DailyCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type AggregatedResult struct {
	Columns    []string `json:"columns"`
	Rows       [][]any  `json:"rows"`
	Interval   string   `json:"interval"`
	StartTime  string   `json:"startTime"`
	EndTime    string   `json:"endTime"`
	TopicCount int      `json:"topicCount"`
	RowCount   int      `json:"rowCount"`
}

type MessageArchive interface {
	Name() string
	Type() MessageArchiveType
	AddHistory(ctx context.Context, msgs []BrokerMessage) error
	GetHistory(ctx context.Context, topic string, from, to *time.Time, limit int) ([]ArchivedMessage, error)
	GetAggregatedHistory(ctx context.Context, topics []string, startTime, endTime time.Time, intervalMinutes int, functions []string, fields []string) (*AggregatedResult, error)
	GetArchiveStats(ctx context.Context, startTime, endTime *time.Time) (minTimestamp *time.Time, dailyCounts []DailyCount, err error)
	PurgeOlderThan(ctx context.Context, t time.Time) (PurgeResult, error)
	EnsureTable(ctx context.Context) error
	Close() error
}

type ArchivedMessage struct {
	Topic     string    `json:"topic"`
	Timestamp time.Time `json:"timestamp"`
	Payload   []byte    `json:"payload"`
	QoS       byte      `json:"qos"`
	ClientID  string    `json:"clientId"`
}

type SessionInfo struct {
	ClientID              string
	NodeID                string
	CleanSession          bool
	Connected             bool
	UpdateTime            time.Time
	Information           string
	ClientAddress         string
	ProtocolVersion       int
	SessionExpiryInterval int64
	ReceiveMaximum        int
	MaximumPacketSize     int64
	TopicAliasMaximum     int
	LastWillTopic         string
	LastWillPayload       []byte
	LastWillQoS           byte
	LastWillRetain        bool
}

type SessionStore interface {
	SetClient(ctx context.Context, info SessionInfo) error
	SetConnected(ctx context.Context, clientID string, connected bool) error
	SetLastWill(ctx context.Context, clientID string, topic string, payload []byte, qos byte, retain bool) error
	IsConnected(ctx context.Context, clientID string) (bool, error)
	IsPresent(ctx context.Context, clientID string) (bool, error)
	GetSession(ctx context.Context, clientID string) (*SessionInfo, error)
	IterateSessions(ctx context.Context, yield func(SessionInfo) bool) error
	IterateSubscriptions(ctx context.Context, yield func(MqttSubscription) bool) error
	GetSubscriptionsForClient(ctx context.Context, clientID string) ([]MqttSubscription, error)
	AddSubscriptions(ctx context.Context, subs []MqttSubscription) error
	DelSubscriptions(ctx context.Context, subs []MqttSubscription) error
	DelClient(ctx context.Context, clientID string) error
	PurgeSessions(ctx context.Context) error
	Close() error
}

type QueueBatchItem struct {
	ClientID string
	Message  BrokerMessage
}

type QueueEnqueueResult struct {
	Accepted []string
	Rejected []string
}

// QueueBatchAcker is a QueueStore that deletes several completed messages of a
// client in one write.
type QueueBatchAcker interface {
	AckBatch(ctx context.Context, clientID string, messageUUIDs []string) error
}

type QueueStore interface {
	Enqueue(ctx context.Context, clientID string, msg BrokerMessage) error
	EnqueueMulti(ctx context.Context, msg BrokerMessage, clientIDs []string) error
	EnqueueMultiLimited(ctx context.Context, msg BrokerMessage, clientIDs []string, limit int64) (QueueEnqueueResult, error)
	EnqueueBatch(ctx context.Context, batch []QueueBatchItem) error
	Dequeue(ctx context.Context, clientID string, batchSize int) ([]BrokerMessage, error)
	Ack(ctx context.Context, clientID string, messageUUID string) error
	PurgeForClient(ctx context.Context, clientID string) (int64, error)
	PurgeAll(ctx context.Context) (int64, error)
	ResetVisibility(ctx context.Context, clientID string) error
	Count(ctx context.Context, clientID string) (int64, error)
	CountAll(ctx context.Context) (int64, error)
	CountsByClient(ctx context.Context) (map[string]int64, error)
	Close() error
}

type User struct {
	Username     string
	PasswordHash string
	Enabled      bool
	CanSubscribe bool
	CanPublish   bool
	IsAdmin      bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type AclRule struct {
	ID           string
	Username     string
	TopicPattern string
	CanSubscribe bool
	CanPublish   bool
	Priority     int
	CreatedAt    time.Time
}

type UserStore interface {
	CreateUser(ctx context.Context, u User) error
	UpdateUser(ctx context.Context, u User) error
	DeleteUser(ctx context.Context, username string) error
	GetUser(ctx context.Context, username string) (*User, error)
	GetAllUsers(ctx context.Context) ([]User, error)
	ValidateCredentials(ctx context.Context, username, password string) (*User, error)
	CreateAclRule(ctx context.Context, r AclRule) error
	UpdateAclRule(ctx context.Context, r AclRule) error
	DeleteAclRule(ctx context.Context, id string) error
	GetUserAclRules(ctx context.Context, username string) ([]AclRule, error)
	GetAllAclRules(ctx context.Context) ([]AclRule, error)
	LoadAll(ctx context.Context) ([]User, []AclRule, error)
	Close() error
}

type ArchiveGroupConfig struct {
	Name                   string
	Enabled                bool
	TopicFilters           []string
	RetainedOnly           bool
	LastValType            MessageStoreType
	ArchiveType            MessageArchiveType
	DatabaseConnectionName string
	RedisDbNumber          *int
	LastValRetention       string
	ArchiveRetention       string
	PurgeInterval          string
	PayloadFormat          PayloadFormat
	QueueType              string
	QueueSize              int
	BulkSize               int
	BulkTimeoutMs          int64
	QueueDiskPath          string
	LastValReadOnly        bool
	ArchiveReadOnly        bool
}

// EffectiveRedisDbNumber returns RedisDbNumber when set, 0 for the Default
// group when unset, or nil otherwise (matching the main broker).
func (c ArchiveGroupConfig) EffectiveRedisDbNumber() *int {
	if c.RedisDbNumber != nil {
		return c.RedisDbNumber
	}
	if c.Name == "Default" {
		zero := 0
		return &zero
	}
	return nil
}

type ArchiveConfigStore interface {
	GetAll(ctx context.Context) ([]ArchiveGroupConfig, error)
	Get(ctx context.Context, name string) (*ArchiveGroupConfig, error)
	Save(ctx context.Context, cfg ArchiveGroupConfig) error
	Update(ctx context.Context, cfg ArchiveGroupConfig) error
	Delete(ctx context.Context, name string) error
	GetAllDatabaseConnections(ctx context.Context) ([]DatabaseConnectionConfig, error)
	GetDatabaseConnection(ctx context.Context, name string) (*DatabaseConnectionConfig, error)
	SaveDatabaseConnection(ctx context.Context, cfg DatabaseConnectionConfig) error
	DeleteDatabaseConnection(ctx context.Context, name string) error
	Close() error
}

type DeviceConfig struct {
	Name      string
	Namespace string
	NodeID    string
	Type      string
	Enabled   bool
	Config    string // raw JSON
	CreatedAt time.Time
	UpdatedAt time.Time
}

type DeviceConfigStore interface {
	GetAll(ctx context.Context) ([]DeviceConfig, error)
	GetByType(ctx context.Context, deviceType string) ([]DeviceConfig, error)
	GetByNode(ctx context.Context, nodeID string) ([]DeviceConfig, error)
	GetEnabledByNode(ctx context.Context, nodeID string) ([]DeviceConfig, error)
	Get(ctx context.Context, name string) (*DeviceConfig, error)
	Save(ctx context.Context, d DeviceConfig) error
	Delete(ctx context.Context, name string) error
	Toggle(ctx context.Context, name string, enabled bool) (*DeviceConfig, error)
	Reassign(ctx context.Context, name string, nodeID string) (*DeviceConfig, error)
	Close() error
}

type MetricKind string

const (
	MetricBroker     MetricKind = "broker"
	MetricSession    MetricKind = "session"
	MetricMqttClient MetricKind = "mqttclient"
	MetricWinCCOa    MetricKind = "winccoa"
	MetricArchive    MetricKind = "archivegroup"
	// MetricKafkaClient is Core's MetricKind.KAFKACLIENT.toDbString().
	MetricKafkaClient MetricKind = "kafka"
)

type MetricsStore interface {
	StoreMetrics(ctx context.Context, kind MetricKind, ts time.Time, identifier string, jsonPayload string) error
	GetLatest(ctx context.Context, kind MetricKind, identifier string) (time.Time, string, error)
	GetHistory(ctx context.Context, kind MetricKind, identifier string, from, to time.Time, limit int) ([]MetricsRow, error)
	PurgeOlderThan(ctx context.Context, t time.Time) (int64, error)
	Close() error
}

type MetricsRow struct {
	Timestamp time.Time
	Payload   string // JSON
}

// KafkaQueueEntry is one row of a Kafka server stream queue: the queue offset
// plus the MQTT message that was stored under it.
type KafkaQueueEntry struct {
	Offset  int64
	Message BrokerMessage
}

// KafkaConsumerGroup lists the topics (stream names) a consumer group has
// committed offsets for, with the most recent commit time.
type KafkaConsumerGroup struct {
	GroupID        string
	Topics         []string
	LastCommitTime time.Time
}

// KafkaQueueStore is the sequential per-stream queue behind the Kafka protocol
// server (tables kafka_queue_<stream> / kafka_offsets_<stream>, same layout as
// the main broker's IKafkaQueueStore). One instance serves exactly one stream;
// the topic arguments are the Kafka topic and are only used for the offsets
// table and the topic column filter-free reads of the whole stream table.
type KafkaQueueStore interface {
	// Enqueue appends messages in order; every message gets the next offset.
	// A failure must be returned, never swallowed.
	Enqueue(ctx context.Context, msgs []BrokerMessage) error
	// Fetch returns up to limit entries with offset >= startOffset, ascending.
	Fetch(ctx context.Context, topic string, startOffset int64, limit int) ([]KafkaQueueEntry, error)
	// GetOffset returns the committed offset, ok=false if nothing was committed.
	GetOffset(ctx context.Context, groupID, topic string, partition int) (offset int64, ok bool, err error)
	CommitOffset(ctx context.Context, groupID, topic string, partition int, offset int64) error
	// GetLatestOffset is MAX(offset_id), 0 for an empty queue.
	GetLatestOffset(ctx context.Context, topic string) (int64, error)
	// GetEarliestOffset is MIN(offset_id), 0 for an empty queue.
	GetEarliestOffset(ctx context.Context, topic string) (int64, error)
	// PruneExpired deletes entries created before olderThan and returns the count.
	PruneExpired(ctx context.Context, olderThan time.Time) (int, error)
	GetConsumerGroups(ctx context.Context) ([]KafkaConsumerGroup, error)
	DeleteConsumerGroup(ctx context.Context, groupID string) (bool, error)
	EnsureTable(ctx context.Context) error
	Close() error
}
