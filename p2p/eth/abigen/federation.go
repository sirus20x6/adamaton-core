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

// FederationMetaData contains all meta data concerning the Federation contract.
var FederationMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"safe\",\"type\":\"address\"},{\"name\":\"registry\",\"type\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"bootstrapGenesis\",\"inputs\":[{\"name\":\"founder\",\"type\":\"address\"},{\"name\":\"premineEarnedScore\",\"type\":\"int256\"},{\"name\":\"premineDonatedWei\",\"type\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"registerPool\",\"inputs\":[{\"name\":\"taxBps\",\"type\":\"uint16\"},{\"name\":\"kycRequired\",\"type\":\"bool\"}],\"outputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"joinPool\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"leavePool\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"poolTaxBps\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"poolOf\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"addDonationCredit\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"onAuditOutcome\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\"},{\"name\":\"pass\",\"type\":\"bool\"},{\"name\":\"severityBps\",\"type\":\"int16\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"effectiveReputationCap\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"defaultCount\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"reputations\",\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"earnedScore\",\"type\":\"int256\"},{\"name\":\"donatedVerified\",\"type\":\"uint256\"},{\"name\":\"poolEndorsement\",\"type\":\"int256\"},{\"name\":\"defaultCount\",\"type\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setPerClientCredit\",\"inputs\":[{\"name\":\"perNodeMaxWei\",\"type\":\"uint256\"},{\"name\":\"totalExposureWei\",\"type\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"consumeCredit\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\"},{\"name\":\"debtor\",\"type\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"repayCredit\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\"},{\"name\":\"debtor\",\"type\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"debtWei\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\"},{\"name\":\"debtor\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"creditPolicies\",\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"perNodeMaxWei\",\"type\":\"uint256\"},{\"name\":\"totalExposureWei\",\"type\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"outstandingExposureWei\",\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"RepUpdated\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true},{\"name\":\"newScore\",\"type\":\"int256\",\"indexed\":false},{\"name\":\"newDefaultCount\",\"type\":\"uint32\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CreditExtended\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"indexed\":true},{\"name\":\"debtor\",\"type\":\"address\",\"indexed\":true},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CreditRepaid\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"indexed\":true},{\"name\":\"debtor\",\"type\":\"address\",\"indexed\":true},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolRegistered\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"indexed\":true},{\"name\":\"operator\",\"type\":\"address\",\"indexed\":true}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolJoined\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"indexed\":true},{\"name\":\"node\",\"type\":\"address\",\"indexed\":true}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolLeft\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"indexed\":true},{\"name\":\"node\",\"type\":\"address\",\"indexed\":true}],\"anonymous\":false}]",
}

// FederationABI is the input ABI used to generate the binding from.
// Deprecated: Use FederationMetaData.ABI instead.
var FederationABI = FederationMetaData.ABI

// Federation is an auto generated Go binding around an Ethereum contract.
type Federation struct {
	FederationCaller     // Read-only binding to the contract
	FederationTransactor // Write-only binding to the contract
	FederationFilterer   // Log filterer for contract events
}

