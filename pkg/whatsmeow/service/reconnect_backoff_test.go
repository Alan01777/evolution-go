package whatsmeow_service

import (
	"testing"
	"time"
)

func TestReconnectBackoffDoublesUpToTheCap(t *testing.T) {
	backoff := newReconnectBackoff()
	now := time.Date(2026, 12, 14, 4, 5, 0, 0, time.UTC)
	want := []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second, 40 * time.Second,
		80 * time.Second, 160 * time.Second, 5 * time.Minute, 5 * time.Minute}

	for i, expected := range want {
		delay, attempt, ok := backoff.schedule("instance", now)
		if !ok || delay != expected || attempt != i+1 {
			t.Fatalf("drop %d: got delay %s attempt %d ok %v; want %s, %d, true", i+1, delay, attempt, ok, expected, i+1)
		}
		now = now.Add(delay)
		backoff.done("instance")
		now = now.Add(3 * time.Second) // the server closes the new socket right away
	}
}

func TestReconnectBackoffDoesNotStackPendingReconnects(t *testing.T) {
	backoff := newReconnectBackoff()
	now := time.Now()

	if _, _, ok := backoff.schedule("instance", now); !ok {
		t.Fatal("first drop was not scheduled")
	}
	if _, _, ok := backoff.schedule("instance", now.Add(time.Second)); ok {
		t.Fatal("a second reconnect was scheduled while one is pending")
	}
	if _, _, ok := backoff.schedule("other", now); !ok {
		t.Fatal("another instance was blocked by the pending reconnect")
	}
}

func TestReconnectBackoffStartsOverAfterAStableConnection(t *testing.T) {
	backoff := newReconnectBackoff()
	now := time.Now()

	for i := 0; i < 4; i++ {
		delay, _, _ := backoff.schedule("instance", now)
		backoff.done("instance")
		now = now.Add(delay + time.Second)
	}

	delay, attempt, _ := backoff.schedule("instance", now.Add(reconnectQuietReset+time.Minute))
	if delay != reconnectBaseDelay || attempt != 1 {
		t.Fatalf("after a stable connection got delay %s attempt %d; want %s, 1", delay, attempt, reconnectBaseDelay)
	}
}
