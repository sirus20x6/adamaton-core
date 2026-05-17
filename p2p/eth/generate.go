//go:generate abigen --abi ../../contracts/abi/Registry.json   --pkg abigen --out abigen/registry.go   --type Registry
//go:generate abigen --abi ../../contracts/abi/Ledger.json     --pkg abigen --out abigen/ledger.go     --type Ledger
//go:generate abigen --abi ../../contracts/abi/Federation.json --pkg abigen --out abigen/federation.go --type Federation
//go:generate abigen --abi ../../contracts/abi/Audit.json      --pkg abigen --out abigen/audit.go      --type Audit

package eth
