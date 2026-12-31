package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/maphash"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	mqtt "monstermq.io/edge/internal/mqtt"
	"monstermq.io/edge/internal/mqtt/packets"

	"monstermq.io/edge/internal/stores"
	"monstermq.io/edge/internal/topic"
)

// QueueHook persists publishes for offline persistent (clean=false) subscribers
// in the configured QueueStore and replays them when the client reconnects.
//
// Without this hook the broker still works — the MQTT engine holds inflight messages
// in memory per client — but those messages are lost when the broker restarts.
// With it enabled, every publish that matches a disconnected persistent
// session's subscription is enqueued to a row in the messagequeue table; on
// reconnect the rows are dequeued and written directly to the now-online client.
type QueueHook struct {
	mqtt.HookBase
	store            *stores.Storage
	subs             *topic.SubscriptionIndex
	server           *mqtt.Server
	logger           *slog.Logger
	maxQueueMessages int
	mu               sync.RWMutex
	persistent       map[string]bool
	// offline is the subset of persistent clients that are currently
	// disconnected — the only ones OnPublished ever enqueues for. Kept
	// separately so the publish hot path can bail out with a single
	// length check instead of resolving subscribers on every message.
	offline         map[string]struct{}
	offlineCount    atomic.Int32
	clientUsernames map[string]string

	pendingByPacketID map[string]map[uint16]string // clientID -> packetID -> messageUUID
	pendingByUUID     map[string]map[string]uint16 // clientID -> messageUUID -> packetID

	// online has the connection of each persistent client whose
	// OnSessionEstablished has begun, and settling those that did so within
	// settleTime: a publish that began before can still miss such a client.
	online        map[string]*mqtt.Client
	settling      map[string]time.Time
	settlingCount atomic.Int32
	replayLocks   [64]sync.Mutex // one replay at a time per client

	// Completed messages to delete from the queue. A write for each of them
	// would hold up the connection that acknowledges.
	acks     chan queuedAck
	stopAcks chan struct{}
	acksDone chan struct{}
	stopOnce sync.Once

	// Set by WithPeerLink: hydrate only sessions of ownNode; queue replicas
	// only with peer.Queue.
	peerLink bool
	ownNodes []string
	peer     PeerPolicy
}

const (
	settleTime = 10 * time.Second
	// storeRetryDelay is the pause before a failed replay or acknowledgement
	// is tried again, for example while the database restarts.
	storeRetryDelay = 2 * time.Second
	// replayPart limits the messages sent before the broker reads from the
	// client, and those it has not acknowledged while the others follow.
	replayPart = 1000
)

type queuedAck struct{ clientID, uuid string }

// QueueHookOption configures NewQueueHook.
type QueueHookOption func(*QueueHook)

// WithPeerLink is set when PeerLink is enabled. A session store that is
// shared or mirrored between the nodes (WINCCOA, a shared POSTGRES or
// MONGODB database) also holds the sessions of clients connected to a peer,
// so only sessions of nodeID are hydrated as offline persistent; otherwise
// this node would queue every message for clients online elsewhere.
// Replicas are queued only when p.Queue is set. nodeIDs are the ids this
// node's sessions are stored under: the configured NodeId and, when they
// differ, the canonical PeerLink NodeId.
func WithPeerLink(p PeerPolicy, nodeIDs ...string) QueueHookOption {
	return func(h *QueueHook) {
		h.peerLink = true
		h.ownNodes = nodeIDs
		h.peer = p
	}
}

func (h *QueueHook) ownNode(id string) bool {
	for _, n := range h.ownNodes {
		if strings.EqualFold(id, n) {
			return true
		}
	}
	return false
}

