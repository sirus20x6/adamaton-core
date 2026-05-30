package workerregistry

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

// upsertSQL is the workers-table UPSERT executed at Register time.
// Mirrored by the heartbeat UPDATE below. NULLIF strips empty strings
// on optional text/inet columns so they land as SQL NULL.
//
// The status SET clause uses a CASE so operator-set lifecycle states
// (draining, maintenance, banned) survive a worker restart. Only the
// transient 'offline' state — which the worker itself wrote on a clean
// shutdown — gets flipped back to 'active' on reconnect.
const upsertSQL = `
INSERT INTO evo.workers (
  id, identity, hostname, tailscale_ip, declared_queues,
  cpu_arch, cpu_features, cpu_count, ram_gb,
  gpu_model, gpu_count, gpu_vram_gb, driver_version,
  status, last_heartbeat, last_seen
) VALUES (
  $1, $2, $3, NULLIF($4,'')::inet, $5,
  $6, $7, $8, $9,
  NULLIF($10,''), $11, $12, NULLIF($13,''),
  'active', NOW(), NOW()
)
ON CONFLICT (id) DO UPDATE SET
  identity        = EXCLUDED.identity,
  hostname        = EXCLUDED.hostname,
  tailscale_ip    = EXCLUDED.tailscale_ip,
  declared_queues = EXCLUDED.declared_queues,
  cpu_arch        = EXCLUDED.cpu_arch,
  cpu_features    = EXCLUDED.cpu_features,
  cpu_count       = EXCLUDED.cpu_count,
  ram_gb          = EXCLUDED.ram_gb,
  gpu_model       = EXCLUDED.gpu_model,
  gpu_count       = EXCLUDED.gpu_count,
  gpu_vram_gb     = EXCLUDED.gpu_vram_gb,
  driver_version  = EXCLUDED.driver_version,
  status          = CASE WHEN evo.workers.status IN ('draining','maintenance','banned') THEN evo.workers.status ELSE 'active' END,
  last_heartbeat  = NOW(),
  last_seen       = NOW()
`

// heartbeatSQL refreshes liveness columns plus the three telemetry
// columns added by migration 0010. cpu_pct/ram_used_gb/load_avg_1m are
// passed as `interface{}` from heartbeatLoop so NaN/missing readings
// land as SQL NULL instead of bogus zeros — see floatPtrOrNil in
// telemetry.go.
const heartbeatSQL = `UPDATE evo.workers
   SET last_heartbeat = NOW(),
       last_seen      = NOW(),
       cpu_pct        = $2,
       ram_used_gb    = $3,
       load_avg_1m    = $4
 WHERE id = $1`

const offlineSQL = `UPDATE evo.workers SET status = 'offline', last_seen = NOW() WHERE id = $1`

// sessionState carries the synchronisation bits that Close uses but
// the Session struct (defined in types.go) doesn't expose. Stored on
// the Session via the closeOnce field below.
type sessionState struct {
	once sync.Once
	err  error
}

// closeStates holds sync.Once state keyed by Session pointer. The
// Session struct in types.go is canonical and we cannot edit it, so we
// keep the idempotency state in a package-level map guarded by a mutex.
// Sessions are rare and short-lived; map churn is negligible.
var (
	closeStatesMu sync.Mutex
	closeStates   = map[*Session]*sessionState{}
)

func stateFor(s *Session) *sessionState {
	closeStatesMu.Lock()
	defer closeStatesMu.Unlock()
	st, ok := closeStates[s]
	if !ok {
		st = &sessionState{}
		closeStates[s] = st
	}
	return st
}

func clearState(s *Session) {
	closeStatesMu.Lock()
	defer closeStatesMu.Unlock()
	delete(closeStates, s)
}

