// Package eth implements iface.LedgerEngine, iface.FederationEngine, and
// the on-chain hook side of iface.AuditEngine against the v1.0 Solidity
// contracts at core/contracts/ (deployed on Base L2 — Sepolia for testnet,
// mainnet later).
//
// The package satisfies the same Go interfaces that v0's in-memory stubs
// satisfy, so the orchestrator wires either implementation interchangeably.
// State of record lives on-chain; the Go side keeps small caches invalidated
// by `eth_subscribe`'d events from events.go.
//
// Construction:
//
//	cli, err := eth.NewClient(ctx, rpcURL, chainID, addrs)
//	signer, err := eth.NewSigner(privKeyHex)
//	ledger := eth.NewLedger(cli, signer)
//	fed := eth.NewFederation(cli, signer)
//	poster := eth.NewAuditPoster(cli, signer)
//	auditEng := audit.NewEngine()
//	auditEng.SetOnchainPoster(poster)
//
// All amounts cross the Go/Solidity boundary at the units.go helpers
// (GwToWei/WeiToGw, FloatToBps/BpsToFloat). No fiat anywhere.
package eth
