package federation

import "github.com/sirus20x6/adamaton-core/p2p/types"

// Tier boundaries in Money (micro-USDC). The spec phrases bands as
// "≤ $10k", "≤ $100k", etc. — these are the inclusive upper bounds of
// each tier on the stake and volume axes.
const (
	tier2MaxStake   = 10_000 * types.USDC
	tier3MaxStake   = 100_000 * types.USDC
	tier4MaxStake   = 1_000_000 * types.USDC
	tier2MaxVolume  = 1_000 * types.USDC
	tier3MaxVolume  = 10_000 * types.USDC
	tier4MaxVolume  = 100_000 * types.USDC
	tier2MaxMembers = 50
	tier3MaxMembers = 500
	tier4MaxMembers = 5000
)

// computeTier returns the tier number 1..5 for a pool with the given stake,
// member count, and rolling volume. Tier is the MAX of where the pool would
// land by each axis — a single high axis bumps the tier up.
//
// Tier 1 (solo) is the no-growth base case: exactly 1 member with zero
// stake and zero volume. Any growth on any axis lifts the pool to Tier 2+.
func computeTier(stake types.Money, members int, volume types.Money) int {
	stakeTier := tierByStake(stake)
	memberTier := tierByMembers(members)
	volumeTier := tierByVolume(volume)

	t := stakeTier
	if memberTier > t {
		t = memberTier
	}
	if volumeTier > t {
		t = volumeTier
	}
	return t
}

// tierByStake returns the tier a pool would occupy based on stake alone.
// A pool with $0 stake is still Tier 2 by stake unless members and volume
// are also at their Tier 1 base values; the cross-axis floor (Tier 1
// requires all three at base) is enforced in tierByMembers via the
// "exactly 1 member" check.
func tierByStake(stake types.Money) int {
	switch {
	case stake == 0:
		// $0 stake on its own is the Tier 1 base; the max() in computeTier
		// will lift it if members or volume disagree.
		return 1
	case stake <= tier2MaxStake:
		return 2
	case stake <= tier3MaxStake:
		return 3
	case stake <= tier4MaxStake:
		return 4
	default:
		return 5
	}
}

// tierByMembers returns the tier a pool would occupy based on member count
// alone. A solo pool (exactly 1 member) is Tier 1; >1 member always means
// at least Tier 2.
func tierByMembers(members int) int {
	switch {
	case members <= 1:
		return 1
	case members <= tier2MaxMembers:
		return 2
	case members <= tier3MaxMembers:
		return 3
	case members <= tier4MaxMembers:
		return 4
	default:
		return 5
	}
}

// tierByVolume returns the tier a pool would occupy based on rolling
// volume alone. $0 volume is the Tier 1 base.
func tierByVolume(volume types.Money) int {
	switch {
	case volume == 0:
		return 1
	case volume <= tier2MaxVolume:
		return 2
	case volume <= tier3MaxVolume:
		return 3
	case volume <= tier4MaxVolume:
		return 4
	default:
		return 5
	}
}