// FederationCaller is an auto generated read-only Go binding around an Ethereum contract.
type FederationCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FederationTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FederationTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FederationFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FederationFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FederationSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FederationSession struct {
	Contract     *Federation       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FederationCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FederationCallerSession struct {
	Contract *FederationCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// FederationTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FederationTransactorSession struct {
	Contract     *FederationTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// FederationRaw is an auto generated low-level Go binding around an Ethereum contract.
type FederationRaw struct {
	Contract *Federation // Generic contract binding to access the raw methods on
}

// FederationCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FederationCallerRaw struct {
	Contract *FederationCaller // Generic read-only contract binding to access the raw methods on
}

// FederationTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FederationTransactorRaw struct {
	Contract *FederationTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFederation creates a new instance of Federation, bound to a specific deployed contract.
func NewFederation(address common.Address, backend bind.ContractBackend) (*Federation, error) {
	contract, err := bindFederation(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Federation{FederationCaller: FederationCaller{contract: contract}, FederationTransactor: FederationTransactor{contract: contract}, FederationFilterer: FederationFilterer{contract: contract}}, nil
}

// NewFederationCaller creates a new read-only instance of Federation, bound to a specific deployed contract.
func NewFederationCaller(address common.Address, caller bind.ContractCaller) (*FederationCaller, error) {
	contract, err := bindFederation(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FederationCaller{contract: contract}, nil
}

// NewFederationTransactor creates a new write-only instance of Federation, bound to a specific deployed contract.
func NewFederationTransactor(address common.Address, transactor bind.ContractTransactor) (*FederationTransactor, error) {
	contract, err := bindFederation(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FederationTransactor{contract: contract}, nil
}

// NewFederationFilterer creates a new log filterer instance of Federation, bound to a specific deployed contract.
func NewFederationFilterer(address common.Address, filterer bind.ContractFilterer) (*FederationFilterer, error) {
	contract, err := bindFederation(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FederationFilterer{contract: contract}, nil
}

// bindFederation binds a generic wrapper to an already deployed contract.
func bindFederation(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FederationMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Federation *FederationRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Federation.Contract.FederationCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Federation *FederationRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Federation.Contract.FederationTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Federation *FederationRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Federation.Contract.FederationTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Federation *FederationCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Federation.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Federation *FederationTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Federation.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Federation *FederationTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Federation.Contract.contract.Transact(opts, method, params...)
}

// CreditPolicies is a free data retrieval call binding the contract method 0xf7214169.
//
// Solidity: function creditPolicies(address ) view returns(uint256 perNodeMaxWei, uint256 totalExposureWei)
func (_Federation *FederationCaller) CreditPolicies(opts *bind.CallOpts, arg0 common.Address) (struct {
	PerNodeMaxWei    *big.Int
	TotalExposureWei *big.Int
}, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "creditPolicies", arg0)

	outstruct := new(struct {
		PerNodeMaxWei    *big.Int
		TotalExposureWei *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PerNodeMaxWei = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.TotalExposureWei = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// CreditPolicies is a free data retrieval call binding the contract method 0xf7214169.
//
// Solidity: function creditPolicies(address ) view returns(uint256 perNodeMaxWei, uint256 totalExposureWei)
func (_Federation *FederationSession) CreditPolicies(arg0 common.Address) (struct {
	PerNodeMaxWei    *big.Int
	TotalExposureWei *big.Int
}, error) {
	return _Federation.Contract.CreditPolicies(&_Federation.CallOpts, arg0)
}

// CreditPolicies is a free data retrieval call binding the contract method 0xf7214169.
//
// Solidity: function creditPolicies(address ) view returns(uint256 perNodeMaxWei, uint256 totalExposureWei)
func (_Federation *FederationCallerSession) CreditPolicies(arg0 common.Address) (struct {
	PerNodeMaxWei    *big.Int
	TotalExposureWei *big.Int
}, error) {
	return _Federation.Contract.CreditPolicies(&_Federation.CallOpts, arg0)
}

// DebtWei is a free data retrieval call binding the contract method 0xe47eff77.
//
// Solidity: function debtWei(address creditor, address debtor) view returns(uint256)
func (_Federation *FederationCaller) DebtWei(opts *bind.CallOpts, creditor common.Address, debtor common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "debtWei", creditor, debtor)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DebtWei is a free data retrieval call binding the contract method 0xe47eff77.
//
// Solidity: function debtWei(address creditor, address debtor) view returns(uint256)
func (_Federation *FederationSession) DebtWei(creditor common.Address, debtor common.Address) (*big.Int, error) {
	return _Federation.Contract.DebtWei(&_Federation.CallOpts, creditor, debtor)
}

// DebtWei is a free data retrieval call binding the contract method 0xe47eff77.
//
// Solidity: function debtWei(address creditor, address debtor) view returns(uint256)
func (_Federation *FederationCallerSession) DebtWei(creditor common.Address, debtor common.Address) (*big.Int, error) {
	return _Federation.Contract.DebtWei(&_Federation.CallOpts, creditor, debtor)
}

// DefaultCount is a free data retrieval call binding the contract method 0x42d46186.
//
// Solidity: function defaultCount(address node) view returns(uint32)
func (_Federation *FederationCaller) DefaultCount(opts *bind.CallOpts, node common.Address) (uint32, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "defaultCount", node)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// DefaultCount is a free data retrieval call binding the contract method 0x42d46186.
//
// Solidity: function defaultCount(address node) view returns(uint32)
func (_Federation *FederationSession) DefaultCount(node common.Address) (uint32, error) {
	return _Federation.Contract.DefaultCount(&_Federation.CallOpts, node)
}

// DefaultCount is a free data retrieval call binding the contract method 0x42d46186.
//
// Solidity: function defaultCount(address node) view returns(uint32)
func (_Federation *FederationCallerSession) DefaultCount(node common.Address) (uint32, error) {
	return _Federation.Contract.DefaultCount(&_Federation.CallOpts, node)
}

// EffectiveReputationCap is a free data retrieval call binding the contract method 0x5ed7c6e2.
//
// Solidity: function effectiveReputationCap(address node) view returns(int256)
func (_Federation *FederationCaller) EffectiveReputationCap(opts *bind.CallOpts, node common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "effectiveReputationCap", node)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EffectiveReputationCap is a free data retrieval call binding the contract method 0x5ed7c6e2.
//
// Solidity: function effectiveReputationCap(address node) view returns(int256)
func (_Federation *FederationSession) EffectiveReputationCap(node common.Address) (*big.Int, error) {
	return _Federation.Contract.EffectiveReputationCap(&_Federation.CallOpts, node)
}

// EffectiveReputationCap is a free data retrieval call binding the contract method 0x5ed7c6e2.
//
// Solidity: function effectiveReputationCap(address node) view returns(int256)
func (_Federation *FederationCallerSession) EffectiveReputationCap(node common.Address) (*big.Int, error) {
	return _Federation.Contract.EffectiveReputationCap(&_Federation.CallOpts, node)
}

// OutstandingExposureWei is a free data retrieval call binding the contract method 0xb82bc2f5.
//
// Solidity: function outstandingExposureWei(address ) view returns(uint256)
func (_Federation *FederationCaller) OutstandingExposureWei(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "outstandingExposureWei", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OutstandingExposureWei is a free data retrieval call binding the contract method 0xb82bc2f5.
//
// Solidity: function outstandingExposureWei(address ) view returns(uint256)
func (_Federation *FederationSession) OutstandingExposureWei(arg0 common.Address) (*big.Int, error) {
	return _Federation.Contract.OutstandingExposureWei(&_Federation.CallOpts, arg0)
}

// OutstandingExposureWei is a free data retrieval call binding the contract method 0xb82bc2f5.
//
// Solidity: function outstandingExposureWei(address ) view returns(uint256)
func (_Federation *FederationCallerSession) OutstandingExposureWei(arg0 common.Address) (*big.Int, error) {
	return _Federation.Contract.OutstandingExposureWei(&_Federation.CallOpts, arg0)
}

// PoolOf is a free data retrieval call binding the contract method 0x988b1fa7.
//
// Solidity: function poolOf(address node) view returns(bytes32)
func (_Federation *FederationCaller) PoolOf(opts *bind.CallOpts, node common.Address) ([32]byte, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "poolOf", node)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PoolOf is a free data retrieval call binding the contract method 0x988b1fa7.
//
// Solidity: function poolOf(address node) view returns(bytes32)
func (_Federation *FederationSession) PoolOf(node common.Address) ([32]byte, error) {
	return _Federation.Contract.PoolOf(&_Federation.CallOpts, node)
}

// PoolOf is a free data retrieval call binding the contract method 0x988b1fa7.
//
// Solidity: function poolOf(address node) view returns(bytes32)
func (_Federation *FederationCallerSession) PoolOf(node common.Address) ([32]byte, error) {
	return _Federation.Contract.PoolOf(&_Federation.CallOpts, node)
}

// PoolTaxBps is a free data retrieval call binding the contract method 0x498fbcc2.
//
// Solidity: function poolTaxBps(bytes32 poolId) view returns(uint16)
func (_Federation *FederationCaller) PoolTaxBps(opts *bind.CallOpts, poolId [32]byte) (uint16, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "poolTaxBps", poolId)

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// PoolTaxBps is a free data retrieval call binding the contract method 0x498fbcc2.
//
// Solidity: function poolTaxBps(bytes32 poolId) view returns(uint16)
func (_Federation *FederationSession) PoolTaxBps(poolId [32]byte) (uint16, error) {
	return _Federation.Contract.PoolTaxBps(&_Federation.CallOpts, poolId)
}

// PoolTaxBps is a free data retrieval call binding the contract method 0x498fbcc2.
//
// Solidity: function poolTaxBps(bytes32 poolId) view returns(uint16)
func (_Federation *FederationCallerSession) PoolTaxBps(poolId [32]byte) (uint16, error) {
	return _Federation.Contract.PoolTaxBps(&_Federation.CallOpts, poolId)
}

// Reputations is a free data retrieval call binding the contract method 0x06fa15a7.
//
// Solidity: function reputations(address ) view returns(int256 earnedScore, uint256 donatedVerified, int256 poolEndorsement, uint32 defaultCount)
func (_Federation *FederationCaller) Reputations(opts *bind.CallOpts, arg0 common.Address) (struct {
	EarnedScore     *big.Int
	DonatedVerified *big.Int
	PoolEndorsement *big.Int
	DefaultCount    uint32
}, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "reputations", arg0)

	outstruct := new(struct {
		EarnedScore     *big.Int
		DonatedVerified *big.Int
		PoolEndorsement *big.Int
		DefaultCount    uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.EarnedScore = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.DonatedVerified = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.PoolEndorsement = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.DefaultCount = *abi.ConvertType(out[3], new(uint32)).(*uint32)

	return *outstruct, err

}

// Reputations is a free data retrieval call binding the contract method 0x06fa15a7.
//
// Solidity: function reputations(address ) view returns(int256 earnedScore, uint256 donatedVerified, int256 poolEndorsement, uint32 defaultCount)
func (_Federation *FederationSession) Reputations(arg0 common.Address) (struct {
	EarnedScore     *big.Int
	DonatedVerified *big.Int
	PoolEndorsement *big.Int
	DefaultCount    uint32
}, error) {
	return _Federation.Contract.Reputations(&_Federation.CallOpts, arg0)
}

// Reputations is a free data retrieval call binding the contract method 0x06fa15a7.
//
// Solidity: function reputations(address ) view returns(int256 earnedScore, uint256 donatedVerified, int256 poolEndorsement, uint32 defaultCount)
func (_Federation *FederationCallerSession) Reputations(arg0 common.Address) (struct {
	EarnedScore     *big.Int
	DonatedVerified *big.Int
	PoolEndorsement *big.Int
	DefaultCount    uint32
}, error) {
	return _Federation.Contract.Reputations(&_Federation.CallOpts, arg0)
}

// AddDonationCredit is a paid mutator transaction binding the contract method 0x464f5d53.
//
// Solidity: function addDonationCredit(address node, uint256 weiAmount) returns()
func (_Federation *FederationTransactor) AddDonationCredit(opts *bind.TransactOpts, node common.Address, weiAmount *big.Int) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "addDonationCredit", node, weiAmount)
}

// AddDonationCredit is a paid mutator transaction binding the contract method 0x464f5d53.
//
// Solidity: function addDonationCredit(address node, uint256 weiAmount) returns()
func (_Federation *FederationSession) AddDonationCredit(node common.Address, weiAmount *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.AddDonationCredit(&_Federation.TransactOpts, node, weiAmount)
}

// AddDonationCredit is a paid mutator transaction binding the contract method 0x464f5d53.
//
// Solidity: function addDonationCredit(address node, uint256 weiAmount) returns()
func (_Federation *FederationTransactorSession) AddDonationCredit(node common.Address, weiAmount *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.AddDonationCredit(&_Federation.TransactOpts, node, weiAmount)
}

// BootstrapGenesis is a paid mutator transaction binding the contract method 0x0aeba360.
//
// Solidity: function bootstrapGenesis(address founder, int256 premineEarnedScore, uint256 premineDonatedWei) returns()
func (_Federation *FederationTransactor) BootstrapGenesis(opts *bind.TransactOpts, founder common.Address, premineEarnedScore *big.Int, premineDonatedWei *big.Int) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "bootstrapGenesis", founder, premineEarnedScore, premineDonatedWei)
}

// BootstrapGenesis is a paid mutator transaction binding the contract method 0x0aeba360.
//
// Solidity: function bootstrapGenesis(address founder, int256 premineEarnedScore, uint256 premineDonatedWei) returns()
func (_Federation *FederationSession) BootstrapGenesis(founder common.Address, premineEarnedScore *big.Int, premineDonatedWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.BootstrapGenesis(&_Federation.TransactOpts, founder, premineEarnedScore, premineDonatedWei)
}

// BootstrapGenesis is a paid mutator transaction binding the contract method 0x0aeba360.
//
// Solidity: function bootstrapGenesis(address founder, int256 premineEarnedScore, uint256 premineDonatedWei) returns()
func (_Federation *FederationTransactorSession) BootstrapGenesis(founder common.Address, premineEarnedScore *big.Int, premineDonatedWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.BootstrapGenesis(&_Federation.TransactOpts, founder, premineEarnedScore, premineDonatedWei)
}

// ConsumeCredit is a paid mutator transaction binding the contract method 0x87e16d1b.
//
// Solidity: function consumeCredit(address creditor, address debtor, uint256 weiAmount) returns(bool)
func (_Federation *FederationTransactor) ConsumeCredit(opts *bind.TransactOpts, creditor common.Address, debtor common.Address, weiAmount *big.Int) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "consumeCredit", creditor, debtor, weiAmount)
}

// ConsumeCredit is a paid mutator transaction binding the contract method 0x87e16d1b.
//
// Solidity: function consumeCredit(address creditor, address debtor, uint256 weiAmount) returns(bool)
func (_Federation *FederationSession) ConsumeCredit(creditor common.Address, debtor common.Address, weiAmount *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.ConsumeCredit(&_Federation.TransactOpts, creditor, debtor, weiAmount)
}

// ConsumeCredit is a paid mutator transaction binding the contract method 0x87e16d1b.
//
// Solidity: function consumeCredit(address creditor, address debtor, uint256 weiAmount) returns(bool)
func (_Federation *FederationTransactorSession) ConsumeCredit(creditor common.Address, debtor common.Address, weiAmount *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.ConsumeCredit(&_Federation.TransactOpts, creditor, debtor, weiAmount)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address safe, address registry) returns()
func (_Federation *FederationTransactor) Initialize(opts *bind.TransactOpts, safe common.Address, registry common.Address) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "initialize", safe, registry)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address safe, address registry) returns()
func (_Federation *FederationSession) Initialize(safe common.Address, registry common.Address) (*types.Transaction, error) {
	return _Federation.Contract.Initialize(&_Federation.TransactOpts, safe, registry)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address safe, address registry) returns()
func (_Federation *FederationTransactorSession) Initialize(safe common.Address, registry common.Address) (*types.Transaction, error) {
	return _Federation.Contract.Initialize(&_Federation.TransactOpts, safe, registry)
}

// JoinPool is a paid mutator transaction binding the contract method 0x65a41dbd.
//
// Solidity: function joinPool(bytes32 poolId) returns()
func (_Federation *FederationTransactor) JoinPool(opts *bind.TransactOpts, poolId [32]byte) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "joinPool", poolId)
}

