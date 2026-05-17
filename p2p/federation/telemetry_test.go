package federation

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

func TestDrainEvents_InOrder(t *testing.T) {
	e := New()
	kinds := []string{"a", "b", "c", "d", "e"}
	for _, k := range kinds {
		if err := e.EmitEvent(types.TelemetryEvent{Kind: k}); err != nil {
			t.Fatalf("EmitEvent(%q) returned error: %v", k, err)
		}
	}

	drained := e.DrainEvents()
	if len(drained) != len(kinds) {
		t.Fatalf("drained length = %d, want %d", len(drained), len(kinds))
	}
	for i, k := range kinds {
		if drained[i].Kind != k {
			t.Errorf("drained[%d].Kind = %q, want %q", i, drained[i].Kind, k)
		}
	}

	// A second drain on an untouched engine must yield zero events.
	second := e.DrainEvents()
	if len(second) != 0 {
		t.Errorf("second drain length = %d, want 0", len(second))
	}
	if second == nil {
		t.Error("second drain returned nil, want non-nil empty slice")
	}
}

func TestDrainEvents_Isolation(t *testing.T) {
	e := New()
	if err := e.EmitEvent(types.TelemetryEvent{Kind: "first"}); err != nil {
		t.Fatalf("EmitEvent: %v", err)
	}

	drained := e.DrainEvents()
	if len(drained) != 1 || drained[0].Kind != "first" {
		t.Fatalf("drained = %+v, want [{Kind: first}]", drained)
	}

	// Emit more after drain; previously-drained slice must remain unchanged.
	if err := e.EmitEvent(types.TelemetryEvent{Kind: "second"}); err != nil {
		t.Fatalf("EmitEvent: %v", err)
	}

	if len(drained) != 1 || drained[0].Kind != "first" {
		t.Errorf("post-emit drained slice mutated: %+v", drained)
	}

	// Mutating the caller's slice must not poison the engine.
	drained[0].Kind = "mutated"
	next := e.DrainEvents()
	if len(next) != 1 || next[0].Kind != "second" {
		t.Errorf("engine drain after caller mutation = %+v, want [{Kind: second}]", next)
	}
}

func TestDrainEvents_EmptyIsNonNil(t *testing.T) {
	e := New()
	got := e.DrainEvents()
	if got == nil {
		t.Fatal("DrainEvents on fresh engine returned nil, want non-nil empty slice")
	}
	if len(got) != 0 {
		t.Errorf("DrainEvents on fresh engine returned %d events, want 0", len(got))
	}
}

func TestEmitEvent_AtTimeAutoFill(t *testing.T) {
	e := New()
	before := time.Now()
	if err := e.EmitEvent(types.TelemetryEvent{Kind: "auto"}); err != nil {
		t.Fatalf("EmitEvent: %v", err)
	}
	after := time.Now()

	drained := e.DrainEvents()
	if len(drained) != 1 {
		t.Fatalf("drained length = %d, want 1", len(drained))
	}
	got := drained[0].At
	if got.IsZero() {
		t.Fatal("event At is zero; expected auto-filled time")
	}
	if got.Before(before) || got.After(after) {
		t.Errorf("event At = %v, want in [%v, %v]", got, before, after)
	}
}

func TestEmitEvent_AtTimePreserved(t *testing.T) {
	e := New()
	want := time.Date(2024, 6, 15, 12, 34, 56, 789, time.UTC)
	if err := e.EmitEvent(types.TelemetryEvent{Kind: "fixed", At: want}); err != nil {
		t.Fatalf("EmitEvent: %v", err)
	}
	drained := e.DrainEvents()
	if len(drained) != 1 {
		t.Fatalf("drained length = %d, want 1", len(drained))
	}
	if !drained[0].At.Equal(want) {
		t.Errorf("event At = %v, want %v", drained[0].At, want)
	}
}

func TestEmitEvent_RingBufferEvictsOldest(t *testing.T) {
	e := New()
	total := telemetryCapacity + 5
	for i := 0; i < total; i++ {
		if err := e.EmitEvent(types.TelemetryEvent{Kind: fmt.Sprintf("k%d", i)}); err != nil {
			t.Fatalf("EmitEvent #%d: %v", i, err)
		}
	}

	drained := e.DrainEvents()
	if len(drained) != telemetryCapacity {
		t.Fatalf("drained length = %d, want %d", len(drained), telemetryCapacity)
	}

	// Oldest 5 must be evicted: first surviving event is "k5".
	wantFirst := fmt.Sprintf("k%d", total-telemetryCapacity)
	if drained[0].Kind != wantFirst {
		t.Errorf("drained[0].Kind = %q, want %q", drained[0].Kind, wantFirst)
	}

	// Newest event must be present at the end.
	wantLast := fmt.Sprintf("k%d", total-1)
	if drained[len(drained)-1].Kind != wantLast {
		t.Errorf("drained[last].Kind = %q, want %q", drained[len(drained)-1].Kind, wantLast)
	}

	// Spot-check that none of the evicted keys leaked through.
	evicted := map[string]struct{}{}
	for i := 0; i < total-telemetryCapacity; i++ {
		evicted[fmt.Sprintf("k%d", i)] = struct{}{}
	}
	for _, ev := range drained {
		if _, ok := evicted[ev.Kind]; ok {
			t.Errorf("evicted event %q leaked into drain", ev.Kind)
		}
	}
}

func TestEmitEvent_ConcurrentSafety(t *testing.T) {
	e := New()
	const goroutines = 100
	const perGoroutine = 10

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		g := g
		go func() {
			defer wg.Done()
			for i := 0; i < perGoroutine; i++ {
				_ = e.EmitEvent(types.TelemetryEvent{Kind: fmt.Sprintf("g%d-i%d", g, i)})
			}
		}()
	}
	wg.Wait()

	total := goroutines * perGoroutine
	want := total
	if want > telemetryCapacity {
		want = telemetryCapacity
	}
	drained := e.DrainEvents()
	if len(drained) != want {
		t.Errorf("drained length = %d, want %d", len(drained), want)
	}
}

func TestEmitEvent_AlwaysReturnsNil(t *testing.T) {
	e := New()
	cases := []types.TelemetryEvent{
		{},          // zero value
		{Kind: "k"}, // kind only
		{Kind: "k", Payload: map[string]any{"a": 1}}, // with payload
		{Kind: "k", At: time.Now()},                  // with time
		{Kind: "k", Payload: map[string]any{"a": 1}, At: time.Now()},
	}
	for i, tc := range cases {
		if err := e.EmitEvent(tc); err != nil {
			t.Errorf("EmitEvent case %d returned error: %v", i, err)
		}
	}

	// Push past capacity to confirm the eviction path also returns nil.
	for i := 0; i < telemetryCapacity+10; i++ {
		if err := e.EmitEvent(types.TelemetryEvent{Kind: "burst"}); err != nil {
			t.Errorf("EmitEvent post-capacity returned error: %v", err)
			break
		}
	}
}
