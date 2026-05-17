package federation

import (
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

func TestComputeTier(t *testing.T) {
	cases := []struct {
		name    string
		stake   types.Money
		members int
		volume  types.Money
		want    int
	}{
		// Tier 1 base: solo pool, no growth on any axis.
		{"tier1 solo base", 0, 1, 0, 1},

		// Tier 2 boundaries.
		{"tier2 at max boundaries", 10_000 * types.USDC, 50, 1_000 * types.USDC, 2},
		{"tier2 stake +1 bumps to tier3", 10_000*types.USDC + 1, 50, 1_000 * types.USDC, 3},
		{"tier2 members +1 bumps to tier3", 10_000 * types.USDC, 51, 1_000 * types.USDC, 3},
		{"tier2 volume +1 bumps to tier3", 10_000 * types.USDC, 50, 1_000*types.USDC + 1, 3},

		// Tier 3 boundaries.
		{"tier3 at max boundaries", 100_000 * types.USDC, 500, 10_000 * types.USDC, 3},
		{"tier3 stake +1 bumps to tier4", 100_000*types.USDC + 1, 500, 10_000 * types.USDC, 4},
		{"tier3 members +1 bumps to tier4", 100_000 * types.USDC, 501, 10_000 * types.USDC, 4},
		{"tier3 volume +1 bumps to tier4", 100_000 * types.USDC, 500, 10_000*types.USDC + 1, 4},

		// Tier 4 boundaries.
		{"tier4 at max boundaries", 1_000_000 * types.USDC, 5000, 100_000 * types.USDC, 4},
		{"tier4 stake +1 bumps to tier5", 1_000_000*types.USDC + 1, 5000, 100_000 * types.USDC, 5},
		{"tier4 members +1 bumps to tier5", 1_000_000 * types.USDC, 5001, 100_000 * types.USDC, 5},
		{"tier4 volume +1 bumps to tier5", 1_000_000 * types.USDC, 5000, 100_000*types.USDC + 1, 5},

		// Mixed: a single high axis bumps the tier up.
		{"stake alone bumps to tier3", 50_000 * types.USDC, 5, 0, 3},
		{"members alone bumps to tier4", 0, 501, 0, 4},
		{"volume alone bumps to tier5", 0, 1, 100_000*types.USDC + 1, 5},

		// Sanity: a 1-member pool with stake should still be Tier 2,
		// not Tier 1 (spec note in part-4-federation.md).
		{"solo with stake is tier2", 5_000 * types.USDC, 1, 0, 2},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := computeTier(tc.stake, tc.members, tc.volume)
			if got != tc.want {
				t.Errorf("computeTier(stake=%d, members=%d, volume=%d) = %d, want %d",
					tc.stake, tc.members, tc.volume, got, tc.want)
			}
		})
	}
}
