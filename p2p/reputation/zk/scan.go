package zk

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// AuditMonitorOutcome mirrors p2p/eth/auditmonitor.Outcome's JSON
// shape — duplicated here rather than imported because that package
// has chain dependencies the wallet CLI shouldn't need to pull in.
// The fields are subset to just what `reputation rebuild` consumes.
type AuditMonitorOutcome struct {
	JobID    string `json:"job_id"`
	Worker   string `json:"worker"`
	Pass     bool   `json:"pass"`
	LeafHash string `json:"leaf_hash,omitempty"`
}

// ScanFromAuditMonitor pulls /outcomes from `auditMonitorURL`,
// filters to those naming `worker` (case-insensitive 0x-address
// match), keeps only the ones with non-empty leaf_hash (Phase 8.3
// upgrade-and-after), and returns a Tree containing one InsertHash
// per matching outcome in chain order.
//
// The HTTP fetch uses the supplied client (so callers can route
// via Tor or pin a timeout). nil client = http.DefaultClient with
// a 10s timeout.
//
// Ordering matters: ADR-003 specifies positional trees, so
// rebuilding produces a stable root only if outcomes are appended
// in the same order the worker would have appended them live. We
// sort by posted_block ascending; ties go to posted_at (the
// monitor's wall-clock seen time, monotonic per daemon instance).
func ScanFromAuditMonitor(auditMonitorURL string, worker common.Address, httpClient *http.Client) (*Tree, []common.Hash, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	url := strings.TrimRight(auditMonitorURL, "/") + "/outcomes"
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, nil, fmt.Errorf("zk: GET %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, nil, fmt.Errorf("zk: GET %s: HTTP %d: %s", url, resp.StatusCode, string(body))
	}
	var raw []rawAuditOutcome
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, nil, fmt.Errorf("zk: decode %s: %w", url, err)
	}

	workerLower := strings.ToLower(worker.Hex())
	var mine []rawAuditOutcome
	for _, r := range raw {
		if strings.ToLower(r.Worker) != workerLower {
			continue
		}
		if r.LeafHash == "" {
			// Pre-Phase-8.3 outcome with no leaf — workers can't
			// include these in their tree. Skip silently; the
			// caller's --verbose flag can elaborate.
			continue
		}
		mine = append(mine, r)
	}
	sortByBlockAsc(mine)

	tree := NewTree()
	included := make([]common.Hash, 0, len(mine))
	for _, r := range mine {
		h := common.HexToHash(r.LeafHash)
		if h == (common.Hash{}) {
			return nil, nil, fmt.Errorf("zk: leaf_hash for job %s decoded to zero", r.JobID)
		}
		if err := tree.InsertHash(h); err != nil {
			return nil, nil, fmt.Errorf("zk: insert leaf for job %s: %w", r.JobID, err)
		}
		included = append(included, h)
	}
	return tree, included, nil
}

// rawAuditOutcome is the wire shape we decode. Includes
// posted_block/posted_at so we can sort deterministically. Field
// names match the JSON tags on p2p/eth/auditmonitor.Outcome.
type rawAuditOutcome struct {
	JobID       string `json:"job_id"`
	Worker      string `json:"worker"`
	Pass        bool   `json:"pass"`
	PostedAt    string `json:"posted_at"`
	PostedBlock uint64 `json:"posted_block"`
	LeafHash    string `json:"leaf_hash,omitempty"`
}

// sortByBlockAsc sorts in place by posted_block ascending; ties
// broken by posted_at ascending (lexicographic on the RFC3339
// string, which is monotonic because all timestamps share the
// "2026-…" prefix at v1.x scale).
//
// Inline sort to avoid pulling in another dep just for this one
// place; the list is small (<1k per worker in practice).
func sortByBlockAsc(o []rawAuditOutcome) {
	// Simple insertion sort — N is small.
	for i := 1; i < len(o); i++ {
		for j := i; j > 0; j-- {
			a := o[j-1]
			b := o[j]
			swap := false
			if a.PostedBlock > b.PostedBlock {
				swap = true
			} else if a.PostedBlock == b.PostedBlock && a.PostedAt > b.PostedAt {
				swap = true
			}
			if swap {
				o[j-1], o[j] = b, a
			} else {
				break
			}
		}
	}
}

// HashesToHex renders a slice of leaf hashes as 0x-prefixed lower-
// case hex strings for logging.
func HashesToHex(hs []common.Hash) []string {
	out := make([]string, len(hs))
	for i, h := range hs {
		out[i] = "0x" + hex.EncodeToString(h[:])
	}
	return out
}