func NewQueueHook(s *stores.Storage, subs *topic.SubscriptionIndex, server *mqtt.Server, logger *slog.Logger, maxQueue int, opts ...QueueHookOption) *QueueHook {
	h := &QueueHook{
		store:             s,
		subs:              subs,
		server:            server,
		logger:            logger,
		maxQueueMessages:  maxQueue,
		persistent:        make(map[string]bool),
		offline:           make(map[string]struct{}),
		clientUsernames:   make(map[string]string),
		pendingByPacketID: make(map[string]map[uint16]string),
		pendingByUUID:     make(map[string]map[string]uint16),
		online:            make(map[string]*mqtt.Client),
		settling:          make(map[string]time.Time),
		acks:              make(chan queuedAck, 10000),
		stopAcks:          make(chan struct{}),
		acksDone:          make(chan struct{}),
	}
	for _, o := range opts {
		o(h)
	}
	h.hydratePersistentClients()
	go h.ackLoop()
	return h
}

func (h *QueueHook) hydratePersistentClients() {
	ctx := context.Background()
	err := h.store.Sessions.IterateSessions(ctx, func(info stores.SessionInfo) bool {
		if h.peerLink && !h.ownNode(info.NodeID) {
			return true
		}
		if !info.CleanSession {
			h.mu.Lock()
			h.persistent[info.ClientID] = true
			h.offline[info.ClientID] = struct{}{} // nobody is connected yet at hydrate time
			h.offlineCount.Store(int32(len(h.offline)))
			if info.Information != "" {
				var parsed struct {
					Username string `json:"Username"`
				}
				if json.Unmarshal([]byte(info.Information), &parsed) == nil && parsed.Username != "" {
					h.clientUsernames[info.ClientID] = parsed.Username
				}
			}
			h.mu.Unlock()
		}
		return true
	})
	if err != nil {
		h.logger.Error("queue hook: failed to hydrate persistent clients", "err", err)
	}
}

func (h *QueueHook) ID() string { return "monstermq-queue" }

func (h *QueueHook) Provides(b byte) bool {
	return bytes.Contains([]byte{
		mqtt.OnPublished,
		mqtt.OnSessionEstablished,
		mqtt.OnDisconnect,
		mqtt.OnClientExpired,
		mqtt.OnQosComplete,
		mqtt.StoredQueuedMessages,
	}, []byte{b})
}

// OnPublished resolves matching subscriptions via the in-memory subscription
// index, filters for persistent (clean=false) sessions the engine could not
// deliver to, and enqueues a copy of the message for each.
func (h *QueueHook) OnPublished(_ *mqtt.Client, pk packets.Packet) {
	if pk.Ignore {
		return // not delivered to online subscribers either
	}
	// Replicated wills are kept out like local ones, which never reach
	// OnPublished; snapshot values only fill the retained store.
	if f := pk.Forward; f != nil && (!h.peer.Queue || f.Will || f.Snapshot) {
		return
	}
	if h.offlineCount.Load() == 0 && h.settlingCount.Load() == 0 &&
		!slices.ContainsFunc(pk.Deliveries, func(d packets.Delivery) bool { return !d.Kept }) {
		return
	}

	ctx := context.Background()
	canonical := pk.TopicName
	if h.server != nil {
		if vr := h.server.VirtualTrees(); vr != nil {
			for _, name := range vr.Presentations(canonical) {
				h.enqueueOffline(ctx, pk, name, canonical)
			}
			return
		}
	}
	h.enqueueOffline(ctx, pk, canonical, canonical)
}