// JoinPool is a paid mutator transaction binding the contract method 0x65a41dbd.
//
// Solidity: function joinPool(bytes32 poolId) returns()
func (_Federation *FederationSession) JoinPool(poolId [32]byte) (*types.Transaction, error) {
	return _Federation.Contract.JoinPool(&_Federation.TransactOpts, poolId)
}

// JoinPool is a paid mutator transaction binding the contract method 0x65a41dbd.
//
// Solidity: function joinPool(bytes32 poolId) returns()
func (_Federation *FederationTransactorSession) JoinPool(poolId [32]byte) (*types.Transaction, error) {
	return _Federation.Contract.JoinPool(&_Federation.TransactOpts, poolId)
}

// LeavePool is a paid mutator transaction binding the contract method 0xf19e9d81.
//
// Solidity: function leavePool() returns()
func (_Federation *FederationTransactor) LeavePool(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "leavePool")
}

// LeavePool is a paid mutator transaction binding the contract method 0xf19e9d81.
//
// Solidity: function leavePool() returns()
func (_Federation *FederationSession) LeavePool() (*types.Transaction, error) {
	return _Federation.Contract.LeavePool(&_Federation.TransactOpts)
}

// LeavePool is a paid mutator transaction binding the contract method 0xf19e9d81.
//
// Solidity: function leavePool() returns()
func (_Federation *FederationTransactorSession) LeavePool() (*types.Transaction, error) {
	return _Federation.Contract.LeavePool(&_Federation.TransactOpts)
}