// registerImpl detects capabilities, UPSERTs the worker row, and spawns
// the heartbeat goroutine. Returns a Session whose Close marks the
// worker offline and waits for the goroutine to exit.
func registerImpl(ctx context.Context, pool *pgxpool.Pool, opts RegisterOptions) (*Session, error) {
	if opts.Identity == "" {
		return nil, errors.New("workerregistry.Register: Identity is required")
	}
	if len(opts.DeclaredQueues) == 0 {
		return nil, errors.New("workerregistry.Register: DeclaredQueues must be non-empty")
	}
	if opts.Logger == nil {
		return nil, errors.New("workerregistry.Register: Logger is required")
	}
	if pool == nil {
		return nil, errors.New("workerregistry.Register: pool is required")
	}

	var caps Capabilities
	if opts.SkipHardwareDetection {
		// Cheap defaults only — no /proc reads, no subprocess execs. Tests
		// rely on this path to avoid touching the host. Node identity still
		// honours WORKER_HOSTNAME (resolveHostname) so the cheap path and
		// Detect() agree on the @suffix.
		caps = Capabilities{
			Hostname:    resolveHostname(opts.Logger),
			CPUArch:     runtime.GOARCH,
			CPUCount:    runtime.NumCPU(),
			CPUFeatures: []string{},
		}
	} else {
		caps = Detect(opts.Logger)
	}

	id := opts.IdentityOverride
	if id == "" {
		id = fmt.Sprintf("%s@%s", opts.Identity, caps.Hostname)
	}

	// ram_gb has no DEFAULT and no NULLIF in the SQL above, so when the
	// probe came up empty we pass an explicit nil so Postgres records
	// NULL rather than the meaningless integer 0.
	var ramArg interface{} = nil
	if caps.RAMGB > 0 {
		ramArg = caps.RAMGB
	}

	// cpu_features must always be a non-nil slice — pgx maps nil to NULL
	// for TEXT[] which is fine, but downstream readers expect an array.
	features := caps.CPUFeatures
	if features == nil {
		features = []string{}
	}

	// The caller's ctx is typically the SIGTERM root with no deadline; a
	// hung Postgres at startup would block Register indefinitely. Cap the
	// bootstrap UPSERT with an internal 30s timeout so detect() doesn't
	// silently turn into a deadlock at boot.
	upsertCtx, cancelUpsert := context.WithTimeout(ctx, 30*time.Second)
	defer cancelUpsert()
	if _, err := pool.Exec(upsertCtx, upsertSQL,
		id,                  // $1  id
		opts.Identity,       // $2  identity
		caps.Hostname,       // $3  hostname
		caps.TailscaleIP,    // $4  tailscale_ip (NULLIF '')
		opts.DeclaredQueues, // $5  declared_queues
		caps.CPUArch,        // $6  cpu_arch
		features,            // $7  cpu_features
		caps.CPUCount,       // $8  cpu_count
		ramArg,              // $9  ram_gb (nil => NULL)
		caps.GPUModel,       // $10 gpu_model (NULLIF '')
		caps.GPUCount,       // $11 gpu_count
		caps.GPUVRAMGB,      // $12 gpu_vram_gb
		caps.DriverVersion,  // $13 driver_version (NULLIF '')
	); err != nil {
		return nil, fmt.Errorf("workerregistry.Register: upsert evo.workers: %w", err)
	}

	period := opts.HeartbeatPeriod
	if period <= 0 {
		period = DefaultHeartbeatPeriod
	}

	// The heartbeat goroutine's lifecycle is tied to the caller's ctx —
	// when ctx cancels (typically SIGTERM root), the goroutine exits
	// cleanly. Close() also calls cancel() so a manual shutdown works
	// regardless of whether the caller's ctx is still live. This matches
	// the package doc in types.go.
	hbCtx, cancel := context.WithCancel(ctx)
	sess := &Session{
		ID:             id,
		DeclaredQueues: opts.DeclaredQueues,
		Capabilities:   caps,
		pool:           pool,
		logger:         opts.Logger,
		cancel:         cancel,
		done:           make(chan struct{}),
	}

	go heartbeatLoop(hbCtx, pool, sess.ID, period, opts.Logger, sess.done)

	opts.Logger.WithFields(logrus.Fields{
		"id":              sess.ID,
		"declared_queues": opts.DeclaredQueues,
		"cpu_arch":        caps.CPUArch,
		"cpu_count":       caps.CPUCount,
		"ram_gb":          caps.RAMGB,
		"gpu_model":       caps.GPUModel,
		"gpu_count":       caps.GPUCount,
		"gpu_vram_gb":     caps.GPUVRAMGB,
		"tailscale_ip":    caps.TailscaleIP,
		"heartbeat":       period.String(),
	}).Infof("Registered worker %s", sess.ID)

	return sess, nil
}