// enqueueOffline queues the message under one presentation name for the
// offline persistent sessions subscribed to it.
func (h *QueueHook) enqueueOffline(ctx context.Context, pk packets.Packet, name, canonical string) {
	subs, err := h.collectOfflineSubscribers(ctx, name, pk.Deliveries)
	if err != nil {
		h.logger.Warn("queue hook: collect offline subs failed", "topic", name, "err", err)
		return
	}
	if name != canonical && len(subs) > 0 {
		subs = slices.DeleteFunc(subs, func(id string) bool { return !h.allowedRead(id, canonical) })
	}
	if pk.Forward != nil {
		// The publisher of a replica was connected to the peer; its own offline
		// session here must not replay its message to it (plan 12.4, NoLocal).
		// The subscription index has no NoLocal flag, so the publisher is
		// skipped unconditionally.
		subs = slices.DeleteFunc(subs, func(id string) bool { return id == pk.Origin })
	}
	if len(subs) == 0 {
		return
	}

	now := time.Now()
	msg := stores.BrokerMessage{
		MessageUUID: uuid.NewString(),
		MessageID:   pk.PacketID,
		TopicName:   strings.Clone(name), // may point into a connection read buffer
		Payload:     append([]byte(nil), pk.Payload...),
		QoS:         pk.FixedHeader.Qos,
		IsRetain:    pk.FixedHeader.Retain,
		Time:        now.UTC(),
	}
	// Queued messages keep their properties and their expiry: the remaining
	// lifetime counts from now (the row's creation time) [MQTT-3.3.2-5].
	setV5Props(&msg, &pk.Properties)
	if pk.Expiry > 0 {
		remaining := pk.Expiry - now.Unix()
		if remaining <= 0 {
			return // already expired, nothing to queue
		}
		v := uint32(remaining)
		msg.MessageExpiryInterval = &v
	}
	result, err := h.store.Queue.EnqueueMultiLimited(ctx, msg, subs, int64(h.maxQueueMessages))
	if err != nil {
		h.logger.Warn("queue hook: enqueue failed", "topic", name, "n", len(subs), "err", err)
		return
	}
	if len(result.Rejected) > 0 {
		h.logger.Warn("queue hook: client queues full, message dropped", "topic", name, "clients", len(result.Rejected), "limit", h.maxQueueMessages)
	}
	h.replayMissed(result.Accepted)
}

// replayMissed sends a queued message to clients that have connected while it
// was published. Their replay may have ended before the message was queued. For
// a client that is still connecting, OnSessionEstablished does this.
func (h *QueueHook) replayMissed(clientIDs []string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, id := range clientIDs {
		if cl := h.online[id]; cl != nil {
			go h.replay(cl)
		}
	}
}

// collectOfflineSubscribers resolves the persisted subscription set for the
// topic via the in-memory dual index (O(1) exact + O(depth) wildcard) and
// keeps only persistent (clean=false) sessions that need the message from the
// queue. Whether a client is connected now does not tell that, because it can
// have reconnected since the engine delivered the message. So deliveries
// decides, and the connection state only selects the sessions to look at.
func (h *QueueHook) collectOfflineSubscribers(ctx context.Context, topicName string, deliveries []packets.Delivery) ([]string, error) {
	if h.subs == nil {
		return nil, nil
	}
	candidates := h.subs.FindSubscribers(topicName)
	if len(candidates) == 0 {
		return nil, nil
	}
	kept := make(map[string]bool, len(deliveries))
	for _, d := range deliveries {
		if d.Topic == topicName {
			kept[d.ClientID] = kept[d.ClientID] || d.Kept
		}
	}
	out := make([]string, 0, len(candidates))
	h.mu.RLock()
	for _, c := range candidates {
		got, routed := kept[c.ClientID]
		_, off := h.offline[c.ClientID]
		_, settling := h.settling[c.ClientID]
		if got || !off && !settling && !(routed && h.persistent[c.ClientID]) {
			continue
		}
		out = append(out, c.ClientID)
	}
	h.mu.RUnlock()
	return slices.DeleteFunc(out, func(id string) bool {
		// A client that has just come back without a persistent session gets
		// its messages only live.
		if h.server != nil {
			if cl, ok := h.server.Clients.Get(id); ok && !cl.Closed() && !isPersistent(cl) {
				return true
			}
		}
		// Defense-in-depth: check if the client is authorized to subscribe/read topicName
		return !h.allowedRead(id, topicName)
	}), nil
}

