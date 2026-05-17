// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package abigen

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// LedgerMetaData contains all meta data concerning the Ledger contract.
var LedgerMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"safe\",\"type\":\"address\"},{\"name\":\"orchestratorRoleHolder\",\"type\":\"address\"},{\"name\":\"auditRoleHolder\",\"type\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"depositStake\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"withdrawStake\",\"inputs\":[{\"name\":\"weiAmount\",\"type\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getStake\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"available\",\"type\":\"uint256\"},{\"name\":\"lockedTotal\",\"type\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"lockForJob\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\"},{\"name\":\"jobId\",\"type\":\"bytes32\"},{\"name\":\"weiAmount\",\"type\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"releaseFromJob\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\"},{\"name\":\"slashFractionBps\",\"type\":\"uint16\"}],\"outputs\":[{\"name\":\"slashed\",\"type\":\"uint256\"},{\"name\":\"returned\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"settleJob\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\"},{\"name\":\"grossWei\",\"type\":\"uint256\"},{\"name\":\"poolTaxBps\",\"type\":\"uint16\"}],\"outputs\":[{\"name\":\"paidWei\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"payoutFromReserve\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\"},{\"name\":\"reasonHash\",\"type\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"networkTaxBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"updateNetworkTaxBps\",\"inputs\":[{\"name\":\"newBps\",\"type\":\"uint16\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"insuranceReserveWei\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"StakeDeposited\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StakeWithdrawn\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StakeLocked\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true},{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"JobSlashed\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true},{\"name\":\"slashedWei\",\"type\":\"uint256\",\"indexed\":false},{\"name\":\"slashFractionBps\",\"type\":\"uint16\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"JobSettled\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true},{\"name\":\"worker\",\"type\":\"address\",\"indexed\":true},{\"name\":\"paidWei\",\"type\":\"uint256\",\"indexed\":false},{\"name\":\"networkTaxWei\",\"type\":\"uint256\",\"indexed\":false},{\"name\":\"poolTaxWei\",\"type\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ReservePayout\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"indexed\":true},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false},{\"name\":\"reasonHash\",\"type\":\"bytes32\",\"indexed\":false}],\"anonymous\":false}]",
}

// LedgerABI is the input ABI used to generate the binding from.
// Deprecated: Use LedgerMetaData.ABI instead.
var LedgerABI = LedgerMetaData.ABI

// Ledger is an auto generated Go binding around an Ethereum contract.
type Ledger struct {
	LedgerCaller     // Read-only binding to the contract
	LedgerTransactor // Write-only binding to the contract
	LedgerFilterer   // Log filterer for contract events
}

