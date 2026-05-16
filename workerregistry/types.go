// Package workerregistry lets a Go worker process self-register its
// hardware capabilities and declared task queues into evo.workers,
// then heartbeat every 30 seconds so the DispatchWorkflow can route
// jobs to it.
//
// Every worker binary calls this once at startup:
//
//	sess, err := workerregistry.Register(ctx, pool, workerregistry.RegisterOptions{
//	    Identity:       "skills-worker",
//	    DeclaredQueues: []string{"skills"},
//	    Logger:         logger,
//	})
//	if err != nil { log.Fatalf(...) }
//	defer sess.Close(context.Background())
//
// The Session's lifecycle is tied to ctx — when ctx cancels (SIGTERM),
// the heartbeat goroutine exits cleanly and Close updates the row to
// status='offline'.
//
// All hardware detection (CPU arch, CPU features, RAM, GPU model + VRAM)
// is best-effort: a worker without nvidia-smi just reports gpu_model=NULL,
// not an error. Detection is done once at Register time; the heartbeat
// goroutine only refreshes last_heartbeat + last_seen.
package workerregistry

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

// DefaultHeartbeatPeriod is the cadence at which the heartbeat goroutine
// UPDATEs evo.workers.last_heartbeat. Dispatch SelectCandidates filters
// to workers with last_heartbeat > now() - 90s (3× this period), so a
// missed heartbeat takes up to 90 seconds to be reflected in routing.
const DefaultHeartbeatPeriod = 30 * time.Second

// RegisterOptions is the input to Register. Only Identity, DeclaredQueues,
// and the pool are required; everything else has a sensible default.
type RegisterOptions struct {
	// Identity is the human-readable worker label, e.g. "skills-worker",
	// "evo-worker". Combined with hostname it produces the durable
	// primary key in evo.workers (e.g. "skills-worker@pi"). Required.
	Identity string

	// DeclaredQueues lists the Temporal task queues this worker polls.
	// Workers that poll multiple queues should list all of them so
	// SelectCandidates can match any. Required (empty = useless worker).
	DeclaredQueues []string

	// Logger is used for heartbeat-failure warnings and the initial
	// detection summary log. Required.
	Logger *logrus.Logger

	// HeartbeatPeriod overrides the default 30 second cadence. Mostly
	// useful for tests; production should keep the default.
	HeartbeatPeriod time.Duration

	// IdentityOverride pins the evo.workers primary key. Empty = the
	// default `{Identity}@{hostname}` is used. Reserved for future
	// crypto layer where the pubkey fingerprint becomes the ID.
	IdentityOverride string

	// SkipHardwareDetection short-circuits the CPU/RAM/GPU probes —
	// the row is inserted with NULL/empty hardware columns. Tests use
	// this to avoid /proc + nvidia-smi side effects.
	SkipHardwareDetection bool
}

// Capabilities is the snapshot of detected hardware/runtime properties
// at Register time. Stored as columns on evo.workers. The detect.go
// helpers in this package produce one of these; tests can construct
// one directly and pass it via the (future) WithCapabilities option.
type Capabilities struct {
	Hostname       string
	CPUArch        string   // "amd64" | "arm64" | "riscv64" | ...
	CPUFeatures    []string // ["avx2", "sse4_2", "neon", ...]
	CPUCount       int
	RAMGB          int
	GPUModel       string   // empty when no GPU
	GPUCount       int
	GPUVRAMGB      int
	DriverVersion  string
	TailscaleIP    string   // empty when not on tailnet
}

// Session represents an active worker registration. Closing the session
// marks the worker offline in evo.workers and stops the heartbeat
// goroutine. Sessions are not safe to share across goroutines beyond
// the implicit safety of the embedded pgxpool.Pool.
type Session struct {
	// ID is the row's primary key in evo.workers — opaque to callers
	// but exposed for activity logs and tests.
	ID string

	// DeclaredQueues mirrors RegisterOptions.DeclaredQueues so callers
	// don't need to thread it separately.
	DeclaredQueues []string

	// Capabilities holds the detection snapshot for log/debug use.
	Capabilities Capabilities

	pool   *pgxpool.Pool
	logger *logrus.Logger
	cancel context.CancelFunc
	done   chan struct{}
}

// Close marks the worker as offline (status='offline') in evo.workers
// and waits for the heartbeat goroutine to exit. Safe to call multiple
// times — subsequent calls are no-ops.
//
// The passed ctx is used only for the UPDATE — pass a fresh
// context.Background() with a timeout if the parent context has
// already been cancelled by a SIGTERM signal handler.
func (s *Session) Close(ctx context.Context) error {
	// Implementation lives in register.go (Phase 2A).
	if s == nil {
		return nil
	}
	return s.closeImpl(ctx)
}

// Register inserts (or upserts) this worker's row into evo.workers,
// spawns the heartbeat goroutine, and returns a Session. Implementation
// lives in register.go (Phase 2A).
func Register(ctx context.Context, pool *pgxpool.Pool, opts RegisterOptions) (*Session, error) {
	return registerImpl(ctx, pool, opts)
}
