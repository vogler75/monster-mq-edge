package integration

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"monstermq.io/edge/internal/broker"
	"monstermq.io/edge/internal/config"
	"monstermq.io/edge/internal/mqtt/packets"
	"monstermq.io/edge/internal/stores"
)

func pickFreeLoopbackPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("pick free port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func startRateLimitBroker(t *testing.T, maxPublishRate, maxSubscribeRate int, mutate ...func(*config.Config)) (*broker.Server, int) {
	t.Helper()
	port := pickFreeLoopbackPort(t)
	cfg := config.Default()
	cfg.NodeID = fmt.Sprintf("test-rl-%d", port)
	cfg.TCP.Enabled = true
	cfg.TCP.Address = "127.0.0.1"
	cfg.TCP.Port = port
	cfg.WS.Enabled = false
	cfg.GraphQL.Enabled = false
	cfg.Metrics.Enabled = false
	cfg.MaxPublishRate = maxPublishRate
	cfg.MaxSubscribeRate = maxSubscribeRate
	cfg.SQLite.Path = t.TempDir() + "/test.db"
	for _, fn := range mutate {
		fn(cfg)
	}

	srv, err := broker.New(cfg, slog.New(slog.DiscardHandler), nil)
	if err != nil {
		t.Fatalf("broker init: %v", err)
	}
	go func() { _ = srv.Serve() }()
	t.Cleanup(func() { srv.Close() })

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
		if err == nil {
			_ = c.Close()
			return srv, port
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("broker did not start listening on 127.0.0.1:%d", port)
	return nil, 0
}

// assertSocketClosed verifies the broker actually closed the TCP transport
// (producing io.EOF or a network error such as connection reset on the reader).
func assertSocketClosed(t *testing.T, rc *rawClient, label string, timeout time.Duration) {
	t.Helper()
	select {
	case <-rc.closed:
	case <-time.After(timeout):
		t.Fatalf("expected %s TCP socket to close (EOF/reset)", label)
	}
	if rc.closeErr == nil {
		t.Fatalf("expected %s close error (EOF or reset), got nil", label)
	}
	var netErr net.Error
	if !errors.Is(rc.closeErr, io.EOF) && !errors.Is(rc.closeErr, io.ErrUnexpectedEOF) && !errors.As(rc.closeErr, &netErr) {
		// On Windows/Linux, a TCP reset is a *net.OpError (which implements net.Error).
		t.Fatalf("expected %s EOF or network error on socket close, got %T: %v", label, rc.closeErr, rc.closeErr)
	}
}

func TestRateLimitMaxPublishRate(t *testing.T) {
	_, port := startRateLimitBroker(t, 20, 0)

	quiet, _ := dialRaw(t, port, rawConnect{ClientID: "quiet-pub", Version: 5, Clean: true})
	defer quiet.Close()

	v5, _ := dialRaw(t, port, rawConnect{ClientID: "fast-pub-v5", Version: 5, Clean: true})
	defer v5.Close()

	v3, _ := dialRaw(t, port, rawConnect{ClientID: "fast-pub-v3", Version: 4, Clean: true})
	defer v3.Close()

	// Publish well over 20 msg/s within a single 1s window.
	for i := 0; i < 60; i++ {
		_ = v5.Publish(rawPub{Topic: "rl/pub/v5", Payload: []byte("x"), QoS: 0})
		_ = v3.Publish(rawPub{Topic: "rl/pub/v3", Payload: []byte("x"), QoS: 0})
	}
	// Quiet client publishes below limit.
	for i := 0; i < 5; i++ {
		if rc := quiet.Publish(rawPub{Topic: "rl/pub/ok", Payload: []byte("x"), QoS: 1}); rc != 0 {
			t.Fatalf("quiet pub QoS1 failed: 0x%02x", rc)
		}
	}

	// MQTT 5 client should receive DISCONNECT with 0x96 (ErrMessageRateTooHigh) and actual TCP EOF/reset.
	select {
	case dc := <-v5.disconnect:
		if dc.ReasonCode != packets.ErrMessageRateTooHigh.Code {
			t.Fatalf("v5 disconnect reason = 0x%02x, want 0x%02x", dc.ReasonCode, packets.ErrMessageRateTooHigh.Code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("expected MQTT 5 client to receive DISCONNECT for exceeding MaxPublishRate")
	}
	assertSocketClosed(t, v5, "MQTT 5 publisher", 2*time.Second)

	// MQTT 3.1.1 client should be closed without a server-sent DISCONNECT packet.
	assertSocketClosed(t, v3, "MQTT 3.1.1 publisher", 3*time.Second)
	select {
	case dc := <-v3.disconnect:
		t.Fatalf("unexpected DISCONNECT packet sent to MQTT 3.1.1 client: %+v", dc)
	default:
	}

	// Quiet client must still be connected and able to publish.
	if rc := quiet.Publish(rawPub{Topic: "rl/pub/ok", Payload: []byte("still-alive"), QoS: 1}); rc != 0 {
		t.Fatalf("quiet client should remain connected, got rc=0x%02x", rc)
	}
}

func TestRateLimitRejectedPublishesCounted(t *testing.T) {
	srv, port := startRateLimitBroker(t, 20, 0, func(c *config.Config) {
		c.UserManagement.Enabled = true
		c.UserManagement.AnonymousEnabled = true
		c.UserManagement.AllowAnonymousLocalhost = false
	})

	// Restrict Anonymous to CanPublish=false so every publish is rejected by ACL.
	ctx := context.Background()
	anon := stores.User{
		Username:     "Anonymous",
		Enabled:      true,
		CanSubscribe: true,
		CanPublish:   false,
	}
	if err := srv.Storage().Users.UpdateUser(ctx, anon); err != nil {
		if err2 := srv.Storage().Users.CreateUser(ctx, anon); err2 != nil {
			t.Fatalf("configure Anonymous user: update=%v create=%v", err, err2)
		}
	}
	if err := srv.AuthCache().Refresh(ctx); err != nil {
		t.Fatalf("refresh auth cache: %v", err)
	}

	// Case 1: Rejected QoS 0 publishes (silently dropped by ACL) must still count toward MaxPublishRate.
	qos0Client, _ := dialRaw(t, port, rawConnect{ClientID: "acl-qos0", Version: 5, Clean: true})
	defer qos0Client.Close()
	for i := 0; i < 60; i++ {
		_ = qos0Client.Publish(rawPub{Topic: "forbidden/q0", Payload: []byte("x"), QoS: 0})
	}
	select {
	case dc := <-qos0Client.disconnect:
		if dc.ReasonCode != packets.ErrMessageRateTooHigh.Code {
			t.Fatalf("qos0 disconnect reason = 0x%02x, want 0x%02x", dc.ReasonCode, packets.ErrMessageRateTooHigh.Code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("expected client flooding rejected QoS 0 publishes to be disconnected")
	}
	assertSocketClosed(t, qos0Client, "ACL-rejected QoS 0 client", 2*time.Second)

	// Case 2: Rejected MQTT 5 QoS 1 publishes (PUBACK 0x87 NotAuthorized) must also count.
	qos1Client, _ := dialRaw(t, port, rawConnect{ClientID: "acl-qos1", Version: 5, Clean: true})
	defer qos1Client.Close()
	for i := 0; i < 40; i++ {
		rc := qos1Client.Publish(rawPub{Topic: "forbidden/q1", Payload: []byte("x"), QoS: 1})
		if rc == 0xFF {
			break // already disconnected by rate limiter
		}
		if rc != packets.ErrNotAuthorized.Code {
			t.Fatalf("expected NotAuthorized (0x%02x) PUBACK, got 0x%02x", packets.ErrNotAuthorized.Code, rc)
		}
	}
	select {
	case dc := <-qos1Client.disconnect:
		if dc.ReasonCode != packets.ErrMessageRateTooHigh.Code {
			t.Fatalf("qos1 disconnect reason = 0x%02x, want 0x%02x", dc.ReasonCode, packets.ErrMessageRateTooHigh.Code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("expected client flooding rejected QoS 1 publishes to be disconnected")
	}
	assertSocketClosed(t, qos1Client, "ACL-rejected QoS 1 client", 2*time.Second)
}

func TestRateLimitDisconnectDeliversLastWill(t *testing.T) {
	_, port := startRateLimitBroker(t, 20, 0)

	watcher, _ := dialRaw(t, port, rawConnect{ClientID: "will-watcher", Version: 5, Clean: true})
	defer watcher.Close()
	if rcs := watcher.Subscribe(packets.Subscription{Filter: "will/rl/#", Qos: 1}); len(rcs) != 1 || rcs[0] != 1 {
		t.Fatalf("watcher subscribe failed: %v", rcs)
	}

	v5, _ := dialRaw(t, port, rawConnect{
		ClientID:    "will-pub-v5",
		Version:     5,
		Clean:       true,
		WillTopic:   "will/rl/v5",
		WillPayload: []byte("v5-gone"),
		WillQoS:     1,
	})
	defer v5.Close()

	v3, _ := dialRaw(t, port, rawConnect{
		ClientID:    "will-pub-v3",
		Version:     4,
		Clean:       true,
		WillTopic:   "will/rl/v3",
		WillPayload: []byte("v3-gone"),
		WillQoS:     1,
	})
	defer v3.Close()

	// Continuously publish until the rate-limit ticker fires so the async
	// disconnect exercises the active read-loop path.
	stopPump := make(chan struct{})
	var wg sync.WaitGroup
	pump := func(c *rawClient, topic string) {
		defer wg.Done()
		for {
			select {
			case <-c.closed:
				return
			case <-stopPump:
				return
			default:
			}
			if rc := c.Publish(rawPub{Topic: topic, Payload: []byte("p"), QoS: 0}); rc == 0xFF {
				return
			}
			time.Sleep(time.Millisecond)
		}
	}
	wg.Add(2)
	go pump(v5, "data/v5")
	go pump(v3, "data/v3")
	defer func() {
		close(stopPump)
		wg.Wait()
	}()

	assertSocketClosed(t, v5, "MQTT 5 Will publisher", 3*time.Second)
	select {
	case dc := <-v5.disconnect:
		if dc.ReasonCode != packets.ErrMessageRateTooHigh.Code {
			t.Fatalf("v5 disconnect reason = 0x%02x, want 0x%02x", dc.ReasonCode, packets.ErrMessageRateTooHigh.Code)
		}
	default:
		// If the client was mid-write when the server closed the socket, TCP
		// may deliver a RST before the client reads the queued DISCONNECT frame.
	}
	assertSocketClosed(t, v3, "MQTT 3.1.1 Will publisher", 3*time.Second)

	wills := watcher.NextOnAll(3*time.Second, "will/rl/v5", "will/rl/v3")
	if string(wills["will/rl/v5"].Payload) != "v5-gone" {
		t.Fatalf("missing or wrong MQTT 5 Will: got %q, want %q", wills["will/rl/v5"].Payload, "v5-gone")
	}
	if string(wills["will/rl/v3"].Payload) != "v3-gone" {
		t.Fatalf("missing or wrong MQTT 3.1.1 Will: got %q, want %q", wills["will/rl/v3"].Payload, "v3-gone")
	}
}

func TestRateLimitMaxSubscribeRate(t *testing.T) {
	srv, port := startRateLimitBroker(t, 0, 20)

	fastSub, _ := dialRaw(t, port, rawConnect{ClientID: "fast-sub", Version: 5, Clean: true})
	defer fastSub.Close()
	if rcs := fastSub.Subscribe(packets.Subscription{Filter: "rl/sub/#", Qos: 0}); len(rcs) != 1 || rcs[0] != 0 {
		t.Fatalf("fast-sub subscribe failed: %v", rcs)
	}

	slowSub, _ := dialRaw(t, port, rawConnect{ClientID: "slow-sub", Version: 5, Clean: true})
	defer slowSub.Close()
	if rcs := slowSub.Subscribe(packets.Subscription{Filter: "rl/other/#", Qos: 0}); len(rcs) != 1 || rcs[0] != 0 {
		t.Fatalf("slow-sub subscribe failed: %v", rcs)
	}

	// Publish >20 messages via inline publisher so only outbound delivery is tested.
	for i := 0; i < 60; i++ {
		if err := srv.MQTT().Publish("rl/sub/data", []byte("x"), false, 0); err != nil {
			t.Fatalf("inline publish: %v", err)
		}
	}
	for i := 0; i < 5; i++ {
		if err := srv.MQTT().Publish("rl/other/data", []byte("y"), false, 0); err != nil {
			t.Fatalf("inline publish other: %v", err)
		}
	}

	select {
	case dc := <-fastSub.disconnect:
		if dc.ReasonCode != packets.ErrMessageRateTooHigh.Code {
			t.Fatalf("fast-sub disconnect reason = 0x%02x, want 0x%02x", dc.ReasonCode, packets.ErrMessageRateTooHigh.Code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("expected fast-sub to receive DISCONNECT for exceeding MaxSubscribeRate")
	}
	assertSocketClosed(t, fastSub, "fast-sub", 2*time.Second)

	// slow-sub must still be alive.
	if rc := slowSub.Publish(rawPub{Topic: "rl/check", Payload: []byte("ok"), QoS: 1}); rc != 0 {
		t.Fatalf("slow-sub should remain connected, got rc=0x%02x", rc)
	}
}