// LedgerCaller is an auto generated read-only Go binding around an Ethereum contract.
type LedgerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LedgerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type LedgerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LedgerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type LedgerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LedgerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type LedgerSession struct {
	Contract     *Ledger           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LedgerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type LedgerCallerSession struct {
	Contract *LedgerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// LedgerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type LedgerTransactorSession struct {
	Contract     *LedgerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LedgerRaw is an auto generated low-level Go binding around an Ethereum contract.
type LedgerRaw struct {
	Contract *Ledger // Generic contract binding to access the raw methods on
}

// LedgerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type LedgerCallerRaw struct {
	Contract *LedgerCaller // Generic read-only contract binding to access the raw methods on
}

// LedgerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type LedgerTransactorRaw struct {
	Contract *LedgerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewLedger creates a new instance of Ledger, bound to a specific deployed contract.
func NewLedger(address common.Address, backend bind.ContractBackend) (*Ledger, error) {
	contract, err := bindLedger(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Ledger{LedgerCaller: LedgerCaller{contract: contract}, LedgerTransactor: LedgerTransactor{contract: contract}, LedgerFilterer: LedgerFilterer{contract: contract}}, nil
}

// NewLedgerCaller creates a new read-only instance of Ledger, bound to a specific deployed contract.
func NewLedgerCaller(address common.Address, caller bind.ContractCaller) (*LedgerCaller, error) {
	contract, err := bindLedger(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &LedgerCaller{contract: contract}, nil
}

// NewLedgerTransactor creates a new write-only instance of Ledger, bound to a specific deployed contract.
func NewLedgerTransactor(address common.Address, transactor bind.ContractTransactor) (*LedgerTransactor, error) {
	contract, err := bindLedger(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &LedgerTransactor{contract: contract}, nil
}

// NewLedgerFilterer creates a new log filterer instance of Ledger, bound to a specific deployed contract.
func NewLedgerFilterer(address common.Address, filterer bind.ContractFilterer) (*LedgerFilterer, error) {
	contract, err := bindLedger(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &LedgerFilterer{contract: contract}, nil
}

// bindLedger binds a generic wrapper to an already deployed contract.
func bindLedger(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := LedgerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Ledger *LedgerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Ledger.Contract.LedgerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Ledger *LedgerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Ledger.Contract.LedgerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Ledger *LedgerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Ledger.Contract.LedgerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Ledger *LedgerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Ledger.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Ledger *LedgerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Ledger.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Ledger *LedgerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Ledger.Contract.contract.Transact(opts, method, params...)
}

// GetStake is a free data retrieval call binding the contract method 0x7a766460.
//
// Solidity: function getStake(address node) view returns(uint256 available, uint256 lockedTotal)
func (_Ledger *LedgerCaller) GetStake(opts *bind.CallOpts, node common.Address) (struct {
	Available   *big.Int
	LockedTotal *big.Int
}, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "getStake", node)

	outstruct := new(struct {
		Available   *big.Int
		LockedTotal *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Available = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LockedTotal = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetStake is a free data retrieval call binding the contract method 0x7a766460.
//
// Solidity: function getStake(address node) view returns(uint256 available, uint256 lockedTotal)
func (_Ledger *LedgerSession) GetStake(node common.Address) (struct {
	Available   *big.Int
	LockedTotal *big.Int
}, error) {
	return _Ledger.Contract.GetStake(&_Ledger.CallOpts, node)
}

// GetStake is a free data retrieval call binding the contract method 0x7a766460.
//
// Solidity: function getStake(address node) view returns(uint256 available, uint256 lockedTotal)
func (_Ledger *LedgerCallerSession) GetStake(node common.Address) (struct {
	Available   *big.Int
	LockedTotal *big.Int
}, error) {
	return _Ledger.Contract.GetStake(&_Ledger.CallOpts, node)
}

// InsuranceReserveWei is a free data retrieval call binding the contract method 0x1a93ddb5.
//
// Solidity: function insuranceReserveWei() view returns(uint256)
func (_Ledger *LedgerCaller) InsuranceReserveWei(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "insuranceReserveWei")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// InsuranceReserveWei is a free data retrieval call binding the contract method 0x1a93ddb5.
//
// Solidity: function insuranceReserveWei() view returns(uint256)
func (_Ledger *LedgerSession) InsuranceReserveWei() (*big.Int, error) {
	return _Ledger.Contract.InsuranceReserveWei(&_Ledger.CallOpts)
}

// InsuranceReserveWei is a free data retrieval call binding the contract method 0x1a93ddb5.
//
// Solidity: function insuranceReserveWei() view returns(uint256)
func (_Ledger *LedgerCallerSession) InsuranceReserveWei() (*big.Int, error) {
	return _Ledger.Contract.InsuranceReserveWei(&_Ledger.CallOpts)
}

// NetworkTaxBps is a free data retrieval call binding the contract method 0x87cef7ab.
//
// Solidity: function networkTaxBps() view returns(uint16)
func (_Ledger *LedgerCaller) NetworkTaxBps(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "networkTaxBps")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// NetworkTaxBps is a free data retrieval call binding the contract method 0x87cef7ab.
//
// Solidity: function networkTaxBps() view returns(uint16)
func (_Ledger *LedgerSession) NetworkTaxBps() (uint16, error) {
	return _Ledger.Contract.NetworkTaxBps(&_Ledger.CallOpts)
}

// NetworkTaxBps is a free data retrieval call binding the contract method 0x87cef7ab.
//
// Solidity: function networkTaxBps() view returns(uint16)
func (_Ledger *LedgerCallerSession) NetworkTaxBps() (uint16, error) {
	return _Ledger.Contract.NetworkTaxBps(&_Ledger.CallOpts)
}

// DepositStake is a paid mutator transaction binding the contract method 0x0d2d76a2.
//
// Solidity: function depositStake() payable returns()
func (_Ledger *LedgerTransactor) DepositStake(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "depositStake")
}

// DepositStake is a paid mutator transaction binding the contract method 0x0d2d76a2.
//
// Solidity: function depositStake() payable returns()
func (_Ledger *LedgerSession) DepositStake() (*types.Transaction, error) {
	return _Ledger.Contract.DepositStake(&_Ledger.TransactOpts)
}

// DepositStake is a paid mutator transaction binding the contract method 0x0d2d76a2.
//
// Solidity: function depositStake() payable returns()
func (_Ledger *LedgerTransactorSession) DepositStake() (*types.Transaction, error) {
	return _Ledger.Contract.DepositStake(&_Ledger.TransactOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address safe, address orchestratorRoleHolder, address auditRoleHolder) returns()
func (_Ledger *LedgerTransactor) Initialize(opts *bind.TransactOpts, safe common.Address, orchestratorRoleHolder common.Address, auditRoleHolder common.Address) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "initialize", safe, orchestratorRoleHolder, auditRoleHolder)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address safe, address orchestratorRoleHolder, address auditRoleHolder) returns()
func (_Ledger *LedgerSession) Initialize(safe common.Address, orchestratorRoleHolder common.Address, auditRoleHolder common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.Initialize(&_Ledger.TransactOpts, safe, orchestratorRoleHolder, auditRoleHolder)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address safe, address orchestratorRoleHolder, address auditRoleHolder) returns()
func (_Ledger *LedgerTransactorSession) Initialize(safe common.Address, orchestratorRoleHolder common.Address, auditRoleHolder common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.Initialize(&_Ledger.TransactOpts, safe, orchestratorRoleHolder, auditRoleHolder)
}

// LockForJob is a paid mutator transaction binding the contract method 0xf3a4c353.
//
// Solidity: function lockForJob(address node, bytes32 jobId, uint256 weiAmount) returns()
func (_Ledger *LedgerTransactor) LockForJob(opts *bind.TransactOpts, node common.Address, jobId [32]byte, weiAmount *big.Int) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "lockForJob", node, jobId, weiAmount)
}

// LockForJob is a paid mutator transaction binding the contract method 0xf3a4c353.
//
// Solidity: function lockForJob(address node, bytes32 jobId, uint256 weiAmount) returns()
func (_Ledger *LedgerSession) LockForJob(node common.Address, jobId [32]byte, weiAmount *big.Int) (*types.Transaction, error) {
	return _Ledger.Contract.LockForJob(&_Ledger.TransactOpts, node, jobId, weiAmount)
}

// LockForJob is a paid mutator transaction binding the contract method 0xf3a4c353.
//
// Solidity: function lockForJob(address node, bytes32 jobId, uint256 weiAmount) returns()
func (_Ledger *LedgerTransactorSession) LockForJob(node common.Address, jobId [32]byte, weiAmount *big.Int) (*types.Transaction, error) {
	return _Ledger.Contract.LockForJob(&_Ledger.TransactOpts, node, jobId, weiAmount)
}

// PayoutFromReserve is a paid mutator transaction binding the contract method 0x6f664945.
//
// Solidity: function payoutFromReserve(address to, uint256 weiAmount, bytes32 reasonHash) returns()
func (_Ledger *LedgerTransactor) PayoutFromReserve(opts *bind.TransactOpts, to common.Address, weiAmount *big.Int, reasonHash [32]byte) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "payoutFromReserve", to, weiAmount, reasonHash)
}

// PayoutFromReserve is a paid mutator transaction binding the contract method 0x6f664945.
//
// Solidity: function payoutFromReserve(address to, uint256 weiAmount, bytes32 reasonHash) returns()
func (_Ledger *LedgerSession) PayoutFromReserve(to common.Address, weiAmount *big.Int, reasonHash [32]byte) (*types.Transaction, error) {
	return _Ledger.Contract.PayoutFromReserve(&_Ledger.TransactOpts, to, weiAmount, reasonHash)
}

// PayoutFromReserve is a paid mutator transaction binding the contract method 0x6f664945.
//
// Solidity: function payoutFromReserve(address to, uint256 weiAmount, bytes32 reasonHash) returns()
func (_Ledger *LedgerTransactorSession) PayoutFromReserve(to common.Address, weiAmount *big.Int, reasonHash [32]byte) (*types.Transaction, error) {
	return _Ledger.Contract.PayoutFromReserve(&_Ledger.TransactOpts, to, weiAmount, reasonHash)
}

// ReleaseFromJob is a paid mutator transaction binding the contract method 0x8b674a62.
//
// Solidity: function releaseFromJob(bytes32 jobId, uint16 slashFractionBps) returns(uint256 slashed, uint256 returned)
func (_Ledger *LedgerTransactor) ReleaseFromJob(opts *bind.TransactOpts, jobId [32]byte, slashFractionBps uint16) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "releaseFromJob", jobId, slashFractionBps)
}