// allowedRead checks the read ACL of a (possibly offline) client.
func (h *QueueHook) allowedRead(cid, topicName string) bool {
	if h.server == nil {
		return true
	}
	var clientForCheck *mqtt.Client
	if cl, ok := h.server.Clients.Get(cid); ok {
		clientForCheck = cl
	} else {
		h.mu.RLock()
		uname := h.clientUsernames[cid]
		h.mu.RUnlock()
		clientForCheck = &mqtt.Client{
			ID: cid,
			Properties: mqtt.ClientProperties{
				Username: []byte(uname),
			},
		}
	}
	return h.server.Hooks().OnACLCheck(clientForCheck, topicName, false)
}

// OnSessionEstablished dequeues any stored messages for the (re)connecting
// client and writes them out as PUBLISH packets. Only runs for persistent
// (clean=false) sessions.
//
// The MQTT engine also maintains an in-memory inflight buffer per client that
// survives a clean=false disconnect (within the same process). On reconnect,
// the engine calls cl.ResendInflightMessages BEFORE this hook fires. So if the engine
// already had something to resend, the client just received it via that path
// and we must NOT also replay our DB queue, or every message arrives twice.
//
// Gating rule:
//   - in-memory inflight non-empty → in-process reconnect; handled in memory.
//     Purge our DB queue so it doesn't double-fire.
//   - in-memory inflight empty     → post-restart (or first attach); no in-memory
//     history. Drain our DB queue and replay.
func (h *QueueHook) OnSessionEstablished(cl *mqtt.Client, _ packets.Packet) {
	persistent := isPersistent(cl)
	h.mu.Lock()
	if !isCurrentClient(h.server, cl) {
		// A newer connection with this client ID took over while the hooks of
		// this one were still running; its own hook owns the session state.
		h.mu.Unlock()
		return
	}
	if persistent {
		h.persistent[cl.ID] = true
		h.clientUsernames[cl.ID] = string(cl.Properties.Username)
		h.online[cl.ID] = cl
		h.settleLocked(cl.ID)
	} else {
		delete(h.persistent, cl.ID)
		delete(h.clientUsernames, cl.ID)
		delete(h.online, cl.ID)
		delete(h.settling, cl.ID)
		h.settlingCount.Store(int32(len(h.settling)))
	}
	delete(h.offline, cl.ID)
	h.offlineCount.Store(int32(len(h.offline)))
	h.mu.Unlock()

	if cl.Properties.Clean {
		h.clearPendingAcks(cl.ID)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := h.store.Queue.PurgeForClient(ctx, cl.ID); err != nil {
			h.logger.Warn("queue hook: purge for clean client failed", "client", cl.ID, "err", err)
		}
		return
	}
	h.replay(cl)
}

func isPersistent(cl *mqtt.Client) bool {
	return !((cl.Properties.ProtocolVersion == 5 && cl.Properties.Props.SessionExpiryInterval == 0) || (cl.Properties.ProtocolVersion < 5 && cl.Properties.Clean))
}

// settleLocked marks a client as just connected for settleTime.
func (h *QueueHook) settleLocked(clientID string) {
	until := time.Now().Add(settleTime)
	h.settling[clientID] = until
	h.settlingCount.Store(int32(len(h.settling)))
	time.AfterFunc(settleTime, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.settling[clientID].Equal(until) { // not connected again since
			delete(h.settling, clientID)
			h.settlingCount.Store(int32(len(h.settling)))
		}
	})
}

// replay sends the queued messages of a client. A long queue continues in the
// background, because the broker must read acknowledgements and pings meanwhile.
// When the store fails, it tries again as long as the client stays connected.
func (h *QueueHook) replay(cl *mqtt.Client) {
	if more, err := h.replayQueued(cl, true); more || err != nil {
		go h.replayRest(cl, err)
	}
}

