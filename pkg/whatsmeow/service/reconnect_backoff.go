package whatsmeow_service

import (
	"sync"
	"time"
)

const (
	reconnectBaseDelay  = 5 * time.Second
	reconnectMaxDelay   = 5 * time.Minute
	reconnectQuietReset = 10 * time.Minute
)

// reconnectBackoff spaces out the restarts that follow a connection the server
// closed. Each drop shortly after a reconnect doubles the wait (5s, 10s, 20s...
// up to 5 minutes), so a server that keeps closing the socket is not hammered
// every few seconds; a connection that stays up for a while starts over at the
// base delay. It never gives up: the instance comes back on its own once the
// server accepts it again.
type reconnectBackoff struct {
	mu     sync.Mutex
	states map[string]*reconnectState
}

type reconnectState struct {
	attempts    int
	nextAttempt time.Time
	pending     bool
}

func newReconnectBackoff() *reconnectBackoff {
	return &reconnectBackoff{states: make(map[string]*reconnectState)}
}

// schedule reserves the next reconnect of instanceID and returns how long to
// wait before it. It returns false when a reconnect is already pending, so
// repeated Disconnected events do not stack up restarts.
func (b *reconnectBackoff) schedule(instanceID string, now time.Time) (time.Duration, int, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	state, ok := b.states[instanceID]
	if !ok {
		state = &reconnectState{}
		b.states[instanceID] = state
	}
	if state.pending {
		return 0, state.attempts, false
	}
	if now.Sub(state.nextAttempt) > reconnectQuietReset {
		state.attempts = 0
	}

	delay := reconnectBaseDelay
	for i := 0; i < state.attempts && delay < reconnectMaxDelay; i++ {
		delay *= 2
	}
	if delay > reconnectMaxDelay {
		delay = reconnectMaxDelay
	}

	state.attempts++
	state.pending = true
	state.nextAttempt = now.Add(delay)
	return delay, state.attempts, true
}

// done releases the reservation taken by schedule once the reconnect runs.
func (b *reconnectBackoff) done(instanceID string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if state, ok := b.states[instanceID]; ok {
		state.pending = false
	}
}