// ReleaseFromJob is a paid mutator transaction binding the contract method 0x8b674a62.
//
// Solidity: function releaseFromJob(bytes32 jobId, uint16 slashFractionBps) returns(uint256 slashed, uint256 returned)
func (_Ledger *LedgerSession) ReleaseFromJob(jobId [32]byte, slashFractionBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.ReleaseFromJob(&_Ledger.TransactOpts, jobId, slashFractionBps)
}

// ReleaseFromJob is a paid mutator transaction binding the contract method 0x8b674a62.
//
// Solidity: function releaseFromJob(bytes32 jobId, uint16 slashFractionBps) returns(uint256 slashed, uint256 returned)
func (_Ledger *LedgerTransactorSession) ReleaseFromJob(jobId [32]byte, slashFractionBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.ReleaseFromJob(&_Ledger.TransactOpts, jobId, slashFractionBps)
}

// SettleJob is a paid mutator transaction binding the contract method 0x73cd1d37.
//
// Solidity: function settleJob(bytes32 jobId, address worker, uint256 grossWei, uint16 poolTaxBps) returns(uint256 paidWei)
func (_Ledger *LedgerTransactor) SettleJob(opts *bind.TransactOpts, jobId [32]byte, worker common.Address, grossWei *big.Int, poolTaxBps uint16) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "settleJob", jobId, worker, grossWei, poolTaxBps)
}

