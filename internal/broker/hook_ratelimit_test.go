package broker

import (
	"errors"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"monstermq.io/edge/internal/mqtt"
	"monstermq.io/edge/internal/mqtt/packets"
)

func newTestClient(t *testing.T, srv *mqtt.Server, id string, inline bool) (*mqtt.Client, func()) {
	t.Helper()
	if inline {
		return srv.NewClient(nil, "inline", id, true), func() {}
	}
	c1, c2 := net.Pipe()
	cl := srv.NewClient(c1, "tcp", id, false)
	return cl, func() {
		_ = c1.Close()
		_ = c2.Close()
	}
}

func publishPacket(topic string) packets.Packet {
	return packets.Packet{
		FixedHeader: packets.FixedHeader{Type: packets.Publish},
		TopicName:   topic,
	}
}

func TestRateLimitHookProvides(t *testing.T) {
	pubOnly := NewRateLimitHook(nil, slog.New(slog.DiscardHandler), 10, 0)
	if !pubOnly.Provides(mqtt.OnPacketProcessed) {
		t.Fatal("expected OnPacketProcessed when maxPublishRate > 0")
	}
	if pubOnly.Provides(mqtt.OnPacketSent) {
		t.Fatal("did not expect OnPacketSent when maxSubscribeRate == 0")
	}

	subOnly := NewRateLimitHook(nil, slog.New(slog.DiscardHandler), 0, 10)
	if subOnly.Provides(mqtt.OnPacketProcessed) {
		t.Fatal("did not expect OnPacketProcessed when maxPublishRate == 0")
	}
	if !subOnly.Provides(mqtt.OnPacketSent) {
		t.Fatal("expected OnPacketSent when maxSubscribeRate > 0")
	}
}

func TestRateLimitHookPublishAndSubscribeThresholds(t *testing.T) {
	srv := mqtt.New(nil)
	defer srv.Close()

	h := NewRateLimitHook(srv, slog.New(slog.DiscardHandler), 5, 10)
	var mu sync.Mutex
	disconnected := make(map[*mqtt.Client]packets.Code)
	done := make(chan *mqtt.Client, 4)
	h.disconnectFn = func(cl *mqtt.Client, code packets.Code) {
		mu.Lock()
		disconnected[cl] = code
		mu.Unlock()
		done <- cl
	}

	clOK, cleanupOK := newTestClient(t, srv, "ok-client", false)
	defer cleanupOK()
	clPubOver, cleanupPub := newTestClient(t, srv, "pub-over", false)
	defer cleanupPub()
	clRejectedOver, cleanupRej := newTestClient(t, srv, "rej-over", false)
	defer cleanupRej()
	clSubOver, cleanupSub := newTestClient(t, srv, "sub-over", false)
	defer cleanupSub()
	clInline, cleanupInline := newTestClient(t, srv, "inline", true)
	defer cleanupInline()

	for _, cl := range []*mqtt.Client{clOK, clPubOver, clRejectedOver, clSubOver, clInline} {
		h.OnSessionEstablish(cl, packets.Packet{})
	}

	// At exact limit: must not disconnect. Non-PUBLISH packets must not count.
	for i := 0; i < 5; i++ {
		h.OnPacketProcessed(clOK, publishPacket("t"), nil)
	}
	for i := 0; i < 20; i++ {
		h.OnPacketProcessed(clOK, packets.Packet{FixedHeader: packets.FixedHeader{Type: packets.Pingreq}}, nil)
	}
	h.OnPublishBatchSent(clOK, 10)

	// PeerLink forwarded packets must not count toward client publish rate.
	for i := 0; i < 20; i++ {
		pk := publishPacket("t")
		pk.Forward = &packets.Forward{}
		h.OnPacketProcessed(clOK, pk, nil)
	}

	// Inline client must be ignored.
	for i := 0; i < 20; i++ {
		h.OnPacketProcessed(clInline, publishPacket("t"), nil)
	}
	h.OnPublishBatchSent(clInline, 50)

	// Exceed publish limit with accepted publishes (6 > 5), rejected publishes (6 > 5), and subscribe limit (11 > 10).
	for i := 0; i < 6; i++ {
		h.OnPacketProcessed(clPubOver, publishPacket("t"), nil)
		h.OnPacketProcessed(clRejectedOver, publishPacket("denied"), errors.New("rejected"))
	}
	h.OnPublishBatchSent(clSubOver, 11)

	h.checkAll()

	for i := 0; i < 3; i++ {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for disconnect %d/3", i+1)
		}
	}

	// Second tick with zero traffic should not disconnect anyone else or repeat disconnects.
	h.checkAll()
	select {
	case cl := <-done:
		t.Fatalf("unexpected extra disconnect for %s", cl.ID)
	case <-time.After(30 * time.Millisecond):
	}

	mu.Lock()
	defer mu.Unlock()
	if code, ok := disconnected[clPubOver]; !ok || code != packets.ErrMessageRateTooHigh {
		t.Fatalf("expected pub-over disconnected with ErrMessageRateTooHigh, got %v (%v)", ok, code)
	}
	if code, ok := disconnected[clRejectedOver]; !ok || code != packets.ErrMessageRateTooHigh {
		t.Fatalf("expected rej-over disconnected with ErrMessageRateTooHigh, got %v (%v)", ok, code)
	}
	if code, ok := disconnected[clSubOver]; !ok || code != packets.ErrMessageRateTooHigh {
		t.Fatalf("expected sub-over disconnected with ErrMessageRateTooHigh, got %v (%v)", ok, code)
	}
	if _, ok := disconnected[clOK]; ok {
		t.Fatal("ok-client should not have been disconnected")
	}
	if _, ok := disconnected[clInline]; ok {
		t.Fatal("inline client should not have been disconnected")
	}
}

