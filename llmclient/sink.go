package llmclient

import (
	"context"
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

// Sink size + flush knobs are tuned for the heaviest current caller
// (r2g extract bursts, hundreds of LLM calls per ingest). Drop-on-full
// keeps the hot path free if Postgres wedges.
const (
	defaultSinkBuffer   = 4096
	defaultBatchSize    = 100
	defaultFlushTimeout = 250 * time.Millisecond
	defaultWorkers      = 2
)

// SinkMetrics holds the Prometheus collectors. Caller registers them
// once at service startup with prometheus.MustRegister.
type SinkMetrics struct {
	Enqueued       prometheus.Counter
	Written        prometheus.Counter
	Dropped        prometheus.Counter
	WriteErrors    prometheus.Counter
	BatchSize      prometheus.Histogram
	BatchLatencyMs prometheus.Histogram
}

// NewSinkMetrics constructs the collectors. Caller is responsible for
// registering them with a prometheus.Registerer (typically the default
// registry). Returning the value rather than registering here lets tests
// instantiate without touching the global registry.
func NewSinkMetrics() *SinkMetrics {
	return &SinkMetrics{
		Enqueued: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "llmclient_traces_enqueued_total",
			Help: "Trace rows enqueued to the TraceSink.",
		}),
		Written: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "llmclient_traces_written_total",
			Help: "Trace rows successfully written to Postgres.",
		}),
		Dropped: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "llmclient_traces_dropped_total",
			Help: "Trace rows dropped because the sink buffer was full. Loud signal that Postgres is wedged or the sink is undersized.",
		}),
		WriteErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "llmclient_trace_write_errors_total",
			Help: "Batch INSERT failures (transport, constraint, etc.).",
		}),
		BatchSize: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "llmclient_trace_batch_size",
			Help:    "Rows per flushed batch.",
			Buckets: []float64{1, 5, 10, 25, 50, 100, 200},
		}),
		BatchLatencyMs: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "llmclient_trace_batch_latency_ms",
			Help:    "Wall time to write a flushed batch to Postgres, milliseconds.",
			Buckets: []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 5000},
		}),
	}
}

// Register registers every collector on r. Call once at service startup;
// re-registration on the same registry panics by design.
func (m *SinkMetrics) Register(r prometheus.Registerer) {
	r.MustRegister(m.Enqueued, m.Written, m.Dropped, m.WriteErrors, m.BatchSize, m.BatchLatencyMs)
}

// SinkConfig tunes the TraceSink. Zero values fall back to defaults.
type SinkConfig struct {
	Pool       *pgxpool.Pool
	Buffer     int
	BatchSize  int
	FlushEvery time.Duration
	Workers    int
	Logger     *logrus.Logger
	Metrics    *SinkMetrics
}

// TraceSink buffers traceRow values and writes them in batches.
// Lifecycle: NewSink → call Enqueue from any goroutine → Stop on shutdown.
type TraceSink struct {
	pool      *pgxpool.Pool
	ch        chan traceRow
	batchSize int
	flushEvry time.Duration
	logger    *logrus.Logger
	metrics   *SinkMetrics

	stopOnce sync.Once
	wg       sync.WaitGroup
	dropped  atomic.Int64
}

// NewSink builds a TraceSink and starts its worker goroutines. The
// returned sink is ready to receive Enqueue calls immediately.
func NewSink(cfg SinkConfig) *TraceSink {
	buf := cfg.Buffer
	if buf <= 0 {
		buf = defaultSinkBuffer
	}
	bs := cfg.BatchSize
	if bs <= 0 {
		bs = defaultBatchSize
	}
	fe := cfg.FlushEvery
	if fe <= 0 {
		fe = defaultFlushTimeout
	}
	workers := cfg.Workers
	if workers <= 0 {
		workers = defaultWorkers
	}
	logger := cfg.Logger
	if logger == nil {
		logger = logrus.New()
		logger.SetLevel(logrus.WarnLevel)
	}

	s := &TraceSink{
		pool:      cfg.Pool,
		ch:        make(chan traceRow, buf),
		batchSize: bs,
		flushEvry: fe,
		logger:    logger,
		metrics:   cfg.Metrics,
	}
	for i := 0; i < workers; i++ {
		s.wg.Add(1)
		go s.loop()
	}
	return s
}

