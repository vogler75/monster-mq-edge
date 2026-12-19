package broker

import (
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"monstermq.io/edge/internal/mqtt"
	"monstermq.io/edge/internal/mqtt/packets"
)

type rateLimitClient struct {
	in            atomic.Int64
	out           atomic.Int64
	disconnecting atomic.Bool
}

// RateLimitHook enforces per-client inbound publish (MaxPublishRate) and
// outbound delivery (MaxSubscribeRate) thresholds in messages per second,
// disconnecting network MQTT clients that exceed them. Mirrors MonsterMQ Core.
type RateLimitHook struct {
	mqtt.HookBase
	server           *mqtt.Server
	logger           *slog.Logger
	maxPublishRate   int64
	maxSubscribeRate int64
	interval         time.Duration

	// Keyed by *mqtt.Client rather than client ID so session takeovers do not
	// mix counters or disconnect the replacement connection.
	clients sync.Map // *mqtt.Client -> *rateLimitClient

	started  atomic.Bool
	stopOnce sync.Once
	stopCh   chan struct{}
	doneCh   chan struct{}

	// disconnectFn is overridden in unit tests.
	disconnectFn func(*mqtt.Client, packets.Code)
}

func NewRateLimitHook(server *mqtt.Server, logger *slog.Logger, maxPublishRate, maxSubscribeRate int) *RateLimitHook {
	h := &RateLimitHook{
		server:           server,
		logger:           logger,
		maxPublishRate:   int64(maxPublishRate),
		maxSubscribeRate: int64(maxSubscribeRate),
		interval:         time.Second,
		stopCh:           make(chan struct{}),
		doneCh:           make(chan struct{}),
	}
	h.disconnectFn = h.disconnectClient
	return h
}

func (h *RateLimitHook) ID() string { return "ratelimit" }

func (h *RateLimitHook) Provides(b byte) bool {
	switch b {
	case mqtt.OnSessionEstablish, mqtt.OnDisconnect:
		return true
	case mqtt.OnPacketProcessed:
		return h.maxPublishRate > 0
	case mqtt.OnPacketSent:
		return h.maxSubscribeRate > 0
	default:
		return false
	}
}

func (h *RateLimitHook) Init(_ any) error {
	if h.maxPublishRate <= 0 && h.maxSubscribeRate <= 0 {
		return nil
	}
	if h.started.CompareAndSwap(false, true) {
		go h.run()
	}
	return nil
}

func (h *RateLimitHook) Stop() error {
	h.stopOnce.Do(func() {
		close(h.stopCh)
	})
	if h.started.Load() {
		<-h.doneCh
	}
	return nil
}

func (h *RateLimitHook) OnSessionEstablish(cl *mqtt.Client, _ packets.Packet) {
	if cl == nil || cl.Net.Inline {
		return
	}
	h.clients.Store(cl, &rateLimitClient{})
}

func (h *RateLimitHook) OnDisconnect(cl *mqtt.Client, _ error, _ bool) {
	if cl == nil {
		return
	}
	h.clients.Delete(cl)
}

// OnPacketProcessed counts every inbound PUBLISH packet processed for a
// network client, including publishes rejected by ACLs or hooks, so a client
// cannot flood rejected publishes to bypass MaxPublishRate.
func (h *RateLimitHook) OnPacketProcessed(cl *mqtt.Client, pk packets.Packet, _ error) {
	if cl == nil || cl.Net.Inline || pk.FixedHeader.Type != packets.Publish || pk.Forward != nil {
		return
	}
	if v, ok := h.clients.Load(cl); ok {
		v.(*rateLimitClient).in.Add(1)
	}
}

// OnPublishBatchSent implements mqtt.PublishBatchSentHook so connWriter reports
// outbound PUBLISH counts per flushed batch without raw packet copies.
func (h *RateLimitHook) OnPublishBatchSent(cl *mqtt.Client, count int64) {
	if cl == nil || cl.Net.Inline || count <= 0 {
		return
	}
	if v, ok := h.clients.Load(cl); ok {
		v.(*rateLimitClient).out.Add(count)
	}
}

func (h *RateLimitHook) run() {
	defer close(h.doneCh)
	t := time.NewTicker(h.interval)
	defer t.Stop()
	for {
		select {
		case <-h.stopCh:
			return
		case <-t.C:
			h.checkAll()
		}
	}
}

func (h *RateLimitHook) checkAll() {
	h.clients.Range(func(key, val any) bool {
		cl := key.(*mqtt.Client)
		rc := val.(*rateLimitClient)

		if cl.Closed() {
			h.clients.Delete(cl)
			return true
		}

		deltaIn := rc.in.Swap(0)
		deltaOut := rc.out.Swap(0)

		if h.maxPublishRate > 0 && deltaIn > h.maxPublishRate {
			if rc.disconnecting.CompareAndSwap(false, true) {
				if h.logger != nil {
					h.logger.Warn("publish rate limit exceeded; disconnecting client",
						"client", cl.ID, "rate", deltaIn, "limit", h.maxPublishRate)
				}
				go h.disconnectFn(cl, packets.ErrMessageRateTooHigh)
			}
			return true
		}

		if h.maxSubscribeRate > 0 && deltaOut > h.maxSubscribeRate {
			if rc.disconnecting.CompareAndSwap(false, true) {
				if h.logger != nil {
					h.logger.Warn("subscribe rate limit exceeded; disconnecting client",
						"client", cl.ID, "rate", deltaOut, "limit", h.maxSubscribeRate)
				}
				go h.disconnectFn(cl, packets.ErrMessageRateTooHigh)
			}
		}
		return true
	})
}

func (h *RateLimitHook) disconnectClient(cl *mqtt.Client, code packets.Code) {
	if cl.Properties.ProtocolVersion == 5 && h.server != nil {
		_ = h.server.DisconnectClient(cl, code)
		return
	}
	// MQTT 3.1.1 does not permit server-sent DISCONNECT packets.
	cl.Stop(code)
}
