package mqtt

import (
	"bytes"
	"errors"
	"net"
	"testing"
	"time"

	"monstermq.io/edge/internal/mqtt/packets"
)

type allowAllTestHook struct{ HookBase }

func (h *allowAllTestHook) ID() string { return "allow-all-test" }
func (h *allowAllTestHook) Provides(b byte) bool {
	return b == OnConnectAuthenticate || b == OnACLCheck
}
func (h *allowAllTestHook) OnConnectAuthenticate(_ *Client, _ packets.Packet) bool { return true }
func (h *allowAllTestHook) OnACLCheck(_ *Client, _ string, _ bool) bool            { return true }

func TestClientReadPreservesStopCauseOnAsyncStop(t *testing.T) {
	srv := New(nil)
	defer srv.Close()

	serverConn, peerConn := net.Pipe()
	defer peerConn.Close()

	cl := srv.NewClient(serverConn, "tcp", "async-stop", false)

	// Send one PINGREQ so Read enters packetHandler.
	var buf bytes.Buffer
	ping := packets.Packet{FixedHeader: packets.FixedHeader{Type: packets.Pingreq}}
	if err := ping.PingreqEncode(&buf); err != nil {
		t.Fatalf("encode pingreq: %v", err)
	}
	go func() { _, _ = peerConn.Write(buf.Bytes()) }()

	inHandler := make(chan struct{})
	releaseHandler := make(chan struct{})
	readErr := make(chan error, 1)
	go func() {
		readErr <- cl.Read(func(_ *Client, _ packets.Packet) error {
			close(inHandler)
			<-releaseHandler
			return nil
		})
	}()

	<-inHandler
	// Simulate an async rate-limit disconnect stopping the client while
	// packetHandler is mid-execution.
	cl.Stop(packets.ErrMessageRateTooHigh)
	close(releaseHandler)

	select {
	case err := <-readErr:
		if !errors.Is(err, packets.ErrMessageRateTooHigh) {
			t.Fatalf("Read() err = %v, want %v", err, packets.ErrMessageRateTooHigh)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Read() did not return after Stop")
	}
}

func TestClientReadReturnsNilOnGracefulDisconnect(t *testing.T) {
	srv := New(nil)
	defer srv.Close()

	serverConn, peerConn := net.Pipe()
	defer peerConn.Close()

	cl := srv.NewClient(serverConn, "tcp", "graceful-stop", false)

	var buf bytes.Buffer
	ping := packets.Packet{FixedHeader: packets.FixedHeader{Type: packets.Pingreq}}
	if err := ping.PingreqEncode(&buf); err != nil {
		t.Fatalf("encode pingreq: %v", err)
	}
	go func() { _, _ = peerConn.Write(buf.Bytes()) }()

	readErr := make(chan error, 1)
	go func() {
		readErr <- cl.Read(func(c *Client, _ packets.Packet) error {
			// Mirrors processDisconnect calling cl.Stop(packets.CodeDisconnect)
			// and returning nil so EstablishConnection suppresses the Will.
			c.Stop(packets.CodeDisconnect)
			return nil
		})
	}()

	select {
	case err := <-readErr:
		if err != nil {
			t.Fatalf("Read() err = %v, want nil on graceful disconnect", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Read() did not return after graceful Stop")
	}
}

func dialPipeClient(t *testing.T, srv *Server, connectPk packets.Packet) (net.Conn, <-chan struct{}) {
	t.Helper()
	serverConn, peerConn := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = srv.EstablishConnection("pipe", serverConn)
	}()

	var buf bytes.Buffer
	if err := connectPk.ConnectEncode(&buf); err != nil {
		t.Fatalf("encode connect: %v", err)
	}
	if _, err := peerConn.Write(buf.Bytes()); err != nil {
		t.Fatalf("write connect: %v", err)
	}

	// Read CONNACK so the session is established.
	_ = peerConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var ack [32]byte
	n, err := peerConn.Read(ack[:])
	if err != nil || n < 4 || ack[0]>>4 != packets.Connack || ack[3] != 0 {
		t.Fatalf("read connack: n=%d err=%v bytes=%x", n, err, ack[:n])
	}
	_ = peerConn.SetReadDeadline(time.Time{})
	return peerConn, done
}

// Regression test: a client that sends a normal DISCONNECT and closes its
// socket while outbound packets are still queued for it must NOT trigger its
// Last Will, even if the broker's writer hits a write error while flushing.
func TestGracefulDisconnectWithQueuedWritesDoesNotPublishWill(t *testing.T) {
	for _, protoVer := range []byte{4, 5} {
		name := "mqtt311"
		if protoVer == 5 {
			name = "mqtt5"
		}
		t.Run(name, func(t *testing.T) {
			for iter := 0; iter < 5; iter++ {
				srv := New(&Options{InlineClient: true})
				if err := srv.AddHook(new(allowAllTestHook), nil); err != nil {
					t.Fatalf("add allow hook: %v", err)
				}
				defer srv.Close()

				willReceived := make(chan string, 1)
				if err := srv.Subscribe("will/graceful", 1, func(_ *Client, _ packets.Subscription, pk packets.Packet) {
					select {
					case willReceived <- string(pk.Payload):
					default:
					}
				}); err != nil {
					t.Fatalf("subscribe will: %v", err)
				}

				connPk := packets.Packet{
					FixedHeader:     packets.FixedHeader{Type: packets.Connect},
					ProtocolVersion: protoVer,
					Connect: packets.ConnectParams{
						ProtocolName:     []byte("MQTT"),
						ClientIdentifier: "graceful-will-client",
						Clean:            true,
						Keepalive:        60,
						WillFlag:         true,
						WillTopic:        "will/graceful",
						WillPayload:      []byte("unexpected-will"),
						WillQos:          1,
					},
				}
				peerConn, done := dialPipeClient(t, srv, connPk)

				// Subscribe the client to flood/# so we can queue outbound
				// writes to it right before DISCONNECT.
				subPk := packets.Packet{
					FixedHeader:     packets.FixedHeader{Type: packets.Subscribe, Qos: 1},
					ProtocolVersion: protoVer,
					PacketID:        1,
					Filters:         packets.Subscriptions{{Filter: "flood/#", Qos: 0}},
				}
				var subBuf bytes.Buffer
				if err := subPk.SubscribeEncode(&subBuf); err != nil {
					t.Fatalf("encode subscribe: %v", err)
				}
				if _, err := peerConn.Write(subBuf.Bytes()); err != nil {
					t.Fatalf("write subscribe: %v", err)
				}
				_ = peerConn.SetReadDeadline(time.Now().Add(2 * time.Second))
				var suback [32]byte
				if _, err := peerConn.Read(suback[:]); err != nil {
					t.Fatalf("read suback: %v", err)
				}
				_ = peerConn.SetReadDeadline(time.Time{})

				// Stop reading on peerConn and queue outbound publishes so the
				// server writer blocks on net.Pipe() Write.
				for i := 0; i < 8; i++ {
					if err := srv.Publish("flood/msg", bytes.Repeat([]byte("a"), 512), false, 0); err != nil {
						t.Fatalf("inline publish: %v", err)
					}
				}

				// Send a valid graceful DISCONNECT (reason 0x00) and close the
				// socket immediately, causing the blocked writer to fail and
				// call cl.Stop(writeErr) during processDisconnect's writeAndWait.
				discPk := packets.Packet{
					FixedHeader:     packets.FixedHeader{Type: packets.Disconnect},
					ProtocolVersion: protoVer,
					ReasonCode:      packets.CodeDisconnect.Code,
				}
				var discBuf bytes.Buffer
				if err := discPk.DisconnectEncode(&discBuf); err != nil {
					t.Fatalf("encode disconnect: %v", err)
				}
				if _, err := peerConn.Write(discBuf.Bytes()); err != nil {
					t.Fatalf("write disconnect: %v", err)
				}
				_ = peerConn.Close()

				select {
				case <-done:
				case <-time.After(3 * time.Second):
					t.Fatal("EstablishConnection did not exit")
				}

				select {
				case got := <-willReceived:
					t.Fatalf("iter %d: graceful DISCONNECT published Last Will %q", iter, got)
				case <-time.After(50 * time.Millisecond):
				}
			}
		})
	}
}

// Preserves the MQTT 5 DISCONNECT with Will Message (reason code 0x04) exception.
func TestDisconnectWithWillMessageStillPublishesWill(t *testing.T) {
	srv := New(&Options{InlineClient: true})
	if err := srv.AddHook(new(allowAllTestHook), nil); err != nil {
		t.Fatalf("add allow hook: %v", err)
	}
	defer srv.Close()

	willReceived := make(chan string, 1)
	if err := srv.Subscribe("will/explicit", 1, func(_ *Client, _ packets.Subscription, pk packets.Packet) {
		select {
		case willReceived <- string(pk.Payload):
		default:
		}
	}); err != nil {
		t.Fatalf("subscribe will: %v", err)
	}

	connPk := packets.Packet{
		FixedHeader:     packets.FixedHeader{Type: packets.Connect},
		ProtocolVersion: 5,
		Connect: packets.ConnectParams{
			ProtocolName:     []byte("MQTT"),
			ClientIdentifier: "explicit-will-client",
			Clean:            true,
			Keepalive:        60,
			WillFlag:         true,
			WillTopic:        "will/explicit",
			WillPayload:      []byte("explicit-will-payload"),
			WillQos:          1,
		},
	}
	peerConn, done := dialPipeClient(t, srv, connPk)

	discPk := packets.Packet{
		FixedHeader:     packets.FixedHeader{Type: packets.Disconnect},
		ProtocolVersion: 5,
		ReasonCode:      packets.CodeDisconnectWillMessage.Code,
	}
	var discBuf bytes.Buffer
	if err := discPk.DisconnectEncode(&discBuf); err != nil {
		t.Fatalf("encode disconnect: %v", err)
	}
	if _, err := peerConn.Write(discBuf.Bytes()); err != nil {
		t.Fatalf("write disconnect: %v", err)
	}
	_ = peerConn.Close()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("EstablishConnection did not exit")
	}

	select {
	case got := <-willReceived:
		if got != "explicit-will-payload" {
			t.Fatalf("will payload = %q, want %q", got, "explicit-will-payload")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected DISCONNECT with reason code 0x04 to publish Last Will")
	}
}
