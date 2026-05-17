package federation

import (
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// EmitEvent appends a telemetry event to the in-memory ring buffer. If the
// event's At field is the zero time, it is populated with time.Now() as a
// convenience for external callers. The buffer evicts the oldest event when
// it reaches telemetryCapacity. Always returns nil in v0.
func (e *Engine) EmitEvent(event types.TelemetryEvent) error {
	if event.At.IsZero() {
		event.At = time.Now()
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.emitLocked(event)
	return nil
}

// DrainEvents atomically swaps the telemetry buffer: returns the current
// events slice (in emission order) and replaces it with a fresh empty slice.
// The returned slice is the caller's to mutate. An empty buffer yields a
// non-nil zero-length slice.
func (e *Engine) DrainEvents() []types.TelemetryEvent {
	e.mu.Lock()
	defer e.mu.Unlock()
	drained := e.events
	e.events = make([]types.TelemetryEvent, 0, 64)
	if drained == nil {
		return make([]types.TelemetryEvent, 0)
	}
	return drained
}