func (h *QueueHook) replayRest(cl *mqtt.Client, err error) {
	for more := true; more || err != nil; {
		failed := err != nil
		if failed {
			h.logger.Warn("queue hook: replay failed", "client", cl.ID, "err", err)
			time.Sleep(storeRetryDelay)
		}
		for h.pendingCount(cl.ID) >= replayPart && !cl.Closed() {
			time.Sleep(20 * time.Millisecond)
		}
		more, err = h.replayQueued(cl, failed)
	}
}

func (h *QueueHook) pendingCount(clientID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.pendingByPacketID[clientID])
}

var replaySeed = maphash.MakeSeed()

// replayQueued sends up to replayPart messages and reports whether there can be
// more. It returns an error only if the store failed. start makes messages
// available again that an earlier connection did not acknowledge.
func (h *QueueHook) replayQueued(cl *mqtt.Client, start bool) (more bool, err error) {
	lock := &h.replayLocks[maphash.String(replaySeed, cl.ID)%uint64(len(h.replayLocks))]
	lock.Lock()
	defer lock.Unlock()
	if cl.Closed() || !isCurrentClient(h.server, cl) {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if start {
		// This also writes the messages that still wait in memory.
		if err := h.store.Queue.ResetVisibility(ctx, cl.ID); err != nil {
			return false, fmt.Errorf("reset visibility: %w", err)
		}
	}

	for sent := 0; sent < replayPart; {
		batch, err := h.store.Queue.Dequeue(ctx, cl.ID, 100)
		if err != nil {
			return false, fmt.Errorf("dequeue: %w", err)
		}
		if len(batch) == 0 {
			return false, nil
		}
		sent += len(batch)
		for _, m := range batch {
			// Defense-in-depth: verify ACL authorization before writing packet to reconnected client
			if h.server != nil && !h.server.Hooks().OnACLCheck(cl, m.TopicName, false) {
				h.logger.Warn("queue hook: dropping queued message due to ACL denial on replay", "client", cl.ID, "topic", m.TopicName)
				if err := h.store.Queue.Ack(ctx, cl.ID, m.MessageUUID); err != nil {
					h.logger.Warn("queue hook: ack unauthorized message failed", "client", cl.ID, "uuid", m.MessageUUID, "err", err)
				}
				continue
			}

			// If message is already tracked as pending ack for this client (e.g. resent by engine in-process),
			// do not duplicate write or allocate a new packet ID.
			if h.isPendingAckUUID(cl.ID, m.MessageUUID) {
				continue
			}

			// A message whose expiry passed while the client was offline is not
			// delivered; one still alive carries its remaining lifetime [MQTT-3.3.2-5] [MQTT-3.3.2-6].
			var remaining int64
			if m.MessageExpiryInterval != nil && *m.MessageExpiryInterval > 0 {
				remaining = m.Time.Unix() + int64(*m.MessageExpiryInterval) - time.Now().Unix()
				if remaining <= 0 {
					if err := h.store.Queue.Ack(ctx, cl.ID, m.MessageUUID); err != nil {
						h.logger.Warn("queue hook: ack expired message failed", "client", cl.ID, "uuid", m.MessageUUID, "err", err)
					}
					continue
				}
			}

			pk := packets.Packet{
				FixedHeader: packets.FixedHeader{
					Type:   packets.Publish,
					Qos:    m.QoS,
					Retain: false,
				},
				TopicName:  m.TopicName,
				Payload:    m.Payload,
				Origin:     cl.ID,
				Properties: propsToPacket(m),
			}
			pk.Properties.MessageExpiryInterval = uint32(remaining)
			if remaining > 0 {
				pk.Created = time.Now().Unix()
				pk.Expiry = pk.Created + remaining
			}
			pk.Properties.SubscriptionIdentifier = h.subscriptionIdentifiers(cl, m.TopicName)

			if m.QoS == 0 {
				if err := cl.WritePacket(pk); err != nil {
					h.logger.Warn("queue hook: write packet failed", "client", cl.ID, "topic", m.TopicName, "err", err)
					return false, nil
				}
				if err := h.store.Queue.Ack(ctx, cl.ID, m.MessageUUID); err != nil {
					h.logger.Warn("queue hook: ack failed", "client", cl.ID, "uuid", m.MessageUUID, "err", err)
				}
			} else {
				// QoS 1 or QoS 2: allocate packet ID, add to inflight, and track correlation
				pid, err := cl.NextPacketID()
				if err != nil {
					h.logger.Warn("queue hook: next packet id failed", "client", cl.ID, "err", err)
					return false, nil
				}
				pk.PacketID = uint16(pid)
				if ok := cl.State.Inflight.Set(pk); ok {
					cl.State.Inflight.DecreaseSendQuota()
					if h.server != nil {
						atomic.AddInt64(&h.server.Info.Inflight, 1)
					}
				}
				h.recordPendingAck(cl.ID, pk.PacketID, m.MessageUUID)

				if err := cl.WritePacket(pk); err != nil {
					h.logger.Warn("queue hook: write packet failed", "client", cl.ID, "topic", m.TopicName, "err", err)
					cl.State.Inflight.Delete(pk.PacketID)
					cl.State.Inflight.IncreaseSendQuota()
					if h.server != nil {
						atomic.AddInt64(&h.server.Info.Inflight, -1)
					}
					h.deletePendingAck(cl.ID, pk.PacketID)
					return false, nil
				}
			}
		}
	}
	return true, nil
}

// subscriptionIdentifiers returns the MQTT v5 subscription identifiers of the
// client's subscriptions matching topicName, which a replayed queued message
// must carry like a live one [MQTT-3.3.4-3].
func (h *QueueHook) subscriptionIdentifiers(cl *mqtt.Client, topicName string) []int {
	if h.server == nil || cl.Properties.ProtocolVersion < 5 {
		return nil
	}
	sub, ok := h.server.Topics.Subscribers(topicName).Subscriptions[cl.ID]
	if !ok {
		return nil
	}
	return sub.SubscriptionIdentifiers()
}

func (h *QueueHook) recordPendingAck(clientID string, packetID uint16, messageUUID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.pendingByPacketID[clientID] == nil {
		h.pendingByPacketID[clientID] = make(map[uint16]string)
	}
	if h.pendingByUUID[clientID] == nil {
		h.pendingByUUID[clientID] = make(map[string]uint16)
	}
	h.pendingByPacketID[clientID][packetID] = messageUUID
	h.pendingByUUID[clientID][messageUUID] = packetID
}

func (h *QueueHook) isPendingAckUUID(clientID string, messageUUID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if m, ok := h.pendingByUUID[clientID]; ok {
		_, exists := m[messageUUID]
		return exists
	}
	return false
}

func (h *QueueHook) deletePendingAck(clientID string, packetID uint16) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if uuid, ok := h.pendingByPacketID[clientID][packetID]; ok {
		delete(h.pendingByPacketID[clientID], packetID)
		h.forgetPendingLocked(clientID, uuid)
	}
}