// SettleJob is a paid mutator transaction binding the contract method 0x73cd1d37.
//
// Solidity: function settleJob(bytes32 jobId, address worker, uint256 grossWei, uint16 poolTaxBps) returns(uint256 paidWei)
func (_Ledger *LedgerSession) SettleJob(jobId [32]byte, worker common.Address, grossWei *big.Int, poolTaxBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.SettleJob(&_Ledger.TransactOpts, jobId, worker, grossWei, poolTaxBps)
}

// SettleJob is a paid mutator transaction binding the contract method 0x73cd1d37.
//
// Solidity: function settleJob(bytes32 jobId, address worker, uint256 grossWei, uint16 poolTaxBps) returns(uint256 paidWei)
func (_Ledger *LedgerTransactorSession) SettleJob(jobId [32]byte, worker common.Address, grossWei *big.Int, poolTaxBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.SettleJob(&_Ledger.TransactOpts, jobId, worker, grossWei, poolTaxBps)
}

// UpdateNetworkTaxBps is a paid mutator transaction binding the contract method 0xd9f2fd00.
//
// Solidity: function updateNetworkTaxBps(uint16 newBps) returns()
func (_Ledger *LedgerTransactor) UpdateNetworkTaxBps(opts *bind.TransactOpts, newBps uint16) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "updateNetworkTaxBps", newBps)
}

