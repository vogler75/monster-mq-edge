package metrics

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"monstermq.io/edge/internal/stores"
)

// Collector tallies per-second message rate counters and periodically persists
// a snapshot to the metrics store. Callers increment counters from hot paths.
type Collector struct {
	store    stores.MetricsStore
	logger   *slog.Logger
	nodeID   string
	interval time.Duration

	in            atomic.Int64
	out           atomic.Int64
	mqttBridgeIn  atomic.Int64
	mqttBridgeOut atomic.Int64
	kafkaIn       atomic.Int64
	kafkaOut      atomic.Int64
	winCCOaIn     atomic.Int64
	winCCOaOut    atomic.Int64
	busIn         atomic.Int64
	busOut        atomic.Int64

	mu     sync.RWMutex
	latest BrokerSnapshot

	clients sync.Map // client id -> *clientCounter

	stopCh chan struct{}
}

type BrokerSnapshot struct {
	MessagesIn        float64 `json:"messagesIn"`
	MessagesOut       float64 `json:"messagesOut"`
	MqttClientIn      float64 `json:"mqttClientIn"`
	MqttClientOut     float64 `json:"mqttClientOut"`
	KafkaClientIn     float64 `json:"kafkaClientIn"`
	KafkaClientOut    float64 `json:"kafkaClientOut"`
	WinCCOaIn         float64 `json:"winCCOaIn"`
	WinCCOaOut        float64 `json:"winCCOaOut"`
	WinCCOaClientIn   float64 `json:"winCCOaClientIn"`
	MessageBusIn      float64 `json:"messageBusIn"`
	MessageBusOut     float64 `json:"messageBusOut"`
	NodeSessionCount  int     `json:"nodeSessionCount"`
	SubscriptionCount int     `json:"subscriptionCount"`
	QueuedMessages    int64   `json:"queuedMessagesCount"`
}

func New(store stores.MetricsStore, nodeID string, interval time.Duration, logger *slog.Logger) *Collector {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	return &Collector{
		store: store, nodeID: nodeID, interval: interval, logger: logger,
		stopCh: make(chan struct{}),
	}
}

func (c *Collector) IncIn()              { c.in.Add(1) }
func (c *Collector) IncOut()             { c.out.Add(1) }
func (c *Collector) AddOut(n int64)      { c.out.Add(n) }
func (c *Collector) IncBridgeIn(n int)   { c.mqttBridgeIn.Add(int64(n)) }
func (c *Collector) IncBridgeOut(n int)  { c.mqttBridgeOut.Add(int64(n)) }
func (c *Collector) IncKafkaIn(n int)    { c.kafkaIn.Add(int64(n)) }
func (c *Collector) IncKafkaOut(n int)   { c.kafkaOut.Add(int64(n)) }
func (c *Collector) IncWinCCOaIn(n int)  { c.winCCOaIn.Add(int64(n)) }
func (c *Collector) IncWinCCOaOut(n int) { c.winCCOaOut.Add(int64(n)) }

// IncBusIn counts one PeerLink replica applied on this node (messageBusIn);
// replicas do not count as messagesIn.
func (c *Collector) IncBusIn() { c.busIn.Add(1) }

// IncBusOut counts n PeerLink records served to peers (messageBusOut).
func (c *Collector) IncBusOut(n int) { c.busOut.Add(int64(n)) }

// clientCounter counts the messages of one MQTT client; the rates are the
// messages per second of the last interval (float64 bits).
type clientCounter struct {
	in, out         atomic.Int64
	rateIn, rateOut atomic.Uint64
}

func (c *Collector) client(id string) *clientCounter {
	if v, ok := c.clients.Load(id); ok {
		return v.(*clientCounter)
	}
	v, _ := c.clients.LoadOrStore(id, &clientCounter{})
	return v.(*clientCounter)
}