func TestRateLimitHookSessionTakeoverIsolation(t *testing.T) {
	srv := mqtt.New(nil)
	defer srv.Close()

	h := NewRateLimitHook(srv, slog.New(slog.DiscardHandler), 5, 0)
	var mu sync.Mutex
	disconnected := make(map[*mqtt.Client]bool)
	done := make(chan struct{}, 2)
	h.disconnectFn = func(cl *mqtt.Client, _ packets.Code) {
		mu.Lock()
		disconnected[cl] = true
		mu.Unlock()
		done <- struct{}{}
	}

	oldConn, cleanupOld := newTestClient(t, srv, "same-id", false)
	defer cleanupOld()
	newConn, cleanupNew := newTestClient(t, srv, "same-id", false)
	defer cleanupNew()

	h.OnSessionEstablish(oldConn, packets.Packet{})
	for i := 0; i < 4; i++ {
		h.OnPacketProcessed(oldConn, publishPacket("t"), nil)
	}

	// New connection takes over the same client ID; old connection disconnects.
	h.OnSessionEstablish(newConn, packets.Packet{})
	h.OnDisconnect(oldConn, nil, false)

	// New connection publishes 3 messages (below limit of 5, even though 4+3=7).
	for i := 0; i < 3; i++ {
		h.OnPacketProcessed(newConn, publishPacket("t"), nil)
	}
	h.checkAll()

	select {
	case <-done:
		t.Fatal("replacement connection should not inherit old connection counters")
	case <-time.After(30 * time.Millisecond):
	}

	// Now exceed on new connection to verify old OnDisconnect did not remove newConn.
	for i := 0; i < 6; i++ {
		h.OnPacketProcessed(newConn, publishPacket("t"), nil)
	}
	h.checkAll()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("expected replacement connection to be tracked and disconnected when over limit")
	}

	mu.Lock()
	defer mu.Unlock()
	if !disconnected[newConn] {
		t.Fatal("expected newConn to be disconnected")
	}
}

func TestRateLimitHookLifecycle(t *testing.T) {
	srv := mqtt.New(nil)
	defer srv.Close()

	h := NewRateLimitHook(srv, slog.New(slog.DiscardHandler), 10, 10)
	h.interval = 10 * time.Millisecond
	if err := h.Init(nil); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := h.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	// Idempotent Stop.
	if err := h.Stop(); err != nil {
		t.Fatalf("second Stop: %v", err)
	}
}