// heartbeatLoop refreshes evo.workers.last_heartbeat at the configured
// cadence until ctx is cancelled, and on each tick also samples live
// host telemetry (CPU %, RAM used GiB, 1-minute load avg) from /proc
// and writes them alongside the liveness columns. Transient DB errors
// are logged and swallowed — a dropped heartbeat just means dispatch
// will see a stale row for up to 90 s, not the end of the world.
//
// The CPU sampler needs a baseline snapshot to compute a delta, so the
// first tick after Register writes NULL for cpu_pct; from the second
// tick onward it reports the busy percentage over the elapsed period.
func heartbeatLoop(ctx context.Context, pool *pgxpool.Pool, id string, period time.Duration, logger *logrus.Logger, done chan struct{}) {
	defer close(done)

	// Per-worker phase jitter. A fleet that boots together (rolling deploy,
	// power-on) would otherwise tick in lockstep and slam evo.workers with
	// every heartbeat landing in the same instant. A one-time random startup
	// delay in [0, period) spreads the phase so writes arrive smeared across
	// the period instead of as a thundering herd. The cadence afterwards is
	// still exactly `period` via the ticker below.
	if jitter := heartbeatJitter(period); jitter > 0 {
		t := time.NewTimer(jitter)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
	}

	ticker := time.NewTicker(period)
	defer ticker.Stop()
	// Each tick gets a tight timeout so a hung DB connection can't pile
	// up Execs faster than they drain. Cap at half the heartbeat period
	// (so a stuck Exec is abandoned before the next tick arrives) or
	// 10 s, whichever is shorter.
	tickTimeout := period / 2
	if tickTimeout > 10*time.Second {
		tickTimeout = 10 * time.Second
	}
	if tickTimeout <= 0 {
		tickTimeout = time.Second
	}

	// Prime the CPU snapshot so the very first tick already has a
	// baseline to delta against, instead of burning the first heartbeat
	// writing NULL.
	prevCPU := readProcStat()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cpuPct, snap := sampleCPUPct(prevCPU)
			prevCPU = snap
			ramUsed := sampleMemUsedGB()
			load1m := sampleLoadAvg1m()

			hbCtx, cancel := context.WithTimeout(ctx, tickTimeout)
			_, err := pool.Exec(hbCtx, heartbeatSQL,
				id,
				floatPtrOrNil(cpuPct),
				floatPtrOrNil(ramUsed),
				floatPtrOrNil(load1m),
			)
			cancel()
			if err != nil {
				if logger != nil {
					logger.WithError(err).WithField("worker_id", id).Warn("heartbeat update failed")
				}
				continue
			}
		}
	}
}

// heartbeatJitter returns a one-time startup delay in [0, period) used to
// decorrelate the heartbeat phase across a fleet of workers. Returns 0 for a
// non-positive period so a degenerate config can't block boot. Full jitter
// (uniform over the whole period) maximises phase spread; the default
// math/rand source is sufficient — we want decorrelation, not unpredictability.
func heartbeatJitter(period time.Duration) time.Duration {
	if period <= 0 {
		return 0
	}
	return time.Duration(rand.Int63n(int64(period)))
}

// closeImpl cancels the heartbeat goroutine, waits up to 2 s for it to
// exit, then marks the worker offline. Idempotent — sync.Once on the
// per-session state guarantees subsequent calls return the cached
// result without re-running the offline UPDATE.
//
// The caller's ctx is intentionally NOT used for the offline UPDATE:
// during a SIGTERM shutdown the caller's ctx is typically already
// cancelled, which would cause pool.Exec to return context.Canceled
// immediately and leave the row pinned as 'active'. Instead we derive
// a fresh 5 s timeout from context.Background() so the worker can
// always announce its own departure.
//
// The package-level closeStates entry is freed on every exit path (via
// defer), not just the happy path. The sync.Once still enforces the
// "run cleanup body at most once" guarantee even after the map entry
// has been GC'd, because the *sessionState pointer captured here keeps
// the once alive for the duration of this call.
func (s *Session) closeImpl(_ context.Context) error {
	if s == nil {
		return nil
	}
	st := stateFor(s)
	defer clearState(s)
	st.once.Do(func() {
		if s.cancel != nil {
			s.cancel()
		}
		if s.done != nil {
			t := time.NewTimer(2 * time.Second)
			select {
			case <-s.done:
				t.Stop()
			case <-t.C:
				if s.logger != nil {
					s.logger.WithField("worker_id", s.ID).Warn("heartbeat goroutine did not exit within 2s")
				}
			}
		}
		if s.pool != nil && s.ID != "" {
			closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := s.pool.Exec(closeCtx, offlineSQL, s.ID); err != nil {
				st.err = fmt.Errorf("workerregistry.Close: mark offline: %w", err)
				return
			}
		}
	})
	return st.err
}