// Enqueue is the hot path. Non-blocking: if the buffer is full, the row
// is dropped and the dropped counter is incremented.
func (s *TraceSink) Enqueue(r traceRow) {
	if s == nil || s.pool == nil {
		// Tracing disabled — silently no-op so callers compile against the
		// sink without forcing every test to wire a real DB.
		return
	}
	if s.metrics != nil {
		s.metrics.Enqueued.Inc()
	}
	select {
	case s.ch <- r:
	default:
		s.dropped.Add(1)
		if s.metrics != nil {
			s.metrics.Dropped.Inc()
		}
	}
}

// Dropped returns the total dropped count since creation. Exposed for
// tests; production should read it via the Prometheus counter.
func (s *TraceSink) Dropped() int64 { return s.dropped.Load() }

// Stop drains the buffer, flushes any pending rows, then waits for
// workers to exit. Safe to call multiple times.
func (s *TraceSink) Stop(ctx context.Context) {
	s.stopOnce.Do(func() {
		close(s.ch)
	})
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		s.logger.WithError(ctx.Err()).Warn("TraceSink.Stop: context expired before all workers drained")
	}
}

// loop is the per-worker drain. Flushes when either the batch fills or
// the flush timer fires, whichever comes first.
//
// Timer discipline: `time.NewTimer` fires once; we MUST re-arm it on
// every iteration (after flush + after an empty-fire) or the goroutine
// goes deaf — a previous bug had `flush()` return early on an empty
// batch without calling Reset, which silently dropped every trace
// after the first 250ms cycle.
func (s *TraceSink) loop() {
	defer s.wg.Done()
	batch := make([]traceRow, 0, s.batchSize)
	t := time.NewTimer(s.flushEvry)
	defer t.Stop()

	flush := func() {
		if len(batch) > 0 {
			s.write(batch)
			batch = batch[:0]
		}
		t.Reset(s.flushEvry)
	}

	for {
		select {
		case r, ok := <-s.ch:
			if !ok {
				flush()
				return
			}
			batch = append(batch, r)
			if len(batch) >= s.batchSize {
				flush()
			}
		case <-t.C:
			flush()
		}
	}
}

const insertSession = `
INSERT INTO evo.llm_sessions (id, kind, external_id)
VALUES ($1, $2, $3)
ON CONFLICT (id) DO NOTHING
`

const insertTrace = `
INSERT INTO evo.llm_traces
  (id, session_id, previous_trace_id, model_id, stage,
   skill_context, memory_context, prompt, response,
   input_tokens, output_tokens, latency_ms, metadata)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
`

func (s *TraceSink) write(batch []traceRow) {
	if s.metrics != nil {
		s.metrics.BatchSize.Observe(float64(len(batch)))
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Lazy-upsert sessions then pipeline trace inserts in one round trip.
	// pgx.Batch sends N statements over one connection and pipelines
	// responses — much cheaper than N round-trips, and avoids COPY's
	// stream-open cost for our batch sizes.
	b := &pgx.Batch{}
	seenSession := map[string]struct{}{}
	for _, r := range batch {
		if _, ok := seenSession[r.SessionID.String()]; !ok {
			b.Queue(insertSession, r.SessionID, r.SessionKind, nullableString(r.SessionExternal))
			seenSession[r.SessionID.String()] = struct{}{}
		}
	}
	for _, r := range batch {
		meta := r.Metadata
		if len(meta) == 0 {
			meta = json.RawMessage(`{}`)
		}
		b.Queue(insertTrace,
			r.ID, r.SessionID, r.PreviousTraceID, r.ModelID, nullableString(r.Stage),
			nullableString(r.SkillContext), nullableString(r.MemoryContext),
			r.Prompt, r.Response,
			nullableInt(r.InputTokens), nullableInt(r.OutputTokens), nullableInt(r.LatencyMs),
			meta,
		)
	}
	br := s.pool.SendBatch(ctx, b)
	defer br.Close()

	// Drain every result so the pipeline doesn't error on the next batch.
	for i := 0; i < b.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			s.logger.WithError(err).WithField("statement", i).Warn("llmclient: trace batch insert failed")
			if s.metrics != nil {
				s.metrics.WriteErrors.Inc()
			}
		}
	}
	if s.metrics != nil {
		s.metrics.Written.Add(float64(len(batch)))
		s.metrics.BatchLatencyMs.Observe(float64(time.Since(start).Milliseconds()))
	}
}

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullableInt(n int) any {
	if n == 0 {
		return nil
	}
	return n
}
