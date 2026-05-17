package ledger

import "github.com/sirus20x6/adamaton-core/p2p/types"

// stakeRecord is the engine's private mirror of a node's stake. The
// exported types.Stake form returned by GetStake is built by deep-copying
// this record so callers cannot mutate engine state through the result.
type stakeRecord struct {
	available types.Money
	locked    map[types.JobID]types.Money
}

func newStakeRecord() *stakeRecord {
	return &stakeRecord{locked: make(map[types.JobID]types.Money)}
}

// snapshot returns a deep copy of the record in the public types.Stake shape.
func (r *stakeRecord) snapshot(node types.NodeID) types.Stake {
	locked := make(map[types.JobID]types.Money, len(r.locked))
	for jobID, amt := range r.locked {
		locked[jobID] = amt
	}
	return types.Stake{
		NodeID:    node,
		Available: r.available,
		Locked:    locked,
	}
}