func (h *QueueHook) clearPendingAcks(clientID string) {
	h.mu.Lock()
	delete(h.pendingByPacketID, clientID)
	delete(h.pendingByUUID, clientID)
	h.mu.Unlock()
}

func (h *QueueHook) OnQosComplete(cl *mqtt.Client, pk packets.Packet) {
	if cl == nil || pk.PacketID == 0 {
		return
	}
	h.mu.Lock()
	uuid, ok := h.pendingByPacketID[cl.ID][pk.PacketID]
	delete(h.pendingByPacketID[cl.ID], pk.PacketID) // the client can use the id again
	h.mu.Unlock()
	if ok {
		// It counts as pending until it is deleted, so that no replay sends it again.
		select {
		case h.acks <- queuedAck{cl.ID, uuid}:
		case <-h.acksDone:
		}
	}
}

// ackLoop deletes completed messages from the queue, as many at once as have
// arrived during the last write. After a failure it tries again.
func (h *QueueHook) ackLoop() {
	defer close(h.acksDone)
	const maxAcks = 1000
	var batch []queuedAck
	for stopping := false; ; {
		if len(batch) == 0 && !stopping {
			select {
			case a := <-h.acks:
				batch = append(batch, a)
			case <-h.stopAcks:
				stopping = true
			}
		}
	drain:
		for len(batch) < maxAcks {
			select {
			case a := <-h.acks:
				batch = append(batch, a)
			default:
				break drain
			}
		}
		if len(batch) == 0 && stopping {
			return
		}
		if batch = h.ackBatch(batch); len(batch) == 0 {
			continue
		}
		if stopping {
			return // sent again after the restart
		}
		select {
		case <-time.After(storeRetryDelay):
		case <-h.stopAcks:
			stopping = true
		}
	}
}