// UpdateNetworkTaxBps is a paid mutator transaction binding the contract method 0xd9f2fd00.
//
// Solidity: function updateNetworkTaxBps(uint16 newBps) returns()
func (_Ledger *LedgerSession) UpdateNetworkTaxBps(newBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.UpdateNetworkTaxBps(&_Ledger.TransactOpts, newBps)
}

// UpdateNetworkTaxBps is a paid mutator transaction binding the contract method 0xd9f2fd00.
//
// Solidity: function updateNetworkTaxBps(uint16 newBps) returns()
func (_Ledger *LedgerTransactorSession) UpdateNetworkTaxBps(newBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.UpdateNetworkTaxBps(&_Ledger.TransactOpts, newBps)
}

// WithdrawStake is a paid mutator transaction binding the contract method 0x25d5971f.
//
// Solidity: function withdrawStake(uint256 weiAmount) returns()
func (_Ledger *LedgerTransactor) WithdrawStake(opts *bind.TransactOpts, weiAmount *big.Int) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "withdrawStake", weiAmount)
}

// WithdrawStake is a paid mutator transaction binding the contract method 0x25d5971f.
//
// Solidity: function withdrawStake(uint256 weiAmount) returns()
func (_Ledger *LedgerSession) WithdrawStake(weiAmount *big.Int) (*types.Transaction, error) {
	return _Ledger.Contract.WithdrawStake(&_Ledger.TransactOpts, weiAmount)
}

// WithdrawStake is a paid mutator transaction binding the contract method 0x25d5971f.
//
// Solidity: function withdrawStake(uint256 weiAmount) returns()
func (_Ledger *LedgerTransactorSession) WithdrawStake(weiAmount *big.Int) (*types.Transaction, error) {
	return _Ledger.Contract.WithdrawStake(&_Ledger.TransactOpts, weiAmount)
}

