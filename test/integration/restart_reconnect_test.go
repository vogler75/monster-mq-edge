package integration

import (
	"fmt"
	"sync"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"monstermq.io/edge/internal/config"
)

// A persistent client that reconnects again and again while messages arrive
// gets each of them.
func TestPersistentSessionReconnectsUnderLoad(t *testing.T) {
	port := 25052
	srv := startWithDB(t, port, t.TempDir()+"/reconnect.db", func(c *config.Config) {
		c.QueuedMessagesEnabled = true
	})
	defer srv.Close()

	var mu sync.Mutex
	got := map[string]int{}
	count := func() int { mu.Lock(); defer mu.Unlock(); return len(got) }
	connect := func() mqtt.Client {
		opts := persistentOpts(port, "roamer")
		opts.SetAutoReconnect(false)
		opts.SetDefaultPublishHandler(func(_ mqtt.Client, m mqtt.Message) {
			mu.Lock()
			got[fmt.Sprintf("%d/%s", m.Qos(), m.Payload())]++
			mu.Unlock()
		})
		c := mqtt.NewClient(opts)
		if tok := c.Connect(); !tok.WaitTimeout(5*time.Second) || tok.Error() != nil {
			t.Fatalf("connect: %v", tok.Error())
		}
		return c
	}
	sub := connect()
	if tok := sub.Subscribe("load/#", 2, nil); !tok.WaitTimeout(5*time.Second) || tok.Error() != nil {
		t.Fatalf("subscribe: %v", tok.Error())
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	sent := make([]int, 4)
	for p := range sent {
		pub := mqtt.NewClient(mqttOpts(port, fmt.Sprintf("load-pub-%d", p)))
		if tok := pub.Connect(); !tok.WaitTimeout(5*time.Second) || tok.Error() != nil {
			t.Fatalf("connect publisher: %v", tok.Error())
		}
		defer pub.Disconnect(100)
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				tok := pub.Publish("load/x", byte(1+p%2), false, fmt.Sprintf("%d-%d", p, sent[p]))
				if !tok.WaitTimeout(10*time.Second) || tok.Error() != nil {
					t.Errorf("publish: %v", tok.Error())
					return
				}
				sent[p]++
				time.Sleep(time.Millisecond)
			}
		}()
	}
	for i := 0; i < 60; i++ {
		time.Sleep(40 * time.Millisecond)
		if i%2 == 0 {
			sub.Disconnect(0)
			sub = connect()
		} else { // take over the session from the open connection
			old := sub
			sub = connect()
			old.Disconnect(0)
		}
	}
	close(stop)
	wg.Wait()
	total := 0
	for _, n := range sent {
		total += n
	}
	for end := time.Now().Add(15 * time.Second); count() < total && time.Now().Before(end); {
		time.Sleep(50 * time.Millisecond)
	}
	sub.Disconnect(100)

	mu.Lock()
	defer mu.Unlock()
	missing := 0
	for p, n := range sent {
		for i := range n {
			key := fmt.Sprintf("%d/%d-%d", 1+p%2, p, i)
			if got[key] == 0 {
				missing++
			}
		}
	}
	if missing > 0 {
		t.Fatalf("%d of %d messages missing", missing, total)
	}
	t.Logf("%d messages received", total)
}
