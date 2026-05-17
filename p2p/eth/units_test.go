package eth

import (
	"errors"
	"math"
	"math/big"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

func TestGwToWeiBasic(t *testing.T) {
	cases := []struct {
		in   types.Gwei
		want string
	}{
		{0, "0"},
		{1, "1000000000"},
		{types.ETH, "1000000000000000000"}, // 1 ETH in wei
		{2 * types.ETH, "2000000000000000000"},
		{types.MilliETH, "1000000000000000"}, // 0.001 ETH = 1e15 wei
	}
	for _, c := range cases {
		got := GwToWei(c.in)
		if got.String() != c.want {
			t.Fatalf("GwToWei(%d) = %s; want %s", c.in, got.String(), c.want)
		}
	}
}

func TestGwToWeiNegative(t *testing.T) {
	got := GwToWei(-5)
	if got.String() != "-5000000000" {
		t.Fatalf("GwToWei(-5) = %s; want -5000000000", got.String())
	}
}

func TestWeiToGwRoundTrip(t *testing.T) {
	cases := []types.Gwei{0, 1, 1234, types.MilliETH, types.ETH, 100 * types.ETH}
	for _, c := range cases {
		w := GwToWei(c)
		g, err := WeiToGw(w)
		if err != nil {
			t.Fatalf("WeiToGw round-trip on %d: %v", c, err)
		}
		if g != c {
			t.Fatalf("round trip lost value: in=%d wei=%s out=%d", c, w.String(), g)
		}
	}
}

func TestWeiToGwPrecisionLoss(t *testing.T) {
	// 1 wei is sub-gwei, must trip ErrPrecisionLoss.
	_, err := WeiToGw(big.NewInt(1))
	if !errors.Is(err, ErrPrecisionLoss) {
		t.Fatalf("WeiToGw(1 wei): got err=%v want ErrPrecisionLoss", err)
	}
	// 999999999 wei is also sub-gwei.
	_, err = WeiToGw(big.NewInt(999_999_999))
	if !errors.Is(err, ErrPrecisionLoss) {
		t.Fatalf("WeiToGw(999999999): got err=%v want ErrPrecisionLoss", err)
	}
}

func TestWeiToGwFloorAllowsSubGwei(t *testing.T) {
	g, err := WeiToGwFloor(big.NewInt(1_500_000_000)) // 1.5 gwei
	if err != nil {
		t.Fatalf("WeiToGwFloor: %v", err)
	}
	if g != 1 {
		t.Fatalf("WeiToGwFloor(1.5 gwei wei) = %d; want 1 (floor)", g)
	}
}

func TestWeiToGwOverflow(t *testing.T) {
	// math.MaxInt64 gwei + 1 worth of wei must overflow.
	max := new(big.Int).SetInt64(math.MaxInt64)
	max.Add(max, big.NewInt(1))
	max.Mul(max, big.NewInt(1_000_000_000)) // turn into wei
	_, err := WeiToGw(max)
	if !errors.Is(err, ErrAmountOverflow) {
		t.Fatalf("WeiToGw(overflow): got err=%v want ErrAmountOverflow", err)
	}
}

func TestWeiToGwNil(t *testing.T) {
	g, err := WeiToGw(nil)
	if err != nil || g != 0 {
		t.Fatalf("WeiToGw(nil) = (%d, %v); want (0, nil)", g, err)
	}
}

func TestFloatToBpsClamps(t *testing.T) {
	cases := []struct {
		f    float64
		want uint16
	}{
		{0, 0},
		{0.005, 50}, // 0.5%
		{0.01, 100}, // 1%
		{0.05, 500}, // 5%
		{0.5, 5_000},
		{1.0, 10_000},
		{1.5, 10_000}, // clamp
		{-0.1, 0},     // clamp
		{math.NaN(), 0},
	}
	for _, c := range cases {
		if got := FloatToBps(c.f); got != c.want {
			t.Fatalf("FloatToBps(%v) = %d; want %d", c.f, got, c.want)
		}
	}
}

func TestBpsToFloatRoundTrip(t *testing.T) {
	cases := []float64{0, 0.005, 0.01, 0.05, 0.5, 1.0}
	for _, f := range cases {
		bps := FloatToBps(f)
		back := BpsToFloat(bps)
		// tolerance 1e-4 (bps is 1/10000 resolution)
		if math.Abs(back-f) > 1e-4 {
			t.Fatalf("round-trip drift: in=%v bps=%d back=%v", f, bps, back)
		}
	}
}

func TestFloatToSignedBps(t *testing.T) {
	cases := []struct {
		f    float64
		want int16
	}{
		{0, 0},
		{0.5, 5_000},
		{-0.5, -5_000},
		{1.0, 10_000},
		{-1.0, -10_000},
		{1.5, 10_000},
		{-1.5, -10_000},
		{math.NaN(), 0},
	}
	for _, c := range cases {
		if got := FloatToSignedBps(c.f); got != c.want {
			t.Fatalf("FloatToSignedBps(%v) = %d; want %d", c.f, got, c.want)
		}
	}
}