// OnAuditOutcome is a paid mutator transaction binding the contract method 0x126af5dc.
//
// Solidity: function onAuditOutcome(bytes32 jobId, address worker, bool pass, int16 severityBps) returns()
func (_Federation *FederationTransactor) OnAuditOutcome(opts *bind.TransactOpts, jobId [32]byte, worker common.Address, pass bool, severityBps int16) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "onAuditOutcome", jobId, worker, pass, severityBps)
}

// OnAuditOutcome is a paid mutator transaction binding the contract method 0x126af5dc.
//
// Solidity: function onAuditOutcome(bytes32 jobId, address worker, bool pass, int16 severityBps) returns()
func (_Federation *FederationSession) OnAuditOutcome(jobId [32]byte, worker common.Address, pass bool, severityBps int16) (*types.Transaction, error) {
	return _Federation.Contract.OnAuditOutcome(&_Federation.TransactOpts, jobId, worker, pass, severityBps)
}

// OnAuditOutcome is a paid mutator transaction binding the contract method 0x126af5dc.
//
// Solidity: function onAuditOutcome(bytes32 jobId, address worker, bool pass, int16 severityBps) returns()
func (_Federation *FederationTransactorSession) OnAuditOutcome(jobId [32]byte, worker common.Address, pass bool, severityBps int16) (*types.Transaction, error) {
	return _Federation.Contract.OnAuditOutcome(&_Federation.TransactOpts, jobId, worker, pass, severityBps)
}