// LedgerJobSettledIterator is returned from FilterJobSettled and is used to iterate over the raw logs and unpacked data for JobSettled events raised by the Ledger contract.
type LedgerJobSettledIterator struct {
	Event *LedgerJobSettled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LedgerJobSettledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerJobSettled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LedgerJobSettled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LedgerJobSettledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerJobSettledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerJobSettled represents a JobSettled event raised by the Ledger contract.
type LedgerJobSettled struct {
	JobId         [32]byte
	Worker        common.Address
	PaidWei       *big.Int
	NetworkTaxWei *big.Int
	PoolTaxWei    *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterJobSettled is a free log retrieval operation binding the contract event 0xf652251764ac9620800fca53518c0ae38f64d649c840f493250af392bd4a3e66.
//
// Solidity: event JobSettled(bytes32 indexed jobId, address indexed worker, uint256 paidWei, uint256 networkTaxWei, uint256 poolTaxWei)
func (_Ledger *LedgerFilterer) FilterJobSettled(opts *bind.FilterOpts, jobId [][32]byte, worker []common.Address) (*LedgerJobSettledIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "JobSettled", jobIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return &LedgerJobSettledIterator{contract: _Ledger.contract, event: "JobSettled", logs: logs, sub: sub}, nil
}

// WatchJobSettled is a free log subscription operation binding the contract event 0xf652251764ac9620800fca53518c0ae38f64d649c840f493250af392bd4a3e66.
//
// Solidity: event JobSettled(bytes32 indexed jobId, address indexed worker, uint256 paidWei, uint256 networkTaxWei, uint256 poolTaxWei)
func (_Ledger *LedgerFilterer) WatchJobSettled(opts *bind.WatchOpts, sink chan<- *LedgerJobSettled, jobId [][32]byte, worker []common.Address) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "JobSettled", jobIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerJobSettled)
				if err := _Ledger.contract.UnpackLog(event, "JobSettled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseJobSettled is a log parse operation binding the contract event 0xf652251764ac9620800fca53518c0ae38f64d649c840f493250af392bd4a3e66.
//
// Solidity: event JobSettled(bytes32 indexed jobId, address indexed worker, uint256 paidWei, uint256 networkTaxWei, uint256 poolTaxWei)
func (_Ledger *LedgerFilterer) ParseJobSettled(log types.Log) (*LedgerJobSettled, error) {
	event := new(LedgerJobSettled)
	if err := _Ledger.contract.UnpackLog(event, "JobSettled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerJobSlashedIterator is returned from FilterJobSlashed and is used to iterate over the raw logs and unpacked data for JobSlashed events raised by the Ledger contract.
type LedgerJobSlashedIterator struct {
	Event *LedgerJobSlashed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LedgerJobSlashedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerJobSlashed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LedgerJobSlashed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LedgerJobSlashedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerJobSlashedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerJobSlashed represents a JobSlashed event raised by the Ledger contract.
type LedgerJobSlashed struct {
	JobId            [32]byte
	SlashedWei       *big.Int
	SlashFractionBps uint16
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterJobSlashed is a free log retrieval operation binding the contract event 0xd8fc58b7aeb799741cc08ad727c5502236dd41d3950518d6e14dfba3789d6f66.
//
// Solidity: event JobSlashed(bytes32 indexed jobId, uint256 slashedWei, uint16 slashFractionBps)
func (_Ledger *LedgerFilterer) FilterJobSlashed(opts *bind.FilterOpts, jobId [][32]byte) (*LedgerJobSlashedIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "JobSlashed", jobIdRule)
	if err != nil {
		return nil, err
	}
	return &LedgerJobSlashedIterator{contract: _Ledger.contract, event: "JobSlashed", logs: logs, sub: sub}, nil
}

// WatchJobSlashed is a free log subscription operation binding the contract event 0xd8fc58b7aeb799741cc08ad727c5502236dd41d3950518d6e14dfba3789d6f66.
//
// Solidity: event JobSlashed(bytes32 indexed jobId, uint256 slashedWei, uint16 slashFractionBps)
func (_Ledger *LedgerFilterer) WatchJobSlashed(opts *bind.WatchOpts, sink chan<- *LedgerJobSlashed, jobId [][32]byte) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "JobSlashed", jobIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerJobSlashed)
				if err := _Ledger.contract.UnpackLog(event, "JobSlashed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseJobSlashed is a log parse operation binding the contract event 0xd8fc58b7aeb799741cc08ad727c5502236dd41d3950518d6e14dfba3789d6f66.
//
// Solidity: event JobSlashed(bytes32 indexed jobId, uint256 slashedWei, uint16 slashFractionBps)
func (_Ledger *LedgerFilterer) ParseJobSlashed(log types.Log) (*LedgerJobSlashed, error) {
	event := new(LedgerJobSlashed)
	if err := _Ledger.contract.UnpackLog(event, "JobSlashed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerReservePayoutIterator is returned from FilterReservePayout and is used to iterate over the raw logs and unpacked data for ReservePayout events raised by the Ledger contract.
type LedgerReservePayoutIterator struct {
	Event *LedgerReservePayout // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LedgerReservePayoutIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerReservePayout)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LedgerReservePayout)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LedgerReservePayoutIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerReservePayoutIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerReservePayout represents a ReservePayout event raised by the Ledger contract.
type LedgerReservePayout struct {
	To         common.Address
	WeiAmount  *big.Int
	ReasonHash [32]byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterReservePayout is a free log retrieval operation binding the contract event 0x1e6f90480e4be36746b6761cddf36b964cb95e87774a68a6172000ae945c493e.
//
// Solidity: event ReservePayout(address indexed to, uint256 weiAmount, bytes32 reasonHash)
func (_Ledger *LedgerFilterer) FilterReservePayout(opts *bind.FilterOpts, to []common.Address) (*LedgerReservePayoutIterator, error) {

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "ReservePayout", toRule)
	if err != nil {
		return nil, err
	}
	return &LedgerReservePayoutIterator{contract: _Ledger.contract, event: "ReservePayout", logs: logs, sub: sub}, nil
}

// WatchReservePayout is a free log subscription operation binding the contract event 0x1e6f90480e4be36746b6761cddf36b964cb95e87774a68a6172000ae945c493e.
//
// Solidity: event ReservePayout(address indexed to, uint256 weiAmount, bytes32 reasonHash)
func (_Ledger *LedgerFilterer) WatchReservePayout(opts *bind.WatchOpts, sink chan<- *LedgerReservePayout, to []common.Address) (event.Subscription, error) {

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "ReservePayout", toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerReservePayout)
				if err := _Ledger.contract.UnpackLog(event, "ReservePayout", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseReservePayout is a log parse operation binding the contract event 0x1e6f90480e4be36746b6761cddf36b964cb95e87774a68a6172000ae945c493e.
//
// Solidity: event ReservePayout(address indexed to, uint256 weiAmount, bytes32 reasonHash)
func (_Ledger *LedgerFilterer) ParseReservePayout(log types.Log) (*LedgerReservePayout, error) {
	event := new(LedgerReservePayout)
	if err := _Ledger.contract.UnpackLog(event, "ReservePayout", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerStakeDepositedIterator is returned from FilterStakeDeposited and is used to iterate over the raw logs and unpacked data for StakeDeposited events raised by the Ledger contract.
type LedgerStakeDepositedIterator struct {
	Event *LedgerStakeDeposited // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LedgerStakeDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerStakeDeposited)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LedgerStakeDeposited)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LedgerStakeDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerStakeDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerStakeDeposited represents a StakeDeposited event raised by the Ledger contract.
type LedgerStakeDeposited struct {
	Node      common.Address
	WeiAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStakeDeposited is a free log retrieval operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed node, uint256 weiAmount)
func (_Ledger *LedgerFilterer) FilterStakeDeposited(opts *bind.FilterOpts, node []common.Address) (*LedgerStakeDepositedIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "StakeDeposited", nodeRule)
	if err != nil {
		return nil, err
	}
	return &LedgerStakeDepositedIterator{contract: _Ledger.contract, event: "StakeDeposited", logs: logs, sub: sub}, nil
}

// WatchStakeDeposited is a free log subscription operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed node, uint256 weiAmount)
func (_Ledger *LedgerFilterer) WatchStakeDeposited(opts *bind.WatchOpts, sink chan<- *LedgerStakeDeposited, node []common.Address) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "StakeDeposited", nodeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerStakeDeposited)
				if err := _Ledger.contract.UnpackLog(event, "StakeDeposited", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStakeDeposited is a log parse operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed node, uint256 weiAmount)
func (_Ledger *LedgerFilterer) ParseStakeDeposited(log types.Log) (*LedgerStakeDeposited, error) {
	event := new(LedgerStakeDeposited)
	if err := _Ledger.contract.UnpackLog(event, "StakeDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerStakeLockedIterator is returned from FilterStakeLocked and is used to iterate over the raw logs and unpacked data for StakeLocked events raised by the Ledger contract.
type LedgerStakeLockedIterator struct {
	Event *LedgerStakeLocked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LedgerStakeLockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerStakeLocked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LedgerStakeLocked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LedgerStakeLockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerStakeLockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerStakeLocked represents a StakeLocked event raised by the Ledger contract.
type LedgerStakeLocked struct {
	Node      common.Address
	JobId     [32]byte
	WeiAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStakeLocked is a free log retrieval operation binding the contract event 0xff88c0639dfd5805c28287efa83ab295ba188cb063cce13f32ee627dd07b50f0.
//
// Solidity: event StakeLocked(address indexed node, bytes32 indexed jobId, uint256 weiAmount)
func (_Ledger *LedgerFilterer) FilterStakeLocked(opts *bind.FilterOpts, node []common.Address, jobId [][32]byte) (*LedgerStakeLockedIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "StakeLocked", nodeRule, jobIdRule)
	if err != nil {
		return nil, err
	}
	return &LedgerStakeLockedIterator{contract: _Ledger.contract, event: "StakeLocked", logs: logs, sub: sub}, nil
}

// WatchStakeLocked is a free log subscription operation binding the contract event 0xff88c0639dfd5805c28287efa83ab295ba188cb063cce13f32ee627dd07b50f0.
//
// Solidity: event StakeLocked(address indexed node, bytes32 indexed jobId, uint256 weiAmount)
func (_Ledger *LedgerFilterer) WatchStakeLocked(opts *bind.WatchOpts, sink chan<- *LedgerStakeLocked, node []common.Address, jobId [][32]byte) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "StakeLocked", nodeRule, jobIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerStakeLocked)
				if err := _Ledger.contract.UnpackLog(event, "StakeLocked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStakeLocked is a log parse operation binding the contract event 0xff88c0639dfd5805c28287efa83ab295ba188cb063cce13f32ee627dd07b50f0.
//
// Solidity: event StakeLocked(address indexed node, bytes32 indexed jobId, uint256 weiAmount)
func (_Ledger *LedgerFilterer) ParseStakeLocked(log types.Log) (*LedgerStakeLocked, error) {
	event := new(LedgerStakeLocked)
	if err := _Ledger.contract.UnpackLog(event, "StakeLocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerStakeWithdrawnIterator is returned from FilterStakeWithdrawn and is used to iterate over the raw logs and unpacked data for StakeWithdrawn events raised by the Ledger contract.
type LedgerStakeWithdrawnIterator struct {
	Event *LedgerStakeWithdrawn // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *LedgerStakeWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerStakeWithdrawn)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(LedgerStakeWithdrawn)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *LedgerStakeWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerStakeWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerStakeWithdrawn represents a StakeWithdrawn event raised by the Ledger contract.
type LedgerStakeWithdrawn struct {
	Node      common.Address
	WeiAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStakeWithdrawn is a free log retrieval operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed node, uint256 weiAmount)
func (_Ledger *LedgerFilterer) FilterStakeWithdrawn(opts *bind.FilterOpts, node []common.Address) (*LedgerStakeWithdrawnIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "StakeWithdrawn", nodeRule)
	if err != nil {
		return nil, err
	}
	return &LedgerStakeWithdrawnIterator{contract: _Ledger.contract, event: "StakeWithdrawn", logs: logs, sub: sub}, nil
}

// WatchStakeWithdrawn is a free log subscription operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed node, uint256 weiAmount)
func (_Ledger *LedgerFilterer) WatchStakeWithdrawn(opts *bind.WatchOpts, sink chan<- *LedgerStakeWithdrawn, node []common.Address) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "StakeWithdrawn", nodeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerStakeWithdrawn)
				if err := _Ledger.contract.UnpackLog(event, "StakeWithdrawn", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStakeWithdrawn is a log parse operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed node, uint256 weiAmount)
func (_Ledger *LedgerFilterer) ParseStakeWithdrawn(log types.Log) (*LedgerStakeWithdrawn, error) {
	event := new(LedgerStakeWithdrawn)
	if err := _Ledger.contract.UnpackLog(event, "StakeWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
