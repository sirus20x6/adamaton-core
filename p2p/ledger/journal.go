package ledger

import (
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// JournalEntry records a single engine action for debugging and telemetry.
// Settlement entries leave Reason empty; reserve payouts leave the tax and
// Value fields zero and populate Reason.
type JournalEntry struct {
	JobID      types.JobID
	Worker     types.NodeID
	Value      types.Money
	NetworkTax types.Money
	PoolTax    types.Money
	Paid       types.Money
	Reason     string
	At         time.Time
}

// appendEntry is the single mutation point for the journal. Callers must
// hold the engine's write lock.
func (e *LedgerEngine) appendEntry(entry JournalEntry) {
	e.journal = append(e.journal, entry)
}

// Journal returns a copy of the current journal so callers cannot mutate
// engine state through the slice.
func (e *LedgerEngine) Journal() []JournalEntry {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]JournalEntry, len(e.journal))
	copy(out, e.journal)
	return out
}