// RegisterPool is a paid mutator transaction binding the contract method 0x9a893fac.
//
// Solidity: function registerPool(uint16 taxBps, bool kycRequired) returns(bytes32 poolId)
func (_Federation *FederationTransactor) RegisterPool(opts *bind.TransactOpts, taxBps uint16, kycRequired bool) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "registerPool", taxBps, kycRequired)
}

// RegisterPool is a paid mutator transaction binding the contract method 0x9a893fac.
//
// Solidity: function registerPool(uint16 taxBps, bool kycRequired) returns(bytes32 poolId)
func (_Federation *FederationSession) RegisterPool(taxBps uint16, kycRequired bool) (*types.Transaction, error) {
	return _Federation.Contract.RegisterPool(&_Federation.TransactOpts, taxBps, kycRequired)
}

// RegisterPool is a paid mutator transaction binding the contract method 0x9a893fac.
//
// Solidity: function registerPool(uint16 taxBps, bool kycRequired) returns(bytes32 poolId)
func (_Federation *FederationTransactorSession) RegisterPool(taxBps uint16, kycRequired bool) (*types.Transaction, error) {
	return _Federation.Contract.RegisterPool(&_Federation.TransactOpts, taxBps, kycRequired)
}

// RepayCredit is a paid mutator transaction binding the contract method 0x8dadc6c3.
//
// Solidity: function repayCredit(address creditor, address debtor, uint256 weiAmount) returns()
func (_Federation *FederationTransactor) RepayCredit(opts *bind.TransactOpts, creditor common.Address, debtor common.Address, weiAmount *big.Int) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "repayCredit", creditor, debtor, weiAmount)
}

// RepayCredit is a paid mutator transaction binding the contract method 0x8dadc6c3.
//
// Solidity: function repayCredit(address creditor, address debtor, uint256 weiAmount) returns()
func (_Federation *FederationSession) RepayCredit(creditor common.Address, debtor common.Address, weiAmount *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.RepayCredit(&_Federation.TransactOpts, creditor, debtor, weiAmount)
}

// RepayCredit is a paid mutator transaction binding the contract method 0x8dadc6c3.
//
// Solidity: function repayCredit(address creditor, address debtor, uint256 weiAmount) returns()
func (_Federation *FederationTransactorSession) RepayCredit(creditor common.Address, debtor common.Address, weiAmount *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.RepayCredit(&_Federation.TransactOpts, creditor, debtor, weiAmount)
}

// SetPerClientCredit is a paid mutator transaction binding the contract method 0x0e87514b.
//
// Solidity: function setPerClientCredit(uint256 perNodeMaxWei, uint256 totalExposureWei) returns()
func (_Federation *FederationTransactor) SetPerClientCredit(opts *bind.TransactOpts, perNodeMaxWei *big.Int, totalExposureWei *big.Int) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "setPerClientCredit", perNodeMaxWei, totalExposureWei)
}

// SetPerClientCredit is a paid mutator transaction binding the contract method 0x0e87514b.
//
// Solidity: function setPerClientCredit(uint256 perNodeMaxWei, uint256 totalExposureWei) returns()
func (_Federation *FederationSession) SetPerClientCredit(perNodeMaxWei *big.Int, totalExposureWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.SetPerClientCredit(&_Federation.TransactOpts, perNodeMaxWei, totalExposureWei)
}

// SetPerClientCredit is a paid mutator transaction binding the contract method 0x0e87514b.
//
// Solidity: function setPerClientCredit(uint256 perNodeMaxWei, uint256 totalExposureWei) returns()
func (_Federation *FederationTransactorSession) SetPerClientCredit(perNodeMaxWei *big.Int, totalExposureWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.SetPerClientCredit(&_Federation.TransactOpts, perNodeMaxWei, totalExposureWei)
}