// ClientCounters returns the raw atomic in/out counters for a client so callers
// on the hot path can cache them on the client state without sync.Map lookups.
func (c *Collector) ClientCounters(id string) (in, out *atomic.Int64) {
	cc := c.client(id)
	return &cc.in, &cc.out
}

// IncClientIn counts one message published by a client.
func (c *Collector) IncClientIn(id string) { c.client(id).in.Add(1) }

// IncClientOut counts one message sent to a client.
func (c *Collector) IncClientOut(id string) { c.client(id).out.Add(1) }

// ForgetClient drops the counters of a client that disconnected.
func (c *Collector) ForgetClient(id string) { c.clients.Delete(id) }

// ClientRates returns the messages per second a client published (in) and
// received (out) in the last interval; 0 for an unknown client.
func (c *Collector) ClientRates(id string) (in, out float64) {
	v, ok := c.clients.Load(id)
	if !ok {
		return 0, 0
	}
	cc := v.(*clientCounter)
	return math.Float64frombits(cc.rateIn.Load()), math.Float64frombits(cc.rateOut.Load())
}

func (c *Collector) tickClients() {
	secs := c.interval.Seconds()
	c.clients.Range(func(_, v any) bool {
		cc := v.(*clientCounter)
		cc.rateIn.Store(math.Float64bits(float64(cc.in.Swap(0)) / secs))
		cc.rateOut.Store(math.Float64bits(float64(cc.out.Swap(0)) / secs))
		return true
	})
}

func (c *Collector) Latest() BrokerSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.latest
}

func (c *Collector) Interval() time.Duration {
	return c.interval
}

// Start begins the periodic snapshot loop. counts is called every tick to
// observe the current session/subscription/queue size, since the collector
// itself does not own those data structures.
func (c *Collector) Start(ctx context.Context, counts func() (sessions, subs int, queued int64)) {
	go func() {
		t := time.NewTicker(c.interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-c.stopCh:
				return
			case now := <-t.C:
				inN := c.in.Swap(0)
				outN := c.out.Swap(0)
				biN := c.mqttBridgeIn.Swap(0)
				boN := c.mqttBridgeOut.Swap(0)
				kiN := c.kafkaIn.Swap(0)
				koN := c.kafkaOut.Swap(0)
				oaInN := c.winCCOaIn.Swap(0)
				oaOutN := c.winCCOaOut.Swap(0)
				busInN := c.busIn.Swap(0)
				busOutN := c.busOut.Swap(0)
				c.tickClients()
				sessions, subs, queued := 0, 0, int64(0)
				if counts != nil {
					sessions, subs, queued = counts()
				}
				secs := c.interval.Seconds()
				oaOutRate := float64(oaOutN) / secs
				snap := BrokerSnapshot{
					MessagesIn:        float64(inN) / secs,
					MessagesOut:       float64(outN) / secs,
					MqttClientIn:      float64(biN) / secs,
					MqttClientOut:     float64(boN) / secs,
					KafkaClientIn:     float64(kiN) / secs,
					KafkaClientOut:    float64(koN) / secs,
					WinCCOaIn:         float64(oaInN) / secs,
					WinCCOaOut:        oaOutRate,
					WinCCOaClientIn:   oaOutRate,
					MessageBusIn:      float64(busInN) / secs,
					MessageBusOut:     float64(busOutN) / secs,
					NodeSessionCount:  sessions,
					SubscriptionCount: subs,
					QueuedMessages:    queued,
				}
				c.mu.Lock()
				c.latest = snap
				c.mu.Unlock()
				if c.store != nil {
					payload, _ := json.Marshal(snap)
					if err := c.store.StoreMetrics(ctx, stores.MetricBroker, now.UTC(), c.nodeID, string(payload)); err != nil {
						c.logger.Warn("metrics persist failed", "err", err)
					}
				}
			}
		}
	}()
}

func (c *Collector) Stop() {
	select {
	case <-c.stopCh:
	default:
		close(c.stopCh)
	}
}