// ackBatch returns the acknowledgements that could not be written.
func (h *QueueHook) ackBatch(batch []queuedAck) (failed []queuedAck) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	byClient := make(map[string][]string)
	for _, a := range batch {
		byClient[a.clientID] = append(byClient[a.clientID], a.uuid)
	}
	acker, canBatch := h.store.Queue.(stores.QueueBatchAcker)
	for clientID, uuids := range byClient {
		var err error
		if canBatch {
			err = acker.AckBatch(ctx, clientID, uuids)
		} else {
			for _, uuid := range uuids {
				if err = h.store.Queue.Ack(ctx, clientID, uuid); err != nil {
					break
				}
			}
		}
		if err != nil {
			h.logger.Warn("queue hook: ack failed on qos complete", "client", clientID, "n", len(uuids), "err", err)
			for _, uuid := range uuids {
				failed = append(failed, queuedAck{clientID, uuid})
			}
			continue
		}
		h.mu.Lock()
		for _, uuid := range uuids {
			h.forgetPendingLocked(clientID, uuid)
		}
		h.mu.Unlock()
	}
	return failed
}

// Stop writes the acknowledgements that still wait.
func (h *QueueHook) Stop() error {
	h.stopOnce.Do(func() { close(h.stopAcks) })
	<-h.acksDone
	return nil
}

// forgetPendingLocked removes a message whose packet id is already removed.
func (h *QueueHook) forgetPendingLocked(clientID, uuid string) {
	delete(h.pendingByUUID[clientID], uuid)
	if len(h.pendingByUUID[clientID]) == 0 {
		delete(h.pendingByPacketID, clientID)
		delete(h.pendingByUUID, clientID)
	}
}

func (h *QueueHook) OnDisconnect(cl *mqtt.Client, _ error, expire bool) {
	h.mu.Lock()
	if !isCurrentClient(h.server, cl) {
		h.mu.Unlock()
		return // the session lives on in the connection that took over
	}
	delete(h.online, cl.ID)
	if expire {
		delete(h.persistent, cl.ID)
		delete(h.offline, cl.ID)
		delete(h.clientUsernames, cl.ID)
	} else if h.persistent[cl.ID] {
		h.offline[cl.ID] = struct{}{}
		h.clientUsernames[cl.ID] = string(cl.Properties.Username)
	}
	h.offlineCount.Store(int32(len(h.offline)))
	h.mu.Unlock()
	if expire {
		h.clearPendingAcks(cl.ID)
	}
}

func (h *QueueHook) OnClientExpired(cl *mqtt.Client) {
	h.mu.Lock()
	delete(h.persistent, cl.ID)
	delete(h.offline, cl.ID)
	delete(h.online, cl.ID)
	delete(h.clientUsernames, cl.ID)
	h.offlineCount.Store(int32(len(h.offline)))
	h.mu.Unlock()
	h.clearPendingAcks(cl.ID)
}
