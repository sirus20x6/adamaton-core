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

// ReputationVerifierMetaData contains all meta data concerning the ReputationVerifier contract.
var ReputationVerifierMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"verificationKeyHash\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"verify\",\"inputs\":[{\"name\":\"proof\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"accumulatorRoot\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"minAuditedPasses\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"maxSeverityBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"contextHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"nullifierHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"ok\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"}]",
}

// ReputationVerifierABI is the input ABI used to generate the binding from.
// Deprecated: Use ReputationVerifierMetaData.ABI instead.
var ReputationVerifierABI = ReputationVerifierMetaData.ABI

// ReputationVerifier is an auto generated Go binding around an Ethereum contract.
type ReputationVerifier struct {
	ReputationVerifierCaller     // Read-only binding to the contract
	ReputationVerifierTransactor // Write-only binding to the contract
	ReputationVerifierFilterer   // Log filterer for contract events
}

// ReputationVerifierCaller is an auto generated read-only Go binding around an Ethereum contract.
type ReputationVerifierCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ReputationVerifierTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ReputationVerifierTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ReputationVerifierFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ReputationVerifierFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ReputationVerifierSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ReputationVerifierSession struct {
	Contract     *ReputationVerifier // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// ReputationVerifierCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ReputationVerifierCallerSession struct {
	Contract *ReputationVerifierCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// ReputationVerifierTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ReputationVerifierTransactorSession struct {
	Contract     *ReputationVerifierTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// ReputationVerifierRaw is an auto generated low-level Go binding around an Ethereum contract.
type ReputationVerifierRaw struct {
	Contract *ReputationVerifier // Generic contract binding to access the raw methods on
}

// ReputationVerifierCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ReputationVerifierCallerRaw struct {
	Contract *ReputationVerifierCaller // Generic read-only contract binding to access the raw methods on
}

// ReputationVerifierTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ReputationVerifierTransactorRaw struct {
	Contract *ReputationVerifierTransactor // Generic write-only contract binding to access the raw methods on
}

// NewReputationVerifier creates a new instance of ReputationVerifier, bound to a specific deployed contract.
func NewReputationVerifier(address common.Address, backend bind.ContractBackend) (*ReputationVerifier, error) {
	contract, err := bindReputationVerifier(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ReputationVerifier{ReputationVerifierCaller: ReputationVerifierCaller{contract: contract}, ReputationVerifierTransactor: ReputationVerifierTransactor{contract: contract}, ReputationVerifierFilterer: ReputationVerifierFilterer{contract: contract}}, nil
}

// NewReputationVerifierCaller creates a new read-only instance of ReputationVerifier, bound to a specific deployed contract.
func NewReputationVerifierCaller(address common.Address, caller bind.ContractCaller) (*ReputationVerifierCaller, error) {
	contract, err := bindReputationVerifier(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ReputationVerifierCaller{contract: contract}, nil
}

// NewReputationVerifierTransactor creates a new write-only instance of ReputationVerifier, bound to a specific deployed contract.
func NewReputationVerifierTransactor(address common.Address, transactor bind.ContractTransactor) (*ReputationVerifierTransactor, error) {
	contract, err := bindReputationVerifier(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ReputationVerifierTransactor{contract: contract}, nil
}

// NewReputationVerifierFilterer creates a new log filterer instance of ReputationVerifier, bound to a specific deployed contract.
func NewReputationVerifierFilterer(address common.Address, filterer bind.ContractFilterer) (*ReputationVerifierFilterer, error) {
	contract, err := bindReputationVerifier(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ReputationVerifierFilterer{contract: contract}, nil
}

// bindReputationVerifier binds a generic wrapper to an already deployed contract.
func bindReputationVerifier(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ReputationVerifierMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ReputationVerifier *ReputationVerifierRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ReputationVerifier.Contract.ReputationVerifierCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ReputationVerifier *ReputationVerifierRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ReputationVerifier.Contract.ReputationVerifierTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ReputationVerifier *ReputationVerifierRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ReputationVerifier.Contract.ReputationVerifierTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ReputationVerifier *ReputationVerifierCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ReputationVerifier.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ReputationVerifier *ReputationVerifierTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ReputationVerifier.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ReputationVerifier *ReputationVerifierTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ReputationVerifier.Contract.contract.Transact(opts, method, params...)
}

// VerificationKeyHash is a free data retrieval call binding the contract method 0x9e8945d2.
//
// Solidity: function verificationKeyHash() view returns(bytes32)
func (_ReputationVerifier *ReputationVerifierCaller) VerificationKeyHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ReputationVerifier.contract.Call(opts, &out, "verificationKeyHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// VerificationKeyHash is a free data retrieval call binding the contract method 0x9e8945d2.
//
// Solidity: function verificationKeyHash() view returns(bytes32)
func (_ReputationVerifier *ReputationVerifierSession) VerificationKeyHash() ([32]byte, error) {
	return _ReputationVerifier.Contract.VerificationKeyHash(&_ReputationVerifier.CallOpts)
}

// VerificationKeyHash is a free data retrieval call binding the contract method 0x9e8945d2.
//
// Solidity: function verificationKeyHash() view returns(bytes32)
func (_ReputationVerifier *ReputationVerifierCallerSession) VerificationKeyHash() ([32]byte, error) {
	return _ReputationVerifier.Contract.VerificationKeyHash(&_ReputationVerifier.CallOpts)
}

// Verify is a free data retrieval call binding the contract method 0xc30724ad.
//
// Solidity: function verify(bytes proof, bytes32 accumulatorRoot, uint8 minAuditedPasses, uint16 maxSeverityBps, bytes32 contextHash, bytes32 nullifierHash) view returns(bool ok)
func (_ReputationVerifier *ReputationVerifierCaller) Verify(opts *bind.CallOpts, proof []byte, accumulatorRoot [32]byte, minAuditedPasses uint8, maxSeverityBps uint16, contextHash [32]byte, nullifierHash [32]byte) (bool, error) {
	var out []interface{}
	err := _ReputationVerifier.contract.Call(opts, &out, "verify", proof, accumulatorRoot, minAuditedPasses, maxSeverityBps, contextHash, nullifierHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Verify is a free data retrieval call binding the contract method 0xc30724ad.
//
// Solidity: function verify(bytes proof, bytes32 accumulatorRoot, uint8 minAuditedPasses, uint16 maxSeverityBps, bytes32 contextHash, bytes32 nullifierHash) view returns(bool ok)
func (_ReputationVerifier *ReputationVerifierSession) Verify(proof []byte, accumulatorRoot [32]byte, minAuditedPasses uint8, maxSeverityBps uint16, contextHash [32]byte, nullifierHash [32]byte) (bool, error) {
	return _ReputationVerifier.Contract.Verify(&_ReputationVerifier.CallOpts, proof, accumulatorRoot, minAuditedPasses, maxSeverityBps, contextHash, nullifierHash)
}

// Verify is a free data retrieval call binding the contract method 0xc30724ad.
//
// Solidity: function verify(bytes proof, bytes32 accumulatorRoot, uint8 minAuditedPasses, uint16 maxSeverityBps, bytes32 contextHash, bytes32 nullifierHash) view returns(bool ok)
func (_ReputationVerifier *ReputationVerifierCallerSession) Verify(proof []byte, accumulatorRoot [32]byte, minAuditedPasses uint8, maxSeverityBps uint16, contextHash [32]byte, nullifierHash [32]byte) (bool, error) {
	return _ReputationVerifier.Contract.Verify(&_ReputationVerifier.CallOpts, proof, accumulatorRoot, minAuditedPasses, maxSeverityBps, contextHash, nullifierHash)
}