// FederationCreditExtendedIterator is returned from FilterCreditExtended and is used to iterate over the raw logs and unpacked data for CreditExtended events raised by the Federation contract.
type FederationCreditExtendedIterator struct {
	Event *FederationCreditExtended // Event containing the contract specifics and raw log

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
func (it *FederationCreditExtendedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationCreditExtended)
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
		it.Event = new(FederationCreditExtended)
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
func (it *FederationCreditExtendedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationCreditExtendedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationCreditExtended represents a CreditExtended event raised by the Federation contract.
type FederationCreditExtended struct {
	Creditor  common.Address
	Debtor    common.Address
	WeiAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCreditExtended is a free log retrieval operation binding the contract event 0xfa5085731a93eb8227034f6428a642b356233d2e0d2a419309e42896b8b102f0.
//
// Solidity: event CreditExtended(address indexed creditor, address indexed debtor, uint256 weiAmount)
func (_Federation *FederationFilterer) FilterCreditExtended(opts *bind.FilterOpts, creditor []common.Address, debtor []common.Address) (*FederationCreditExtendedIterator, error) {

	var creditorRule []interface{}
	for _, creditorItem := range creditor {
		creditorRule = append(creditorRule, creditorItem)
	}
	var debtorRule []interface{}
	for _, debtorItem := range debtor {
		debtorRule = append(debtorRule, debtorItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "CreditExtended", creditorRule, debtorRule)
	if err != nil {
		return nil, err
	}
	return &FederationCreditExtendedIterator{contract: _Federation.contract, event: "CreditExtended", logs: logs, sub: sub}, nil
}

// WatchCreditExtended is a free log subscription operation binding the contract event 0xfa5085731a93eb8227034f6428a642b356233d2e0d2a419309e42896b8b102f0.
//
// Solidity: event CreditExtended(address indexed creditor, address indexed debtor, uint256 weiAmount)
func (_Federation *FederationFilterer) WatchCreditExtended(opts *bind.WatchOpts, sink chan<- *FederationCreditExtended, creditor []common.Address, debtor []common.Address) (event.Subscription, error) {

	var creditorRule []interface{}
	for _, creditorItem := range creditor {
		creditorRule = append(creditorRule, creditorItem)
	}
	var debtorRule []interface{}
	for _, debtorItem := range debtor {
		debtorRule = append(debtorRule, debtorItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "CreditExtended", creditorRule, debtorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationCreditExtended)
				if err := _Federation.contract.UnpackLog(event, "CreditExtended", log); err != nil {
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

// ParseCreditExtended is a log parse operation binding the contract event 0xfa5085731a93eb8227034f6428a642b356233d2e0d2a419309e42896b8b102f0.
//
// Solidity: event CreditExtended(address indexed creditor, address indexed debtor, uint256 weiAmount)
func (_Federation *FederationFilterer) ParseCreditExtended(log types.Log) (*FederationCreditExtended, error) {
	event := new(FederationCreditExtended)
	if err := _Federation.contract.UnpackLog(event, "CreditExtended", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationCreditRepaidIterator is returned from FilterCreditRepaid and is used to iterate over the raw logs and unpacked data for CreditRepaid events raised by the Federation contract.
type FederationCreditRepaidIterator struct {
	Event *FederationCreditRepaid // Event containing the contract specifics and raw log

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
func (it *FederationCreditRepaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationCreditRepaid)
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
		it.Event = new(FederationCreditRepaid)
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
func (it *FederationCreditRepaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationCreditRepaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationCreditRepaid represents a CreditRepaid event raised by the Federation contract.
type FederationCreditRepaid struct {
	Creditor  common.Address
	Debtor    common.Address
	WeiAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCreditRepaid is a free log retrieval operation binding the contract event 0x2435d16ca3f8b9a99ea69e5d64ec68e01735fcf00d0ffffb16be2931643db77a.
//
// Solidity: event CreditRepaid(address indexed creditor, address indexed debtor, uint256 weiAmount)
func (_Federation *FederationFilterer) FilterCreditRepaid(opts *bind.FilterOpts, creditor []common.Address, debtor []common.Address) (*FederationCreditRepaidIterator, error) {

	var creditorRule []interface{}
	for _, creditorItem := range creditor {
		creditorRule = append(creditorRule, creditorItem)
	}
	var debtorRule []interface{}
	for _, debtorItem := range debtor {
		debtorRule = append(debtorRule, debtorItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "CreditRepaid", creditorRule, debtorRule)
	if err != nil {
		return nil, err
	}
	return &FederationCreditRepaidIterator{contract: _Federation.contract, event: "CreditRepaid", logs: logs, sub: sub}, nil
}

// WatchCreditRepaid is a free log subscription operation binding the contract event 0x2435d16ca3f8b9a99ea69e5d64ec68e01735fcf00d0ffffb16be2931643db77a.
//
// Solidity: event CreditRepaid(address indexed creditor, address indexed debtor, uint256 weiAmount)
func (_Federation *FederationFilterer) WatchCreditRepaid(opts *bind.WatchOpts, sink chan<- *FederationCreditRepaid, creditor []common.Address, debtor []common.Address) (event.Subscription, error) {

	var creditorRule []interface{}
	for _, creditorItem := range creditor {
		creditorRule = append(creditorRule, creditorItem)
	}
	var debtorRule []interface{}
	for _, debtorItem := range debtor {
		debtorRule = append(debtorRule, debtorItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "CreditRepaid", creditorRule, debtorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationCreditRepaid)
				if err := _Federation.contract.UnpackLog(event, "CreditRepaid", log); err != nil {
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

// ParseCreditRepaid is a log parse operation binding the contract event 0x2435d16ca3f8b9a99ea69e5d64ec68e01735fcf00d0ffffb16be2931643db77a.
//
// Solidity: event CreditRepaid(address indexed creditor, address indexed debtor, uint256 weiAmount)
func (_Federation *FederationFilterer) ParseCreditRepaid(log types.Log) (*FederationCreditRepaid, error) {
	event := new(FederationCreditRepaid)
	if err := _Federation.contract.UnpackLog(event, "CreditRepaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationPoolJoinedIterator is returned from FilterPoolJoined and is used to iterate over the raw logs and unpacked data for PoolJoined events raised by the Federation contract.
type FederationPoolJoinedIterator struct {
	Event *FederationPoolJoined // Event containing the contract specifics and raw log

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
func (it *FederationPoolJoinedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationPoolJoined)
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
		it.Event = new(FederationPoolJoined)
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
func (it *FederationPoolJoinedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationPoolJoinedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationPoolJoined represents a PoolJoined event raised by the Federation contract.
type FederationPoolJoined struct {
	PoolId [32]byte
	Node   common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPoolJoined is a free log retrieval operation binding the contract event 0x65dc357738225e10f2cb79b72a1697b11d778a9b3802bbf0fb904f3bcfcbe0bf.
//
// Solidity: event PoolJoined(bytes32 indexed poolId, address indexed node)
func (_Federation *FederationFilterer) FilterPoolJoined(opts *bind.FilterOpts, poolId [][32]byte, node []common.Address) (*FederationPoolJoinedIterator, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "PoolJoined", poolIdRule, nodeRule)
	if err != nil {
		return nil, err
	}
	return &FederationPoolJoinedIterator{contract: _Federation.contract, event: "PoolJoined", logs: logs, sub: sub}, nil
}

// WatchPoolJoined is a free log subscription operation binding the contract event 0x65dc357738225e10f2cb79b72a1697b11d778a9b3802bbf0fb904f3bcfcbe0bf.
//
// Solidity: event PoolJoined(bytes32 indexed poolId, address indexed node)
func (_Federation *FederationFilterer) WatchPoolJoined(opts *bind.WatchOpts, sink chan<- *FederationPoolJoined, poolId [][32]byte, node []common.Address) (event.Subscription, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "PoolJoined", poolIdRule, nodeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationPoolJoined)
				if err := _Federation.contract.UnpackLog(event, "PoolJoined", log); err != nil {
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

// ParsePoolJoined is a log parse operation binding the contract event 0x65dc357738225e10f2cb79b72a1697b11d778a9b3802bbf0fb904f3bcfcbe0bf.
//
// Solidity: event PoolJoined(bytes32 indexed poolId, address indexed node)
func (_Federation *FederationFilterer) ParsePoolJoined(log types.Log) (*FederationPoolJoined, error) {
	event := new(FederationPoolJoined)
	if err := _Federation.contract.UnpackLog(event, "PoolJoined", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationPoolLeftIterator is returned from FilterPoolLeft and is used to iterate over the raw logs and unpacked data for PoolLeft events raised by the Federation contract.
type FederationPoolLeftIterator struct {
	Event *FederationPoolLeft // Event containing the contract specifics and raw log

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
func (it *FederationPoolLeftIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationPoolLeft)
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
		it.Event = new(FederationPoolLeft)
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
func (it *FederationPoolLeftIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationPoolLeftIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationPoolLeft represents a PoolLeft event raised by the Federation contract.
type FederationPoolLeft struct {
	PoolId [32]byte
	Node   common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPoolLeft is a free log retrieval operation binding the contract event 0x680d5fed78869fc4aa91290d1533766b037240bb9e519c0f93b03a7cd9694a4b.
//
// Solidity: event PoolLeft(bytes32 indexed poolId, address indexed node)
func (_Federation *FederationFilterer) FilterPoolLeft(opts *bind.FilterOpts, poolId [][32]byte, node []common.Address) (*FederationPoolLeftIterator, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "PoolLeft", poolIdRule, nodeRule)
	if err != nil {
		return nil, err
	}
	return &FederationPoolLeftIterator{contract: _Federation.contract, event: "PoolLeft", logs: logs, sub: sub}, nil
}

// WatchPoolLeft is a free log subscription operation binding the contract event 0x680d5fed78869fc4aa91290d1533766b037240bb9e519c0f93b03a7cd9694a4b.
//
// Solidity: event PoolLeft(bytes32 indexed poolId, address indexed node)
func (_Federation *FederationFilterer) WatchPoolLeft(opts *bind.WatchOpts, sink chan<- *FederationPoolLeft, poolId [][32]byte, node []common.Address) (event.Subscription, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "PoolLeft", poolIdRule, nodeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationPoolLeft)
				if err := _Federation.contract.UnpackLog(event, "PoolLeft", log); err != nil {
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

// ParsePoolLeft is a log parse operation binding the contract event 0x680d5fed78869fc4aa91290d1533766b037240bb9e519c0f93b03a7cd9694a4b.
//
// Solidity: event PoolLeft(bytes32 indexed poolId, address indexed node)
func (_Federation *FederationFilterer) ParsePoolLeft(log types.Log) (*FederationPoolLeft, error) {
	event := new(FederationPoolLeft)
	if err := _Federation.contract.UnpackLog(event, "PoolLeft", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationPoolRegisteredIterator is returned from FilterPoolRegistered and is used to iterate over the raw logs and unpacked data for PoolRegistered events raised by the Federation contract.
type FederationPoolRegisteredIterator struct {
	Event *FederationPoolRegistered // Event containing the contract specifics and raw log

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
func (it *FederationPoolRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationPoolRegistered)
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
		it.Event = new(FederationPoolRegistered)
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
func (it *FederationPoolRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationPoolRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationPoolRegistered represents a PoolRegistered event raised by the Federation contract.
type FederationPoolRegistered struct {
	PoolId   [32]byte
	Operator common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterPoolRegistered is a free log retrieval operation binding the contract event 0x946e67eaf397721464cb56b8b0ac3a2314899a244844b0bcd6d229daecde1721.
//
// Solidity: event PoolRegistered(bytes32 indexed poolId, address indexed operator)
func (_Federation *FederationFilterer) FilterPoolRegistered(opts *bind.FilterOpts, poolId [][32]byte, operator []common.Address) (*FederationPoolRegisteredIterator, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "PoolRegistered", poolIdRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return &FederationPoolRegisteredIterator{contract: _Federation.contract, event: "PoolRegistered", logs: logs, sub: sub}, nil
}

// WatchPoolRegistered is a free log subscription operation binding the contract event 0x946e67eaf397721464cb56b8b0ac3a2314899a244844b0bcd6d229daecde1721.
//
// Solidity: event PoolRegistered(bytes32 indexed poolId, address indexed operator)
func (_Federation *FederationFilterer) WatchPoolRegistered(opts *bind.WatchOpts, sink chan<- *FederationPoolRegistered, poolId [][32]byte, operator []common.Address) (event.Subscription, error) {

	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "PoolRegistered", poolIdRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationPoolRegistered)
				if err := _Federation.contract.UnpackLog(event, "PoolRegistered", log); err != nil {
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

// ParsePoolRegistered is a log parse operation binding the contract event 0x946e67eaf397721464cb56b8b0ac3a2314899a244844b0bcd6d229daecde1721.
//
// Solidity: event PoolRegistered(bytes32 indexed poolId, address indexed operator)
func (_Federation *FederationFilterer) ParsePoolRegistered(log types.Log) (*FederationPoolRegistered, error) {
	event := new(FederationPoolRegistered)
	if err := _Federation.contract.UnpackLog(event, "PoolRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationRepUpdatedIterator is returned from FilterRepUpdated and is used to iterate over the raw logs and unpacked data for RepUpdated events raised by the Federation contract.
type FederationRepUpdatedIterator struct {
	Event *FederationRepUpdated // Event containing the contract specifics and raw log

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
func (it *FederationRepUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationRepUpdated)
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
		it.Event = new(FederationRepUpdated)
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
func (it *FederationRepUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationRepUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationRepUpdated represents a RepUpdated event raised by the Federation contract.
type FederationRepUpdated struct {
	Node            common.Address
	NewScore        *big.Int
	NewDefaultCount uint32
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterRepUpdated is a free log retrieval operation binding the contract event 0xe5e6d07893881a2e3dc1975bd764de6b29c2f53c1ec2ff70810ee4c4af894152.
//
// Solidity: event RepUpdated(address indexed node, int256 newScore, uint32 newDefaultCount)
func (_Federation *FederationFilterer) FilterRepUpdated(opts *bind.FilterOpts, node []common.Address) (*FederationRepUpdatedIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "RepUpdated", nodeRule)
	if err != nil {
		return nil, err
	}
	return &FederationRepUpdatedIterator{contract: _Federation.contract, event: "RepUpdated", logs: logs, sub: sub}, nil
}

// WatchRepUpdated is a free log subscription operation binding the contract event 0xe5e6d07893881a2e3dc1975bd764de6b29c2f53c1ec2ff70810ee4c4af894152.
//
// Solidity: event RepUpdated(address indexed node, int256 newScore, uint32 newDefaultCount)
func (_Federation *FederationFilterer) WatchRepUpdated(opts *bind.WatchOpts, sink chan<- *FederationRepUpdated, node []common.Address) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "RepUpdated", nodeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationRepUpdated)
				if err := _Federation.contract.UnpackLog(event, "RepUpdated", log); err != nil {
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

// ParseRepUpdated is a log parse operation binding the contract event 0xe5e6d07893881a2e3dc1975bd764de6b29c2f53c1ec2ff70810ee4c4af894152.
//
// Solidity: event RepUpdated(address indexed node, int256 newScore, uint32 newDefaultCount)
func (_Federation *FederationFilterer) ParseRepUpdated(log types.Log) (*FederationRepUpdated, error) {
	event := new(FederationRepUpdated)
	if err := _Federation.contract.UnpackLog(event, "RepUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
