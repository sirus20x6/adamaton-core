package eth

import (
	"math"
	"math/big"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// weiPerGwei is the constant 10^9; one gwei in wei.
var weiPerGwei = big.NewInt(1_000_000_000)

// maxGweiInt64 is math.MaxInt64 expressed as a *big.Int so we can detect
// overflow in WeiToGw without relying on signed arithmetic on big.Int.
var maxGweiInt64 = new(big.Int).SetInt64(math.MaxInt64)

// GwToWei converts a gwei amount (int64) to wei (*big.Int).
// Negative gwei produces negative wei; callers above the FFI typically clamp
// before calling.
func GwToWei(g types.Gwei) *big.Int {
	return new(big.Int).Mul(big.NewInt(int64(g)), weiPerGwei)
}

// WeiToGw converts a wei amount (*big.Int) to gwei (types.Gwei).
// Returns ErrPrecisionLoss when the value isn't an exact multiple of 10^9 —
// callers that knowingly want the floored value should call WeiToGwFloor.
// Returns ErrAmountOverflow when the gwei equivalent doesn't fit in int64.
func WeiToGw(w *big.Int) (types.Gwei, error) {
	if w == nil {
		return 0, nil
	}
	quo, rem := new(big.Int).QuoRem(w, weiPerGwei, new(big.Int))
	if rem.Sign() != 0 {
		return 0, ErrPrecisionLoss
	}
	if quo.Cmp(maxGweiInt64) > 0 {
		return 0, ErrAmountOverflow
	}
	// Negative bound: -maxInt64-1 (math.MinInt64). big.Int Cmp handles signed.
	if quo.Sign() < 0 {
		neg := new(big.Int).Neg(quo)
		if neg.Cmp(maxGweiInt64) > 0 {
			return 0, ErrAmountOverflow
		}
	}
	return types.Gwei(quo.Int64()), nil
}

// WeiToGwFloor converts wei to gwei and silently discards any sub-gwei
// remainder (towards zero — go big.Int Quo is truncating). Use only when the
// caller is OK with that loss (e.g. display formatting). Returns
// ErrAmountOverflow if the gwei equivalent doesn't fit in int64.
func WeiToGwFloor(w *big.Int) (types.Gwei, error) {
	if w == nil {
		return 0, nil
	}
	quo := new(big.Int).Quo(w, weiPerGwei)
	if quo.Cmp(maxGweiInt64) > 0 {
		return 0, ErrAmountOverflow
	}
	if quo.Sign() < 0 {
		neg := new(big.Int).Neg(quo)
		if neg.Cmp(maxGweiInt64) > 0 {
			return 0, ErrAmountOverflow
		}
	}
	return types.Gwei(quo.Int64()), nil
}

// FloatToBps converts a 0..1 float to basis points (0..10000). Values out of
// range are clamped. Rounds to nearest.
func FloatToBps(f float64) uint16 {
	if math.IsNaN(f) || f <= 0 {
		return 0
	}
	if f >= 1.0 {
		return 10_000
	}
	v := math.Round(f * 10_000)
	if v > 10_000 {
		return 10_000
	}
	return uint16(v)
}

// FloatToSignedBps converts a -1..1 float to signed basis points (-10000..10000).
// Used for AuditOutcome.Severity which the design allows to be signed for
// asymmetric ramps. Values out of range clamp.
func FloatToSignedBps(f float64) int16 {
	if math.IsNaN(f) {
		return 0
	}
	if f >= 1.0 {
		return 10_000
	}
	if f <= -1.0 {
		return -10_000
	}
	return int16(math.Round(f * 10_000))
}

// BpsToFloat converts basis points (0..10000) back to a 0..1 float.
func BpsToFloat(b uint16) float64 {
	return float64(b) / 10_000.0
}

// SignedBpsToFloat converts signed basis points (-10000..10000) back to a
// signed 0..1-ish float.
func SignedBpsToFloat(b int16) float64 {
	return float64(b) / 10_000.0
}
