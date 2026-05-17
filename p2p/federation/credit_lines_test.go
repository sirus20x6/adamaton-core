package federation

import (
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

func TestSetPerClientCredit_HappyPath(t *testing.T) {
	e := New()
	if err := e.SetPerClientCreditAs("pub", 100, 1000); err != nil {
		t.Fatalf("SetPerClientCredit: %v", err)
	}
	if got, _ := e.OutstandingDebt("pub", "any"); got != 0 {
		t.Fatalf("debt after only set: want 0, got %d", got)
	}
}

func TestSetPerClientCredit_RejectsNegative(t *testing.T) {
	e := New()
	if err := e.SetPerClientCreditAs("pub", -1, 100); err == nil {
		t.Fatalf("negative perNodeMax should error")
	}
	if err := e.SetPerClientCreditAs("pub", 100, -1); err == nil {
		t.Fatalf("negative totalExposure should error")
	}
}

func TestSetPerClientCredit_RejectsInverted(t *testing.T) {
	e := New()
	if err := e.SetPerClientCreditAs("pub", 1000, 100); err == nil {
		t.Fatalf("perNodeMax > totalExposure should error")
	}
}

func TestConsumeCredit_NoPolicyReturnsFalse(t *testing.T) {
	e := New()
	ok, err := e.ConsumeCredit("pub", "worker", 10)
	if err != nil || ok {
		t.Fatalf("consume with no policy: want (false, nil), got (%v, %v)", ok, err)
	}
}

func TestConsumeCredit_HappyPath(t *testing.T) {
	e := New()
	_ = e.SetPerClientCreditAs("pub", 100, 1000)

	ok, err := e.ConsumeCredit("pub", "worker", 50)
	if err != nil {
		t.Fatalf("consume: %v", err)
	}
	if !ok {
		t.Fatalf("consume within policy: want true, got false")
	}
	if got, _ := e.OutstandingDebt("pub", "worker"); got != 50 {
		t.Fatalf("debt: want 50, got %d", got)
	}
}

func TestConsumeCredit_RejectsOverPerNodeMax(t *testing.T) {
	e := New()
	_ = e.SetPerClientCreditAs("pub", 100, 1000)
	_, _ = e.ConsumeCredit("pub", "worker", 80)

	ok, err := e.ConsumeCredit("pub", "worker", 50) // would push to 130 > 100
	if err != nil || ok {
		t.Fatalf("over-perNode: want (false, nil), got (%v, %v)", ok, err)
	}
	if got, _ := e.OutstandingDebt("pub", "worker"); got != 80 {
		t.Fatalf("debt unchanged after reject: want 80, got %d", got)
	}
}

func TestConsumeCredit_RejectsOverTotalExposure(t *testing.T) {
	e := New()
	_ = e.SetPerClientCreditAs("pub", 60, 100)
	_, _ = e.ConsumeCredit("pub", "w1", 60)
	_, _ = e.ConsumeCredit("pub", "w2", 30) // total now 90

	ok, _ := e.ConsumeCredit("pub", "w3", 20) // would push total to 110 > 100
	if ok {
		t.Fatalf("over-totalExposure: want false")
	}
}

func TestConsumeCredit_ZeroAmountAccepted(t *testing.T) {
	e := New()
	_ = e.SetPerClientCreditAs("pub", 100, 1000)
	ok, err := e.ConsumeCredit("pub", "worker", 0)
	if !ok || err != nil {
		t.Fatalf("zero consume: want (true, nil), got (%v, %v)", ok, err)
	}
}

func TestConsumeCredit_NegativeAmountErrors(t *testing.T) {
	e := New()
	_, err := e.ConsumeCredit("pub", "worker", -5)
	if err == nil {
		t.Fatalf("negative consume should error")
	}
}

func TestRepayCredit_HappyPath(t *testing.T) {
	e := New()
	_ = e.SetPerClientCreditAs("pub", 100, 1000)
	_, _ = e.ConsumeCredit("pub", "worker", 50)

	if err := e.RepayCredit("pub", "worker", 30); err != nil {
		t.Fatalf("repay: %v", err)
	}
	if got, _ := e.OutstandingDebt("pub", "worker"); got != 20 {
		t.Fatalf("after partial repay: want 20, got %d", got)
	}
}

func TestRepayCredit_ClampsToOutstanding(t *testing.T) {
	e := New()
	_ = e.SetPerClientCreditAs("pub", 100, 1000)
	_, _ = e.ConsumeCredit("pub", "worker", 50)

	if err := e.RepayCredit("pub", "worker", 999); err != nil {
		t.Fatalf("repay over: %v", err)
	}
	if got, _ := e.OutstandingDebt("pub", "worker"); got != 0 {
		t.Fatalf("after full clamp-repay: want 0, got %d", got)
	}
}

func TestRepayCredit_NoDebtIsNoOp(t *testing.T) {
	e := New()
	if err := e.RepayCredit("pub", "worker", 10); err != nil {
		t.Fatalf("repay with no debt: want nil, got %v", err)
	}
}

func TestRepayCredit_NegativeAmountErrors(t *testing.T) {
	e := New()
	if err := e.RepayCredit("pub", "worker", -1); err == nil {
		t.Fatalf("negative repay should error")
	}
}

func TestRepayCredit_FreesPerNodeAndTotalQuota(t *testing.T) {
	e := New()
	_ = e.SetPerClientCreditAs("pub", 100, 200)
	_, _ = e.ConsumeCredit("pub", "worker", 100) // hits per-node cap

	ok, _ := e.ConsumeCredit("pub", "worker", 10) // rejected — per-node full
	if ok {
		t.Fatalf("expected per-node rejection")
	}
	_ = e.RepayCredit("pub", "worker", 50)

	ok2, _ := e.ConsumeCredit("pub", "worker", 40) // 50 + 40 = 90 <= 100 ok
	if !ok2 {
		t.Fatalf("expected accept after repay")
	}
	got, _ := e.OutstandingDebt("pub", "worker")
	if got != types.Gwei(90) {
		t.Fatalf("debt after consume/repay/consume: want 90, got %d", got)
	}
}

func TestOutstandingDebt_DefaultsToZero(t *testing.T) {
	e := New()
	got, err := e.OutstandingDebt("noone", "noworker")
	if err != nil || got != 0 {
		t.Fatalf("default debt: want (0, nil), got (%d, %v)", got, err)
	}
}
