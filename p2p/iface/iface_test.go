package iface_test

// These tests are the freeze-point for the v1.0 iface tightening (see
// core/v1-iface-tightening). They check the *shape* of LedgerEngine and
// FederationEngine via reflection so that any future regression — someone
// re-introducing the dropped node/client arg, or narrowing the widened
// error-return — fails loudly at `go test ./p2p/iface/...` rather than
// silently disagreeing with the on-chain contract semantics.

import (
	"reflect"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// ledgerEngineType is the reflect.Type of iface.LedgerEngine.
func ledgerEngineType() reflect.Type {
	return reflect.TypeOf((*iface.LedgerEngine)(nil)).Elem()
}

// federationEngineType is the reflect.Type of iface.FederationEngine.
func federationEngineType() reflect.Type {
	return reflect.TypeOf((*iface.FederationEngine)(nil)).Elem()
}

// gweiType / nodeIDType / poolIDType are the reflect.Types we compare against.
var (
	gweiType   = reflect.TypeOf(types.Gwei(0))
	nodeIDType = reflect.TypeOf(types.NodeID(""))
	poolIDType = reflect.TypeOf(types.PoolID(""))
	errorType  = reflect.TypeOf((*error)(nil)).Elem()
)

// TestLedgerEngine_DepositStake_HasNoNodeArg verifies the v1.0 iface
// tightening: DepositStake takes (amount types.Gwei) only — no leading
// NodeID. If someone re-adds the node arg this fails.
func TestLedgerEngine_DepositStake_HasNoNodeArg(t *testing.T) {
	assertMethodSignature(t, ledgerEngineType(), "DepositStake",
		[]reflect.Type{gweiType},
		[]reflect.Type{errorType},
	)
}

// TestLedgerEngine_WithdrawStake_HasNoNodeArg mirrors DepositStake.
func TestLedgerEngine_WithdrawStake_HasNoNodeArg(t *testing.T) {
	assertMethodSignature(t, ledgerEngineType(), "WithdrawStake",
		[]reflect.Type{gweiType},
		[]reflect.Type{errorType},
	)
}

// TestLedgerEngine_NetworkTaxRate_ReturnsError verifies the v1.0 widening:
// NetworkTaxRate returns (float64, error), not bare float64. If someone
// drops the error return so on-chain RPC failures degrade silently again
// this fails.
func TestLedgerEngine_NetworkTaxRate_ReturnsError(t *testing.T) {
	assertMethodSignature(t, ledgerEngineType(), "NetworkTaxRate",
		nil,
		[]reflect.Type{reflect.TypeOf(float64(0)), errorType},
	)
}

// TestLedgerEngine_InsuranceReserve_ReturnsError mirrors NetworkTaxRate.
func TestLedgerEngine_InsuranceReserve_ReturnsError(t *testing.T) {
	assertMethodSignature(t, ledgerEngineType(), "InsuranceReserve",
		nil,
		[]reflect.Type{gweiType, errorType},
	)
}

// TestFederationEngine_JoinPool_HasNoNodeArg verifies the v1.0 tightening:
// JoinPool takes (pool, attestation) only — no leading NodeID.
func TestFederationEngine_JoinPool_HasNoNodeArg(t *testing.T) {
	assertMethodSignature(t, federationEngineType(), "JoinPool",
		[]reflect.Type{poolIDType, reflect.TypeOf([]byte(nil))},
		[]reflect.Type{errorType},
	)
}

// TestFederationEngine_LeavePool_HasNoArgs verifies the v1.0 tightening:
// LeavePool takes no arguments (the bound signer is the subject).
func TestFederationEngine_LeavePool_HasNoArgs(t *testing.T) {
	assertMethodSignature(t, federationEngineType(), "LeavePool",
		nil,
		[]reflect.Type{errorType},
	)
}

// TestFederationEngine_SetPerClientCredit_HasNoClientArg verifies the v1.0
// tightening: SetPerClientCredit takes (perNodeMax, totalExposure) only —
// no leading client NodeID.
func TestFederationEngine_SetPerClientCredit_HasNoClientArg(t *testing.T) {
	assertMethodSignature(t, federationEngineType(), "SetPerClientCredit",
		[]reflect.Type{gweiType, gweiType},
		[]reflect.Type{errorType},
	)
}

// assertMethodSignature is a generic check that the named method on iface
// has exactly the given parameter and return types. Method lookup on an
// interface type returns a function type whose In/Out cover only the
// declared arguments (no receiver), so the wantIn list is compared
// directly to the method's input types.
func assertMethodSignature(t *testing.T, iface reflect.Type, name string,
	wantIn, wantOut []reflect.Type) {
	t.Helper()
	m, ok := iface.MethodByName(name)
	if !ok {
		t.Fatalf("%s has no method %q", iface.Name(), name)
	}
	mt := m.Type
	if got := mt.NumIn(); got != len(wantIn) {
		t.Fatalf("%s.%s: NumIn=%d, want %d", iface.Name(), name, got, len(wantIn))
	}
	for i, want := range wantIn {
		if got := mt.In(i); got != want {
			t.Errorf("%s.%s: arg %d type=%v, want %v", iface.Name(), name, i, got, want)
		}
	}
	if got := mt.NumOut(); got != len(wantOut) {
		t.Fatalf("%s.%s: NumOut=%d, want %d", iface.Name(), name, got, len(wantOut))
	}
	for i, want := range wantOut {
		if got := mt.Out(i); got != want {
			t.Errorf("%s.%s: return %d type=%v, want %v", iface.Name(), name, i, got, want)
		}
	}
}
