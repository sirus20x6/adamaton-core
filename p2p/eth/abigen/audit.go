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

// AuditMetaData contains all meta data concerning the Audit contract.
var AuditMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"ACC_TREE_DEPTH\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DISPUTE_WINDOW\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADER_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADE_INTERFACE_VERSION\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"VERIFIER_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accFilledSubtrees\",\"inputs\":[{\"name\":\"level\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accNextLeafIndex\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accPoseidonT3\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIPoseidonT3\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accPoseidonT5\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIPoseidonT5\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accRoot\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accZeros\",\"inputs\":[{\"name\":\"level\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accumulatorRoot\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"challengeOutcome\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"challenged\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"defaultPoolTaxBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"federation\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"finalize\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"finalized\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"safe\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"ledger_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"federation_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"quorum\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"initializeAccumulator\",\"inputs\":[{\"name\":\"registry_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"poseidonT3_\",\"type\":\"address\",\"internalType\":\"contractIPoseidonT3\"},{\"name\":\"poseidonT5_\",\"type\":\"address\",\"internalType\":\"contractIPoseidonT5\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"ledger\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"outcomes\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"similarityBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"pass\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"severityBps\",\"type\":\"int16\",\"internalType\":\"int16\"},{\"name\":\"postedAt\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"finalizesAt\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"leafHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"postOutcome\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"similarityBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"pass\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"severityBps\",\"type\":\"int16\",\"internalType\":\"int16\"},{\"name\":\"verifiers\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"sigs\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"proxiableUUID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"callerConfirmation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"updateFederation\",\"inputs\":[{\"name\":\"newFed\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updateLedger\",\"inputs\":[{\"name\":\"newLedger\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updateVerifierQuorum\",\"inputs\":[{\"name\":\"newQuorum\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeToAndCall\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"verifierQuorum\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"AccumulatorInitialized\",\"inputs\":[{\"name\":\"registry\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"poseidonT3\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"poseidonT5\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"initialRoot\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"AccumulatorLeafAppended\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"leaf\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"newRoot\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FederationUpdated\",\"inputs\":[{\"name\":\"oldFed\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newFed\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"LedgerUpdated\",\"inputs\":[{\"name\":\"oldLedger\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newLedger\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OutcomeChallenged\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"challenger\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OutcomeFinalized\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OutcomeFinalizedChallenged\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OutcomePosted\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"pass\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"similarityBps\",\"type\":\"uint16\",\"indexed\":false,\"internalType\":\"uint16\"},{\"name\":\"leafHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Upgraded\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VerifierQuorumUpdated\",\"inputs\":[{\"name\":\"oldQuorum\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"},{\"name\":\"newQuorum\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AccessControlBadConfirmation\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AccessControlUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"neededRole\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"AccumulatorFull\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AddressEmptyCode\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"AlreadyFinalized\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"AlreadyPosted\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"ArrayLengthMismatch\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"BelowQuorum\",\"inputs\":[{\"name\":\"supplied\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"DuplicateVerifier\",\"inputs\":[{\"name\":\"verifier\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ECDSAInvalidSignature\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ECDSAInvalidSignatureLength\",\"inputs\":[{\"name\":\"length\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ECDSAInvalidSignatureS\",\"inputs\":[{\"name\":\"s\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"ERC1967InvalidImplementation\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC1967NonPayable\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"FailedCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SeverityOutOfRange\",\"inputs\":[{\"name\":\"supplied\",\"type\":\"int16\",\"internalType\":\"int16\"}]},{\"type\":\"error\",\"name\":\"SignerMismatch\",\"inputs\":[{\"name\":\"expected\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recovered\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"SimilarityOutOfRange\",\"inputs\":[{\"name\":\"supplied\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]},{\"type\":\"error\",\"name\":\"UUPSUnauthorizedCallContext\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UUPSUnsupportedProxiableUUID\",\"inputs\":[{\"name\":\"slot\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"UnknownJob\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"VerifierMissingRole\",\"inputs\":[{\"name\":\"verifier\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"WindowClosed\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"WindowOpen\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"ZeroAddress\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroQuorum\",\"inputs\":[]}]",
}

// AuditABI is the input ABI used to generate the binding from.
// Deprecated: Use AuditMetaData.ABI instead.
var AuditABI = AuditMetaData.ABI

// Audit is an auto generated Go binding around an Ethereum contract.
type Audit struct {
	AuditCaller     // Read-only binding to the contract
	AuditTransactor // Write-only binding to the contract
	AuditFilterer   // Log filterer for contract events
}

// AuditCaller is an auto generated read-only Go binding around an Ethereum contract.
type AuditCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AuditTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AuditTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AuditFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AuditFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AuditSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AuditSession struct {
	Contract     *Audit            // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AuditCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AuditCallerSession struct {
	Contract *AuditCaller  // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// AuditTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AuditTransactorSession struct {
	Contract     *AuditTransactor  // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AuditRaw is an auto generated low-level Go binding around an Ethereum contract.
type AuditRaw struct {
	Contract *Audit // Generic contract binding to access the raw methods on
}

// AuditCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AuditCallerRaw struct {
	Contract *AuditCaller // Generic read-only contract binding to access the raw methods on
}

// AuditTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AuditTransactorRaw struct {
	Contract *AuditTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAudit creates a new instance of Audit, bound to a specific deployed contract.
func NewAudit(address common.Address, backend bind.ContractBackend) (*Audit, error) {
	contract, err := bindAudit(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Audit{AuditCaller: AuditCaller{contract: contract}, AuditTransactor: AuditTransactor{contract: contract}, AuditFilterer: AuditFilterer{contract: contract}}, nil
}

// NewAuditCaller creates a new read-only instance of Audit, bound to a specific deployed contract.
func NewAuditCaller(address common.Address, caller bind.ContractCaller) (*AuditCaller, error) {
	contract, err := bindAudit(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AuditCaller{contract: contract}, nil
}

// NewAuditTransactor creates a new write-only instance of Audit, bound to a specific deployed contract.
func NewAuditTransactor(address common.Address, transactor bind.ContractTransactor) (*AuditTransactor, error) {
	contract, err := bindAudit(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AuditTransactor{contract: contract}, nil
}

// NewAuditFilterer creates a new log filterer instance of Audit, bound to a specific deployed contract.
func NewAuditFilterer(address common.Address, filterer bind.ContractFilterer) (*AuditFilterer, error) {
	contract, err := bindAudit(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AuditFilterer{contract: contract}, nil
}

// bindAudit binds a generic wrapper to an already deployed contract.
func bindAudit(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AuditMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Audit *AuditRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Audit.Contract.AuditCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Audit *AuditRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Audit.Contract.AuditTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Audit *AuditRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Audit.Contract.AuditTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Audit *AuditCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Audit.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Audit *AuditTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Audit.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Audit *AuditTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Audit.Contract.contract.Transact(opts, method, params...)
}

// ACCTREEDEPTH is a free data retrieval call binding the contract method 0x6fca263f.
//
// Solidity: function ACC_TREE_DEPTH() view returns(uint256)
func (_Audit *AuditCaller) ACCTREEDEPTH(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "ACC_TREE_DEPTH")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ACCTREEDEPTH is a free data retrieval call binding the contract method 0x6fca263f.
//
// Solidity: function ACC_TREE_DEPTH() view returns(uint256)
func (_Audit *AuditSession) ACCTREEDEPTH() (*big.Int, error) {
	return _Audit.Contract.ACCTREEDEPTH(&_Audit.CallOpts)
}

// ACCTREEDEPTH is a free data retrieval call binding the contract method 0x6fca263f.
//
// Solidity: function ACC_TREE_DEPTH() view returns(uint256)
func (_Audit *AuditCallerSession) ACCTREEDEPTH() (*big.Int, error) {
	return _Audit.Contract.ACCTREEDEPTH(&_Audit.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Audit *AuditCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Audit *AuditSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Audit.Contract.DEFAULTADMINROLE(&_Audit.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Audit *AuditCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Audit.Contract.DEFAULTADMINROLE(&_Audit.CallOpts)
}

// DISPUTEWINDOW is a free data retrieval call binding the contract method 0xf585dc57.
//
// Solidity: function DISPUTE_WINDOW() view returns(uint64)
func (_Audit *AuditCaller) DISPUTEWINDOW(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "DISPUTE_WINDOW")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// DISPUTEWINDOW is a free data retrieval call binding the contract method 0xf585dc57.
//
// Solidity: function DISPUTE_WINDOW() view returns(uint64)
func (_Audit *AuditSession) DISPUTEWINDOW() (uint64, error) {
	return _Audit.Contract.DISPUTEWINDOW(&_Audit.CallOpts)
}

// DISPUTEWINDOW is a free data retrieval call binding the contract method 0xf585dc57.
//
// Solidity: function DISPUTE_WINDOW() view returns(uint64)
func (_Audit *AuditCallerSession) DISPUTEWINDOW() (uint64, error) {
	return _Audit.Contract.DISPUTEWINDOW(&_Audit.CallOpts)
}

// UPGRADERROLE is a free data retrieval call binding the contract method 0xf72c0d8b.
//
// Solidity: function UPGRADER_ROLE() view returns(bytes32)
func (_Audit *AuditCaller) UPGRADERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "UPGRADER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// UPGRADERROLE is a free data retrieval call binding the contract method 0xf72c0d8b.
//
// Solidity: function UPGRADER_ROLE() view returns(bytes32)
func (_Audit *AuditSession) UPGRADERROLE() ([32]byte, error) {
	return _Audit.Contract.UPGRADERROLE(&_Audit.CallOpts)
}

// UPGRADERROLE is a free data retrieval call binding the contract method 0xf72c0d8b.
//
// Solidity: function UPGRADER_ROLE() view returns(bytes32)
func (_Audit *AuditCallerSession) UPGRADERROLE() ([32]byte, error) {
	return _Audit.Contract.UPGRADERROLE(&_Audit.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Audit *AuditCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Audit *AuditSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _Audit.Contract.UPGRADEINTERFACEVERSION(&_Audit.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Audit *AuditCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _Audit.Contract.UPGRADEINTERFACEVERSION(&_Audit.CallOpts)
}

// VERIFIERROLE is a free data retrieval call binding the contract method 0xe7705db6.
//
// Solidity: function VERIFIER_ROLE() view returns(bytes32)
func (_Audit *AuditCaller) VERIFIERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "VERIFIER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// VERIFIERROLE is a free data retrieval call binding the contract method 0xe7705db6.
//
// Solidity: function VERIFIER_ROLE() view returns(bytes32)
func (_Audit *AuditSession) VERIFIERROLE() ([32]byte, error) {
	return _Audit.Contract.VERIFIERROLE(&_Audit.CallOpts)
}

// VERIFIERROLE is a free data retrieval call binding the contract method 0xe7705db6.
//
// Solidity: function VERIFIER_ROLE() view returns(bytes32)
func (_Audit *AuditCallerSession) VERIFIERROLE() ([32]byte, error) {
	return _Audit.Contract.VERIFIERROLE(&_Audit.CallOpts)
}

// AccFilledSubtrees is a free data retrieval call binding the contract method 0x0486c7cd.
//
// Solidity: function accFilledSubtrees(uint256 level) view returns(uint256)
func (_Audit *AuditCaller) AccFilledSubtrees(opts *bind.CallOpts, level *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "accFilledSubtrees", level)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccFilledSubtrees is a free data retrieval call binding the contract method 0x0486c7cd.
//
// Solidity: function accFilledSubtrees(uint256 level) view returns(uint256)
func (_Audit *AuditSession) AccFilledSubtrees(level *big.Int) (*big.Int, error) {
	return _Audit.Contract.AccFilledSubtrees(&_Audit.CallOpts, level)
}

// AccFilledSubtrees is a free data retrieval call binding the contract method 0x0486c7cd.
//
// Solidity: function accFilledSubtrees(uint256 level) view returns(uint256)
func (_Audit *AuditCallerSession) AccFilledSubtrees(level *big.Int) (*big.Int, error) {
	return _Audit.Contract.AccFilledSubtrees(&_Audit.CallOpts, level)
}

// AccNextLeafIndex is a free data retrieval call binding the contract method 0x33d37c75.
//
// Solidity: function accNextLeafIndex() view returns(uint256)
func (_Audit *AuditCaller) AccNextLeafIndex(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "accNextLeafIndex")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccNextLeafIndex is a free data retrieval call binding the contract method 0x33d37c75.
//
// Solidity: function accNextLeafIndex() view returns(uint256)
func (_Audit *AuditSession) AccNextLeafIndex() (*big.Int, error) {
	return _Audit.Contract.AccNextLeafIndex(&_Audit.CallOpts)
}

// AccNextLeafIndex is a free data retrieval call binding the contract method 0x33d37c75.
//
// Solidity: function accNextLeafIndex() view returns(uint256)
func (_Audit *AuditCallerSession) AccNextLeafIndex() (*big.Int, error) {
	return _Audit.Contract.AccNextLeafIndex(&_Audit.CallOpts)
}

// AccPoseidonT3 is a free data retrieval call binding the contract method 0xe2eafbf8.
//
// Solidity: function accPoseidonT3() view returns(address)
func (_Audit *AuditCaller) AccPoseidonT3(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "accPoseidonT3")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AccPoseidonT3 is a free data retrieval call binding the contract method 0xe2eafbf8.
//
// Solidity: function accPoseidonT3() view returns(address)
func (_Audit *AuditSession) AccPoseidonT3() (common.Address, error) {
	return _Audit.Contract.AccPoseidonT3(&_Audit.CallOpts)
}

// AccPoseidonT3 is a free data retrieval call binding the contract method 0xe2eafbf8.
//
// Solidity: function accPoseidonT3() view returns(address)
func (_Audit *AuditCallerSession) AccPoseidonT3() (common.Address, error) {
	return _Audit.Contract.AccPoseidonT3(&_Audit.CallOpts)
}

// AccPoseidonT5 is a free data retrieval call binding the contract method 0xadcaf110.
//
// Solidity: function accPoseidonT5() view returns(address)
func (_Audit *AuditCaller) AccPoseidonT5(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "accPoseidonT5")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AccPoseidonT5 is a free data retrieval call binding the contract method 0xadcaf110.
//
// Solidity: function accPoseidonT5() view returns(address)
func (_Audit *AuditSession) AccPoseidonT5() (common.Address, error) {
	return _Audit.Contract.AccPoseidonT5(&_Audit.CallOpts)
}

// AccPoseidonT5 is a free data retrieval call binding the contract method 0xadcaf110.
//
// Solidity: function accPoseidonT5() view returns(address)
func (_Audit *AuditCallerSession) AccPoseidonT5() (common.Address, error) {
	return _Audit.Contract.AccPoseidonT5(&_Audit.CallOpts)
}

// AccRoot is a free data retrieval call binding the contract method 0x49722391.
//
// Solidity: function accRoot() view returns(uint256)
func (_Audit *AuditCaller) AccRoot(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "accRoot")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccRoot is a free data retrieval call binding the contract method 0x49722391.
//
// Solidity: function accRoot() view returns(uint256)
func (_Audit *AuditSession) AccRoot() (*big.Int, error) {
	return _Audit.Contract.AccRoot(&_Audit.CallOpts)
}

// AccRoot is a free data retrieval call binding the contract method 0x49722391.
//
// Solidity: function accRoot() view returns(uint256)
func (_Audit *AuditCallerSession) AccRoot() (*big.Int, error) {
	return _Audit.Contract.AccRoot(&_Audit.CallOpts)
}

// AccZeros is a free data retrieval call binding the contract method 0x234bc6a1.
//
// Solidity: function accZeros(uint256 level) view returns(uint256)
func (_Audit *AuditCaller) AccZeros(opts *bind.CallOpts, level *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "accZeros", level)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccZeros is a free data retrieval call binding the contract method 0x234bc6a1.
//
// Solidity: function accZeros(uint256 level) view returns(uint256)
func (_Audit *AuditSession) AccZeros(level *big.Int) (*big.Int, error) {
	return _Audit.Contract.AccZeros(&_Audit.CallOpts, level)
}

// AccZeros is a free data retrieval call binding the contract method 0x234bc6a1.
//
// Solidity: function accZeros(uint256 level) view returns(uint256)
func (_Audit *AuditCallerSession) AccZeros(level *big.Int) (*big.Int, error) {
	return _Audit.Contract.AccZeros(&_Audit.CallOpts, level)
}

// AccumulatorRoot is a free data retrieval call binding the contract method 0x0b0f42a6.
//
// Solidity: function accumulatorRoot() view returns(bytes32)
func (_Audit *AuditCaller) AccumulatorRoot(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "accumulatorRoot")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// AccumulatorRoot is a free data retrieval call binding the contract method 0x0b0f42a6.
//
// Solidity: function accumulatorRoot() view returns(bytes32)
func (_Audit *AuditSession) AccumulatorRoot() ([32]byte, error) {
	return _Audit.Contract.AccumulatorRoot(&_Audit.CallOpts)
}

// AccumulatorRoot is a free data retrieval call binding the contract method 0x0b0f42a6.
//
// Solidity: function accumulatorRoot() view returns(bytes32)
func (_Audit *AuditCallerSession) AccumulatorRoot() ([32]byte, error) {
	return _Audit.Contract.AccumulatorRoot(&_Audit.CallOpts)
}

// Challenged is a free data retrieval call binding the contract method 0x2af6f399.
//
// Solidity: function challenged(bytes32 ) view returns(bool)
func (_Audit *AuditCaller) Challenged(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "challenged", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Challenged is a free data retrieval call binding the contract method 0x2af6f399.
//
// Solidity: function challenged(bytes32 ) view returns(bool)
func (_Audit *AuditSession) Challenged(arg0 [32]byte) (bool, error) {
	return _Audit.Contract.Challenged(&_Audit.CallOpts, arg0)
}

// Challenged is a free data retrieval call binding the contract method 0x2af6f399.
//
// Solidity: function challenged(bytes32 ) view returns(bool)
func (_Audit *AuditCallerSession) Challenged(arg0 [32]byte) (bool, error) {
	return _Audit.Contract.Challenged(&_Audit.CallOpts, arg0)
}

// DefaultPoolTaxBps is a free data retrieval call binding the contract method 0xd5b3e9e9.
//
// Solidity: function defaultPoolTaxBps() view returns(uint16)
func (_Audit *AuditCaller) DefaultPoolTaxBps(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "defaultPoolTaxBps")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// DefaultPoolTaxBps is a free data retrieval call binding the contract method 0xd5b3e9e9.
//
// Solidity: function defaultPoolTaxBps() view returns(uint16)
func (_Audit *AuditSession) DefaultPoolTaxBps() (uint16, error) {
	return _Audit.Contract.DefaultPoolTaxBps(&_Audit.CallOpts)
}

// DefaultPoolTaxBps is a free data retrieval call binding the contract method 0xd5b3e9e9.
//
// Solidity: function defaultPoolTaxBps() view returns(uint16)
func (_Audit *AuditCallerSession) DefaultPoolTaxBps() (uint16, error) {
	return _Audit.Contract.DefaultPoolTaxBps(&_Audit.CallOpts)
}

// Federation is a free data retrieval call binding the contract method 0x66c86119.
//
// Solidity: function federation() view returns(address)
func (_Audit *AuditCaller) Federation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "federation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Federation is a free data retrieval call binding the contract method 0x66c86119.
//
// Solidity: function federation() view returns(address)
func (_Audit *AuditSession) Federation() (common.Address, error) {
	return _Audit.Contract.Federation(&_Audit.CallOpts)
}

// Federation is a free data retrieval call binding the contract method 0x66c86119.
//
// Solidity: function federation() view returns(address)
func (_Audit *AuditCallerSession) Federation() (common.Address, error) {
	return _Audit.Contract.Federation(&_Audit.CallOpts)
}

// Finalized is a free data retrieval call binding the contract method 0x0abea268.
//
// Solidity: function finalized(bytes32 ) view returns(bool)
func (_Audit *AuditCaller) Finalized(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "finalized", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Finalized is a free data retrieval call binding the contract method 0x0abea268.
//
// Solidity: function finalized(bytes32 ) view returns(bool)
func (_Audit *AuditSession) Finalized(arg0 [32]byte) (bool, error) {
	return _Audit.Contract.Finalized(&_Audit.CallOpts, arg0)
}

// Finalized is a free data retrieval call binding the contract method 0x0abea268.
//
// Solidity: function finalized(bytes32 ) view returns(bool)
func (_Audit *AuditCallerSession) Finalized(arg0 [32]byte) (bool, error) {
	return _Audit.Contract.Finalized(&_Audit.CallOpts, arg0)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Audit *AuditCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Audit *AuditSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Audit.Contract.GetRoleAdmin(&_Audit.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Audit *AuditCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Audit.Contract.GetRoleAdmin(&_Audit.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Audit *AuditCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Audit *AuditSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Audit.Contract.HasRole(&_Audit.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Audit *AuditCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Audit.Contract.HasRole(&_Audit.CallOpts, role, account)
}

// Ledger is a free data retrieval call binding the contract method 0x56397c35.
//
// Solidity: function ledger() view returns(address)
func (_Audit *AuditCaller) Ledger(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "ledger")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Ledger is a free data retrieval call binding the contract method 0x56397c35.
//
// Solidity: function ledger() view returns(address)
func (_Audit *AuditSession) Ledger() (common.Address, error) {
	return _Audit.Contract.Ledger(&_Audit.CallOpts)
}

// Ledger is a free data retrieval call binding the contract method 0x56397c35.
//
// Solidity: function ledger() view returns(address)
func (_Audit *AuditCallerSession) Ledger() (common.Address, error) {
	return _Audit.Contract.Ledger(&_Audit.CallOpts)
}

// Outcomes is a free data retrieval call binding the contract method 0xd4356e72.
//
// Solidity: function outcomes(bytes32 ) view returns(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, uint64 postedAt, uint64 finalizesAt, bytes32 leafHash)
func (_Audit *AuditCaller) Outcomes(opts *bind.CallOpts, arg0 [32]byte) (struct {
	JobId         [32]byte
	Worker        common.Address
	SimilarityBps uint16
	Pass          bool
	SeverityBps   int16
	PostedAt      uint64
	FinalizesAt   uint64
	LeafHash      [32]byte
}, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "outcomes", arg0)

	outstruct := new(struct {
		JobId         [32]byte
		Worker        common.Address
		SimilarityBps uint16
		Pass          bool
		SeverityBps   int16
		PostedAt      uint64
		FinalizesAt   uint64
		LeafHash      [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.JobId = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.Worker = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.SimilarityBps = *abi.ConvertType(out[2], new(uint16)).(*uint16)
	outstruct.Pass = *abi.ConvertType(out[3], new(bool)).(*bool)
	outstruct.SeverityBps = *abi.ConvertType(out[4], new(int16)).(*int16)
	outstruct.PostedAt = *abi.ConvertType(out[5], new(uint64)).(*uint64)
	outstruct.FinalizesAt = *abi.ConvertType(out[6], new(uint64)).(*uint64)
	outstruct.LeafHash = *abi.ConvertType(out[7], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// Outcomes is a free data retrieval call binding the contract method 0xd4356e72.
//
// Solidity: function outcomes(bytes32 ) view returns(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, uint64 postedAt, uint64 finalizesAt, bytes32 leafHash)
func (_Audit *AuditSession) Outcomes(arg0 [32]byte) (struct {
	JobId         [32]byte
	Worker        common.Address
	SimilarityBps uint16
	Pass          bool
	SeverityBps   int16
	PostedAt      uint64
	FinalizesAt   uint64
	LeafHash      [32]byte
}, error) {
	return _Audit.Contract.Outcomes(&_Audit.CallOpts, arg0)
}

// Outcomes is a free data retrieval call binding the contract method 0xd4356e72.
//
// Solidity: function outcomes(bytes32 ) view returns(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, uint64 postedAt, uint64 finalizesAt, bytes32 leafHash)
func (_Audit *AuditCallerSession) Outcomes(arg0 [32]byte) (struct {
	JobId         [32]byte
	Worker        common.Address
	SimilarityBps uint16
	Pass          bool
	SeverityBps   int16
	PostedAt      uint64
	FinalizesAt   uint64
	LeafHash      [32]byte
}, error) {
	return _Audit.Contract.Outcomes(&_Audit.CallOpts, arg0)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Audit *AuditCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Audit *AuditSession) ProxiableUUID() ([32]byte, error) {
	return _Audit.Contract.ProxiableUUID(&_Audit.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Audit *AuditCallerSession) ProxiableUUID() ([32]byte, error) {
	return _Audit.Contract.ProxiableUUID(&_Audit.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Audit *AuditCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Audit *AuditSession) Registry() (common.Address, error) {
	return _Audit.Contract.Registry(&_Audit.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Audit *AuditCallerSession) Registry() (common.Address, error) {
	return _Audit.Contract.Registry(&_Audit.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Audit *AuditCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Audit *AuditSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Audit.Contract.SupportsInterface(&_Audit.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Audit *AuditCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Audit.Contract.SupportsInterface(&_Audit.CallOpts, interfaceId)
}

// VerifierQuorum is a free data retrieval call binding the contract method 0x1214412e.
//
// Solidity: function verifierQuorum() view returns(uint8)
func (_Audit *AuditCaller) VerifierQuorum(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "verifierQuorum")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// VerifierQuorum is a free data retrieval call binding the contract method 0x1214412e.
//
// Solidity: function verifierQuorum() view returns(uint8)
func (_Audit *AuditSession) VerifierQuorum() (uint8, error) {
	return _Audit.Contract.VerifierQuorum(&_Audit.CallOpts)
}

// VerifierQuorum is a free data retrieval call binding the contract method 0x1214412e.
//
// Solidity: function verifierQuorum() view returns(uint8)
func (_Audit *AuditCallerSession) VerifierQuorum() (uint8, error) {
	return _Audit.Contract.VerifierQuorum(&_Audit.CallOpts)
}

// ChallengeOutcome is a paid mutator transaction binding the contract method 0x795df0ee.
//
// Solidity: function challengeOutcome(bytes32 jobId, bytes ) returns()
func (_Audit *AuditTransactor) ChallengeOutcome(opts *bind.TransactOpts, jobId [32]byte, arg1 []byte) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "challengeOutcome", jobId, arg1)
}

// ChallengeOutcome is a paid mutator transaction binding the contract method 0x795df0ee.
//
// Solidity: function challengeOutcome(bytes32 jobId, bytes ) returns()
func (_Audit *AuditSession) ChallengeOutcome(jobId [32]byte, arg1 []byte) (*types.Transaction, error) {
	return _Audit.Contract.ChallengeOutcome(&_Audit.TransactOpts, jobId, arg1)
}

// ChallengeOutcome is a paid mutator transaction binding the contract method 0x795df0ee.
//
// Solidity: function challengeOutcome(bytes32 jobId, bytes ) returns()
func (_Audit *AuditTransactorSession) ChallengeOutcome(jobId [32]byte, arg1 []byte) (*types.Transaction, error) {
	return _Audit.Contract.ChallengeOutcome(&_Audit.TransactOpts, jobId, arg1)
}

// Finalize is a paid mutator transaction binding the contract method 0x92584d80.
//
// Solidity: function finalize(bytes32 jobId) returns()
func (_Audit *AuditTransactor) Finalize(opts *bind.TransactOpts, jobId [32]byte) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "finalize", jobId)
}

// Finalize is a paid mutator transaction binding the contract method 0x92584d80.
//
// Solidity: function finalize(bytes32 jobId) returns()
func (_Audit *AuditSession) Finalize(jobId [32]byte) (*types.Transaction, error) {
	return _Audit.Contract.Finalize(&_Audit.TransactOpts, jobId)
}

// Finalize is a paid mutator transaction binding the contract method 0x92584d80.
//
// Solidity: function finalize(bytes32 jobId) returns()
func (_Audit *AuditTransactorSession) Finalize(jobId [32]byte) (*types.Transaction, error) {
	return _Audit.Contract.Finalize(&_Audit.TransactOpts, jobId)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Audit *AuditTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Audit *AuditSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Audit.Contract.GrantRole(&_Audit.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Audit *AuditTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Audit.Contract.GrantRole(&_Audit.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0x3073cecf.
//
// Solidity: function initialize(address safe, address ledger_, address federation_, uint8 quorum) returns()
func (_Audit *AuditTransactor) Initialize(opts *bind.TransactOpts, safe common.Address, ledger_ common.Address, federation_ common.Address, quorum uint8) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "initialize", safe, ledger_, federation_, quorum)
}

// Initialize is a paid mutator transaction binding the contract method 0x3073cecf.
//
// Solidity: function initialize(address safe, address ledger_, address federation_, uint8 quorum) returns()
func (_Audit *AuditSession) Initialize(safe common.Address, ledger_ common.Address, federation_ common.Address, quorum uint8) (*types.Transaction, error) {
	return _Audit.Contract.Initialize(&_Audit.TransactOpts, safe, ledger_, federation_, quorum)
}

// Initialize is a paid mutator transaction binding the contract method 0x3073cecf.
//
// Solidity: function initialize(address safe, address ledger_, address federation_, uint8 quorum) returns()
func (_Audit *AuditTransactorSession) Initialize(safe common.Address, ledger_ common.Address, federation_ common.Address, quorum uint8) (*types.Transaction, error) {
	return _Audit.Contract.Initialize(&_Audit.TransactOpts, safe, ledger_, federation_, quorum)
}

// InitializeAccumulator is a paid mutator transaction binding the contract method 0xe24b66eb.
//
// Solidity: function initializeAccumulator(address registry_, address poseidonT3_, address poseidonT5_) returns()
func (_Audit *AuditTransactor) InitializeAccumulator(opts *bind.TransactOpts, registry_ common.Address, poseidonT3_ common.Address, poseidonT5_ common.Address) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "initializeAccumulator", registry_, poseidonT3_, poseidonT5_)
}

// InitializeAccumulator is a paid mutator transaction binding the contract method 0xe24b66eb.
//
// Solidity: function initializeAccumulator(address registry_, address poseidonT3_, address poseidonT5_) returns()
func (_Audit *AuditSession) InitializeAccumulator(registry_ common.Address, poseidonT3_ common.Address, poseidonT5_ common.Address) (*types.Transaction, error) {
	return _Audit.Contract.InitializeAccumulator(&_Audit.TransactOpts, registry_, poseidonT3_, poseidonT5_)
}

// InitializeAccumulator is a paid mutator transaction binding the contract method 0xe24b66eb.
//
// Solidity: function initializeAccumulator(address registry_, address poseidonT3_, address poseidonT5_) returns()
func (_Audit *AuditTransactorSession) InitializeAccumulator(registry_ common.Address, poseidonT3_ common.Address, poseidonT5_ common.Address) (*types.Transaction, error) {
	return _Audit.Contract.InitializeAccumulator(&_Audit.TransactOpts, registry_, poseidonT3_, poseidonT5_)
}

// PostOutcome is a paid mutator transaction binding the contract method 0x19be4695.
//
// Solidity: function postOutcome(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, address[] verifiers, bytes[] sigs) returns()
func (_Audit *AuditTransactor) PostOutcome(opts *bind.TransactOpts, jobId [32]byte, worker common.Address, similarityBps uint16, pass bool, severityBps int16, verifiers []common.Address, sigs [][]byte) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "postOutcome", jobId, worker, similarityBps, pass, severityBps, verifiers, sigs)
}

// PostOutcome is a paid mutator transaction binding the contract method 0x19be4695.
//
// Solidity: function postOutcome(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, address[] verifiers, bytes[] sigs) returns()
func (_Audit *AuditSession) PostOutcome(jobId [32]byte, worker common.Address, similarityBps uint16, pass bool, severityBps int16, verifiers []common.Address, sigs [][]byte) (*types.Transaction, error) {
	return _Audit.Contract.PostOutcome(&_Audit.TransactOpts, jobId, worker, similarityBps, pass, severityBps, verifiers, sigs)
}

// PostOutcome is a paid mutator transaction binding the contract method 0x19be4695.
//
// Solidity: function postOutcome(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, address[] verifiers, bytes[] sigs) returns()
func (_Audit *AuditTransactorSession) PostOutcome(jobId [32]byte, worker common.Address, similarityBps uint16, pass bool, severityBps int16, verifiers []common.Address, sigs [][]byte) (*types.Transaction, error) {
	return _Audit.Contract.PostOutcome(&_Audit.TransactOpts, jobId, worker, similarityBps, pass, severityBps, verifiers, sigs)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Audit *AuditTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Audit *AuditSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Audit.Contract.RenounceRole(&_Audit.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Audit *AuditTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Audit.Contract.RenounceRole(&_Audit.TransactOpts, role, callerConfirmation)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Audit *AuditTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Audit *AuditSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Audit.Contract.RevokeRole(&_Audit.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Audit *AuditTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Audit.Contract.RevokeRole(&_Audit.TransactOpts, role, account)
}

// UpdateFederation is a paid mutator transaction binding the contract method 0x8d799cff.
//
// Solidity: function updateFederation(address newFed) returns()
func (_Audit *AuditTransactor) UpdateFederation(opts *bind.TransactOpts, newFed common.Address) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "updateFederation", newFed)
}

// UpdateFederation is a paid mutator transaction binding the contract method 0x8d799cff.
//
// Solidity: function updateFederation(address newFed) returns()
func (_Audit *AuditSession) UpdateFederation(newFed common.Address) (*types.Transaction, error) {
	return _Audit.Contract.UpdateFederation(&_Audit.TransactOpts, newFed)
}

// UpdateFederation is a paid mutator transaction binding the contract method 0x8d799cff.
//
// Solidity: function updateFederation(address newFed) returns()
func (_Audit *AuditTransactorSession) UpdateFederation(newFed common.Address) (*types.Transaction, error) {
	return _Audit.Contract.UpdateFederation(&_Audit.TransactOpts, newFed)
}

// UpdateLedger is a paid mutator transaction binding the contract method 0x082a259e.
//
// Solidity: function updateLedger(address newLedger) returns()
func (_Audit *AuditTransactor) UpdateLedger(opts *bind.TransactOpts, newLedger common.Address) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "updateLedger", newLedger)
}

// UpdateLedger is a paid mutator transaction binding the contract method 0x082a259e.
//
// Solidity: function updateLedger(address newLedger) returns()
func (_Audit *AuditSession) UpdateLedger(newLedger common.Address) (*types.Transaction, error) {
	return _Audit.Contract.UpdateLedger(&_Audit.TransactOpts, newLedger)
}

// UpdateLedger is a paid mutator transaction binding the contract method 0x082a259e.
//
// Solidity: function updateLedger(address newLedger) returns()
func (_Audit *AuditTransactorSession) UpdateLedger(newLedger common.Address) (*types.Transaction, error) {
	return _Audit.Contract.UpdateLedger(&_Audit.TransactOpts, newLedger)
}

// UpdateVerifierQuorum is a paid mutator transaction binding the contract method 0xbd0919fb.
//
// Solidity: function updateVerifierQuorum(uint8 newQuorum) returns()
func (_Audit *AuditTransactor) UpdateVerifierQuorum(opts *bind.TransactOpts, newQuorum uint8) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "updateVerifierQuorum", newQuorum)
}

// UpdateVerifierQuorum is a paid mutator transaction binding the contract method 0xbd0919fb.
//
// Solidity: function updateVerifierQuorum(uint8 newQuorum) returns()
func (_Audit *AuditSession) UpdateVerifierQuorum(newQuorum uint8) (*types.Transaction, error) {
	return _Audit.Contract.UpdateVerifierQuorum(&_Audit.TransactOpts, newQuorum)
}

// UpdateVerifierQuorum is a paid mutator transaction binding the contract method 0xbd0919fb.
//
// Solidity: function updateVerifierQuorum(uint8 newQuorum) returns()
func (_Audit *AuditTransactorSession) UpdateVerifierQuorum(newQuorum uint8) (*types.Transaction, error) {
	return _Audit.Contract.UpdateVerifierQuorum(&_Audit.TransactOpts, newQuorum)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Audit *AuditTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Audit *AuditSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Audit.Contract.UpgradeToAndCall(&_Audit.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Audit *AuditTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Audit.Contract.UpgradeToAndCall(&_Audit.TransactOpts, newImplementation, data)
}

// AuditAccumulatorInitializedIterator is returned from FilterAccumulatorInitialized and is used to iterate over the raw logs and unpacked data for AccumulatorInitialized events raised by the Audit contract.
type AuditAccumulatorInitializedIterator struct {
	Event *AuditAccumulatorInitialized // Event containing the contract specifics and raw log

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
func (it *AuditAccumulatorInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditAccumulatorInitialized)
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
		it.Event = new(AuditAccumulatorInitialized)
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
func (it *AuditAccumulatorInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditAccumulatorInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditAccumulatorInitialized represents a AccumulatorInitialized event raised by the Audit contract.
type AuditAccumulatorInitialized struct {
	Registry    common.Address
	PoseidonT3  common.Address
	PoseidonT5  common.Address
	InitialRoot *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAccumulatorInitialized is a free log retrieval operation binding the contract event 0x5989300c8b7ad592a129466f7336d516245770e211da7227eb8cf25f471b219a.
//
// Solidity: event AccumulatorInitialized(address registry, address poseidonT3, address poseidonT5, uint256 initialRoot)
func (_Audit *AuditFilterer) FilterAccumulatorInitialized(opts *bind.FilterOpts) (*AuditAccumulatorInitializedIterator, error) {

	logs, sub, err := _Audit.contract.FilterLogs(opts, "AccumulatorInitialized")
	if err != nil {
		return nil, err
	}
	return &AuditAccumulatorInitializedIterator{contract: _Audit.contract, event: "AccumulatorInitialized", logs: logs, sub: sub}, nil
}

// WatchAccumulatorInitialized is a free log subscription operation binding the contract event 0x5989300c8b7ad592a129466f7336d516245770e211da7227eb8cf25f471b219a.
//
// Solidity: event AccumulatorInitialized(address registry, address poseidonT3, address poseidonT5, uint256 initialRoot)
func (_Audit *AuditFilterer) WatchAccumulatorInitialized(opts *bind.WatchOpts, sink chan<- *AuditAccumulatorInitialized) (event.Subscription, error) {

	logs, sub, err := _Audit.contract.WatchLogs(opts, "AccumulatorInitialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditAccumulatorInitialized)
				if err := _Audit.contract.UnpackLog(event, "AccumulatorInitialized", log); err != nil {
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

// ParseAccumulatorInitialized is a log parse operation binding the contract event 0x5989300c8b7ad592a129466f7336d516245770e211da7227eb8cf25f471b219a.
//
// Solidity: event AccumulatorInitialized(address registry, address poseidonT3, address poseidonT5, uint256 initialRoot)
func (_Audit *AuditFilterer) ParseAccumulatorInitialized(log types.Log) (*AuditAccumulatorInitialized, error) {
	event := new(AuditAccumulatorInitialized)
	if err := _Audit.contract.UnpackLog(event, "AccumulatorInitialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditAccumulatorLeafAppendedIterator is returned from FilterAccumulatorLeafAppended and is used to iterate over the raw logs and unpacked data for AccumulatorLeafAppended events raised by the Audit contract.
type AuditAccumulatorLeafAppendedIterator struct {
	Event *AuditAccumulatorLeafAppended // Event containing the contract specifics and raw log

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
func (it *AuditAccumulatorLeafAppendedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditAccumulatorLeafAppended)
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
		it.Event = new(AuditAccumulatorLeafAppended)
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
func (it *AuditAccumulatorLeafAppendedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditAccumulatorLeafAppendedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditAccumulatorLeafAppended represents a AccumulatorLeafAppended event raised by the Audit contract.
type AuditAccumulatorLeafAppended struct {
	Index   *big.Int
	Leaf    *big.Int
	NewRoot *big.Int
	JobId   [32]byte
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterAccumulatorLeafAppended is a free log retrieval operation binding the contract event 0xe315a4e7047d3b408fe0f7fa1f3a6ecc0b916d8945efc71fb51954edd1bd66f0.
//
// Solidity: event AccumulatorLeafAppended(uint256 indexed index, uint256 leaf, uint256 newRoot, bytes32 indexed jobId)
func (_Audit *AuditFilterer) FilterAccumulatorLeafAppended(opts *bind.FilterOpts, index []*big.Int, jobId [][32]byte) (*AuditAccumulatorLeafAppendedIterator, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "AccumulatorLeafAppended", indexRule, jobIdRule)
	if err != nil {
		return nil, err
	}
	return &AuditAccumulatorLeafAppendedIterator{contract: _Audit.contract, event: "AccumulatorLeafAppended", logs: logs, sub: sub}, nil
}

// WatchAccumulatorLeafAppended is a free log subscription operation binding the contract event 0xe315a4e7047d3b408fe0f7fa1f3a6ecc0b916d8945efc71fb51954edd1bd66f0.
//
// Solidity: event AccumulatorLeafAppended(uint256 indexed index, uint256 leaf, uint256 newRoot, bytes32 indexed jobId)
func (_Audit *AuditFilterer) WatchAccumulatorLeafAppended(opts *bind.WatchOpts, sink chan<- *AuditAccumulatorLeafAppended, index []*big.Int, jobId [][32]byte) (event.Subscription, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "AccumulatorLeafAppended", indexRule, jobIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditAccumulatorLeafAppended)
				if err := _Audit.contract.UnpackLog(event, "AccumulatorLeafAppended", log); err != nil {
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

// ParseAccumulatorLeafAppended is a log parse operation binding the contract event 0xe315a4e7047d3b408fe0f7fa1f3a6ecc0b916d8945efc71fb51954edd1bd66f0.
//
// Solidity: event AccumulatorLeafAppended(uint256 indexed index, uint256 leaf, uint256 newRoot, bytes32 indexed jobId)
func (_Audit *AuditFilterer) ParseAccumulatorLeafAppended(log types.Log) (*AuditAccumulatorLeafAppended, error) {
	event := new(AuditAccumulatorLeafAppended)
	if err := _Audit.contract.UnpackLog(event, "AccumulatorLeafAppended", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditFederationUpdatedIterator is returned from FilterFederationUpdated and is used to iterate over the raw logs and unpacked data for FederationUpdated events raised by the Audit contract.
type AuditFederationUpdatedIterator struct {
	Event *AuditFederationUpdated // Event containing the contract specifics and raw log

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
func (it *AuditFederationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditFederationUpdated)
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
		it.Event = new(AuditFederationUpdated)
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
func (it *AuditFederationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditFederationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditFederationUpdated represents a FederationUpdated event raised by the Audit contract.
type AuditFederationUpdated struct {
	OldFed common.Address
	NewFed common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFederationUpdated is a free log retrieval operation binding the contract event 0xb09c89f3fecea767caddf69daa1655ab2a843edfddc39623691f3c101bc10ea2.
//
// Solidity: event FederationUpdated(address indexed oldFed, address indexed newFed)
func (_Audit *AuditFilterer) FilterFederationUpdated(opts *bind.FilterOpts, oldFed []common.Address, newFed []common.Address) (*AuditFederationUpdatedIterator, error) {

	var oldFedRule []interface{}
	for _, oldFedItem := range oldFed {
		oldFedRule = append(oldFedRule, oldFedItem)
	}
	var newFedRule []interface{}
	for _, newFedItem := range newFed {
		newFedRule = append(newFedRule, newFedItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "FederationUpdated", oldFedRule, newFedRule)
	if err != nil {
		return nil, err
	}
	return &AuditFederationUpdatedIterator{contract: _Audit.contract, event: "FederationUpdated", logs: logs, sub: sub}, nil
}

// WatchFederationUpdated is a free log subscription operation binding the contract event 0xb09c89f3fecea767caddf69daa1655ab2a843edfddc39623691f3c101bc10ea2.
//
// Solidity: event FederationUpdated(address indexed oldFed, address indexed newFed)
func (_Audit *AuditFilterer) WatchFederationUpdated(opts *bind.WatchOpts, sink chan<- *AuditFederationUpdated, oldFed []common.Address, newFed []common.Address) (event.Subscription, error) {

	var oldFedRule []interface{}
	for _, oldFedItem := range oldFed {
		oldFedRule = append(oldFedRule, oldFedItem)
	}
	var newFedRule []interface{}
	for _, newFedItem := range newFed {
		newFedRule = append(newFedRule, newFedItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "FederationUpdated", oldFedRule, newFedRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditFederationUpdated)
				if err := _Audit.contract.UnpackLog(event, "FederationUpdated", log); err != nil {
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

// ParseFederationUpdated is a log parse operation binding the contract event 0xb09c89f3fecea767caddf69daa1655ab2a843edfddc39623691f3c101bc10ea2.
//
// Solidity: event FederationUpdated(address indexed oldFed, address indexed newFed)
func (_Audit *AuditFilterer) ParseFederationUpdated(log types.Log) (*AuditFederationUpdated, error) {
	event := new(AuditFederationUpdated)
	if err := _Audit.contract.UnpackLog(event, "FederationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the Audit contract.
type AuditInitializedIterator struct {
	Event *AuditInitialized // Event containing the contract specifics and raw log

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
func (it *AuditInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditInitialized)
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
		it.Event = new(AuditInitialized)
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
func (it *AuditInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditInitialized represents a Initialized event raised by the Audit contract.
type AuditInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Audit *AuditFilterer) FilterInitialized(opts *bind.FilterOpts) (*AuditInitializedIterator, error) {

	logs, sub, err := _Audit.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &AuditInitializedIterator{contract: _Audit.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Audit *AuditFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *AuditInitialized) (event.Subscription, error) {

	logs, sub, err := _Audit.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditInitialized)
				if err := _Audit.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Audit *AuditFilterer) ParseInitialized(log types.Log) (*AuditInitialized, error) {
	event := new(AuditInitialized)
	if err := _Audit.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditLedgerUpdatedIterator is returned from FilterLedgerUpdated and is used to iterate over the raw logs and unpacked data for LedgerUpdated events raised by the Audit contract.
type AuditLedgerUpdatedIterator struct {
	Event *AuditLedgerUpdated // Event containing the contract specifics and raw log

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
func (it *AuditLedgerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditLedgerUpdated)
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
		it.Event = new(AuditLedgerUpdated)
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
func (it *AuditLedgerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditLedgerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditLedgerUpdated represents a LedgerUpdated event raised by the Audit contract.
type AuditLedgerUpdated struct {
	OldLedger common.Address
	NewLedger common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLedgerUpdated is a free log retrieval operation binding the contract event 0xb27913a64a004c63f97f942e6eb87635094b1ffc4e878c7093547361c0f5b933.
//
// Solidity: event LedgerUpdated(address indexed oldLedger, address indexed newLedger)
func (_Audit *AuditFilterer) FilterLedgerUpdated(opts *bind.FilterOpts, oldLedger []common.Address, newLedger []common.Address) (*AuditLedgerUpdatedIterator, error) {

	var oldLedgerRule []interface{}
	for _, oldLedgerItem := range oldLedger {
		oldLedgerRule = append(oldLedgerRule, oldLedgerItem)
	}
	var newLedgerRule []interface{}
	for _, newLedgerItem := range newLedger {
		newLedgerRule = append(newLedgerRule, newLedgerItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "LedgerUpdated", oldLedgerRule, newLedgerRule)
	if err != nil {
		return nil, err
	}
	return &AuditLedgerUpdatedIterator{contract: _Audit.contract, event: "LedgerUpdated", logs: logs, sub: sub}, nil
}

// WatchLedgerUpdated is a free log subscription operation binding the contract event 0xb27913a64a004c63f97f942e6eb87635094b1ffc4e878c7093547361c0f5b933.
//
// Solidity: event LedgerUpdated(address indexed oldLedger, address indexed newLedger)
func (_Audit *AuditFilterer) WatchLedgerUpdated(opts *bind.WatchOpts, sink chan<- *AuditLedgerUpdated, oldLedger []common.Address, newLedger []common.Address) (event.Subscription, error) {

	var oldLedgerRule []interface{}
	for _, oldLedgerItem := range oldLedger {
		oldLedgerRule = append(oldLedgerRule, oldLedgerItem)
	}
	var newLedgerRule []interface{}
	for _, newLedgerItem := range newLedger {
		newLedgerRule = append(newLedgerRule, newLedgerItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "LedgerUpdated", oldLedgerRule, newLedgerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditLedgerUpdated)
				if err := _Audit.contract.UnpackLog(event, "LedgerUpdated", log); err != nil {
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

// ParseLedgerUpdated is a log parse operation binding the contract event 0xb27913a64a004c63f97f942e6eb87635094b1ffc4e878c7093547361c0f5b933.
//
// Solidity: event LedgerUpdated(address indexed oldLedger, address indexed newLedger)
func (_Audit *AuditFilterer) ParseLedgerUpdated(log types.Log) (*AuditLedgerUpdated, error) {
	event := new(AuditLedgerUpdated)
	if err := _Audit.contract.UnpackLog(event, "LedgerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditOutcomeChallengedIterator is returned from FilterOutcomeChallenged and is used to iterate over the raw logs and unpacked data for OutcomeChallenged events raised by the Audit contract.
type AuditOutcomeChallengedIterator struct {
	Event *AuditOutcomeChallenged // Event containing the contract specifics and raw log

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
func (it *AuditOutcomeChallengedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditOutcomeChallenged)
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
		it.Event = new(AuditOutcomeChallenged)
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
func (it *AuditOutcomeChallengedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditOutcomeChallengedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditOutcomeChallenged represents a OutcomeChallenged event raised by the Audit contract.
type AuditOutcomeChallenged struct {
	JobId      [32]byte
	Challenger common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterOutcomeChallenged is a free log retrieval operation binding the contract event 0x9480c33c510ad0d24b99076f8bdfb4d8b717d5b084a4bf74d8341cbe8c56edcc.
//
// Solidity: event OutcomeChallenged(bytes32 indexed jobId, address indexed challenger)
func (_Audit *AuditFilterer) FilterOutcomeChallenged(opts *bind.FilterOpts, jobId [][32]byte, challenger []common.Address) (*AuditOutcomeChallengedIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var challengerRule []interface{}
	for _, challengerItem := range challenger {
		challengerRule = append(challengerRule, challengerItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "OutcomeChallenged", jobIdRule, challengerRule)
	if err != nil {
		return nil, err
	}
	return &AuditOutcomeChallengedIterator{contract: _Audit.contract, event: "OutcomeChallenged", logs: logs, sub: sub}, nil
}

// WatchOutcomeChallenged is a free log subscription operation binding the contract event 0x9480c33c510ad0d24b99076f8bdfb4d8b717d5b084a4bf74d8341cbe8c56edcc.
//
// Solidity: event OutcomeChallenged(bytes32 indexed jobId, address indexed challenger)
func (_Audit *AuditFilterer) WatchOutcomeChallenged(opts *bind.WatchOpts, sink chan<- *AuditOutcomeChallenged, jobId [][32]byte, challenger []common.Address) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var challengerRule []interface{}
	for _, challengerItem := range challenger {
		challengerRule = append(challengerRule, challengerItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "OutcomeChallenged", jobIdRule, challengerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditOutcomeChallenged)
				if err := _Audit.contract.UnpackLog(event, "OutcomeChallenged", log); err != nil {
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

// ParseOutcomeChallenged is a log parse operation binding the contract event 0x9480c33c510ad0d24b99076f8bdfb4d8b717d5b084a4bf74d8341cbe8c56edcc.
//
// Solidity: event OutcomeChallenged(bytes32 indexed jobId, address indexed challenger)
func (_Audit *AuditFilterer) ParseOutcomeChallenged(log types.Log) (*AuditOutcomeChallenged, error) {
	event := new(AuditOutcomeChallenged)
	if err := _Audit.contract.UnpackLog(event, "OutcomeChallenged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditOutcomeFinalizedIterator is returned from FilterOutcomeFinalized and is used to iterate over the raw logs and unpacked data for OutcomeFinalized events raised by the Audit contract.
type AuditOutcomeFinalizedIterator struct {
	Event *AuditOutcomeFinalized // Event containing the contract specifics and raw log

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
func (it *AuditOutcomeFinalizedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditOutcomeFinalized)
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
		it.Event = new(AuditOutcomeFinalized)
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
func (it *AuditOutcomeFinalizedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditOutcomeFinalizedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditOutcomeFinalized represents a OutcomeFinalized event raised by the Audit contract.
type AuditOutcomeFinalized struct {
	JobId [32]byte
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterOutcomeFinalized is a free log retrieval operation binding the contract event 0xbefec5cb80d00d4e21f2638213b5391cfcac935715dc78379c356fefc5c2fbdb.
//
// Solidity: event OutcomeFinalized(bytes32 indexed jobId)
func (_Audit *AuditFilterer) FilterOutcomeFinalized(opts *bind.FilterOpts, jobId [][32]byte) (*AuditOutcomeFinalizedIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "OutcomeFinalized", jobIdRule)
	if err != nil {
		return nil, err
	}
	return &AuditOutcomeFinalizedIterator{contract: _Audit.contract, event: "OutcomeFinalized", logs: logs, sub: sub}, nil
}

// WatchOutcomeFinalized is a free log subscription operation binding the contract event 0xbefec5cb80d00d4e21f2638213b5391cfcac935715dc78379c356fefc5c2fbdb.
//
// Solidity: event OutcomeFinalized(bytes32 indexed jobId)
func (_Audit *AuditFilterer) WatchOutcomeFinalized(opts *bind.WatchOpts, sink chan<- *AuditOutcomeFinalized, jobId [][32]byte) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "OutcomeFinalized", jobIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditOutcomeFinalized)
				if err := _Audit.contract.UnpackLog(event, "OutcomeFinalized", log); err != nil {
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

// ParseOutcomeFinalized is a log parse operation binding the contract event 0xbefec5cb80d00d4e21f2638213b5391cfcac935715dc78379c356fefc5c2fbdb.
//
// Solidity: event OutcomeFinalized(bytes32 indexed jobId)
func (_Audit *AuditFilterer) ParseOutcomeFinalized(log types.Log) (*AuditOutcomeFinalized, error) {
	event := new(AuditOutcomeFinalized)
	if err := _Audit.contract.UnpackLog(event, "OutcomeFinalized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditOutcomeFinalizedChallengedIterator is returned from FilterOutcomeFinalizedChallenged and is used to iterate over the raw logs and unpacked data for OutcomeFinalizedChallenged events raised by the Audit contract.
type AuditOutcomeFinalizedChallengedIterator struct {
	Event *AuditOutcomeFinalizedChallenged // Event containing the contract specifics and raw log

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
func (it *AuditOutcomeFinalizedChallengedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditOutcomeFinalizedChallenged)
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
		it.Event = new(AuditOutcomeFinalizedChallenged)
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
func (it *AuditOutcomeFinalizedChallengedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditOutcomeFinalizedChallengedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditOutcomeFinalizedChallenged represents a OutcomeFinalizedChallenged event raised by the Audit contract.
type AuditOutcomeFinalizedChallenged struct {
	JobId [32]byte
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterOutcomeFinalizedChallenged is a free log retrieval operation binding the contract event 0x4872eced4eeb090f949dcd1ff28dd9c81ae9f95909ea74a633de2ab99a25aba0.
//
// Solidity: event OutcomeFinalizedChallenged(bytes32 indexed jobId)
func (_Audit *AuditFilterer) FilterOutcomeFinalizedChallenged(opts *bind.FilterOpts, jobId [][32]byte) (*AuditOutcomeFinalizedChallengedIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "OutcomeFinalizedChallenged", jobIdRule)
	if err != nil {
		return nil, err
	}
	return &AuditOutcomeFinalizedChallengedIterator{contract: _Audit.contract, event: "OutcomeFinalizedChallenged", logs: logs, sub: sub}, nil
}

// WatchOutcomeFinalizedChallenged is a free log subscription operation binding the contract event 0x4872eced4eeb090f949dcd1ff28dd9c81ae9f95909ea74a633de2ab99a25aba0.
//
// Solidity: event OutcomeFinalizedChallenged(bytes32 indexed jobId)
func (_Audit *AuditFilterer) WatchOutcomeFinalizedChallenged(opts *bind.WatchOpts, sink chan<- *AuditOutcomeFinalizedChallenged, jobId [][32]byte) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "OutcomeFinalizedChallenged", jobIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditOutcomeFinalizedChallenged)
				if err := _Audit.contract.UnpackLog(event, "OutcomeFinalizedChallenged", log); err != nil {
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

// ParseOutcomeFinalizedChallenged is a log parse operation binding the contract event 0x4872eced4eeb090f949dcd1ff28dd9c81ae9f95909ea74a633de2ab99a25aba0.
//
// Solidity: event OutcomeFinalizedChallenged(bytes32 indexed jobId)
func (_Audit *AuditFilterer) ParseOutcomeFinalizedChallenged(log types.Log) (*AuditOutcomeFinalizedChallenged, error) {
	event := new(AuditOutcomeFinalizedChallenged)
	if err := _Audit.contract.UnpackLog(event, "OutcomeFinalizedChallenged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditOutcomePostedIterator is returned from FilterOutcomePosted and is used to iterate over the raw logs and unpacked data for OutcomePosted events raised by the Audit contract.
type AuditOutcomePostedIterator struct {
	Event *AuditOutcomePosted // Event containing the contract specifics and raw log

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
func (it *AuditOutcomePostedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditOutcomePosted)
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
		it.Event = new(AuditOutcomePosted)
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
func (it *AuditOutcomePostedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditOutcomePostedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditOutcomePosted represents a OutcomePosted event raised by the Audit contract.
type AuditOutcomePosted struct {
	JobId         [32]byte
	Worker        common.Address
	Pass          bool
	SimilarityBps uint16
	LeafHash      [32]byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOutcomePosted is a free log retrieval operation binding the contract event 0x0d8b4d1c42076b6a819a5aa2f0cce6aa9cba7fca51952c8689fc4743439b0032.
//
// Solidity: event OutcomePosted(bytes32 indexed jobId, address indexed worker, bool pass, uint16 similarityBps, bytes32 leafHash)
func (_Audit *AuditFilterer) FilterOutcomePosted(opts *bind.FilterOpts, jobId [][32]byte, worker []common.Address) (*AuditOutcomePostedIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "OutcomePosted", jobIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return &AuditOutcomePostedIterator{contract: _Audit.contract, event: "OutcomePosted", logs: logs, sub: sub}, nil
}

// WatchOutcomePosted is a free log subscription operation binding the contract event 0x0d8b4d1c42076b6a819a5aa2f0cce6aa9cba7fca51952c8689fc4743439b0032.
//
// Solidity: event OutcomePosted(bytes32 indexed jobId, address indexed worker, bool pass, uint16 similarityBps, bytes32 leafHash)
func (_Audit *AuditFilterer) WatchOutcomePosted(opts *bind.WatchOpts, sink chan<- *AuditOutcomePosted, jobId [][32]byte, worker []common.Address) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "OutcomePosted", jobIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditOutcomePosted)
				if err := _Audit.contract.UnpackLog(event, "OutcomePosted", log); err != nil {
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

// ParseOutcomePosted is a log parse operation binding the contract event 0x0d8b4d1c42076b6a819a5aa2f0cce6aa9cba7fca51952c8689fc4743439b0032.
//
// Solidity: event OutcomePosted(bytes32 indexed jobId, address indexed worker, bool pass, uint16 similarityBps, bytes32 leafHash)
func (_Audit *AuditFilterer) ParseOutcomePosted(log types.Log) (*AuditOutcomePosted, error) {
	event := new(AuditOutcomePosted)
	if err := _Audit.contract.UnpackLog(event, "OutcomePosted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the Audit contract.
type AuditRoleAdminChangedIterator struct {
	Event *AuditRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *AuditRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditRoleAdminChanged)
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
		it.Event = new(AuditRoleAdminChanged)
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
func (it *AuditRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditRoleAdminChanged represents a RoleAdminChanged event raised by the Audit contract.
type AuditRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Audit *AuditFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*AuditRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &AuditRoleAdminChangedIterator{contract: _Audit.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Audit *AuditFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *AuditRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditRoleAdminChanged)
				if err := _Audit.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Audit *AuditFilterer) ParseRoleAdminChanged(log types.Log) (*AuditRoleAdminChanged, error) {
	event := new(AuditRoleAdminChanged)
	if err := _Audit.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the Audit contract.
type AuditRoleGrantedIterator struct {
	Event *AuditRoleGranted // Event containing the contract specifics and raw log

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
func (it *AuditRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditRoleGranted)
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
		it.Event = new(AuditRoleGranted)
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
func (it *AuditRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditRoleGranted represents a RoleGranted event raised by the Audit contract.
type AuditRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Audit *AuditFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*AuditRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &AuditRoleGrantedIterator{contract: _Audit.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Audit *AuditFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *AuditRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditRoleGranted)
				if err := _Audit.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Audit *AuditFilterer) ParseRoleGranted(log types.Log) (*AuditRoleGranted, error) {
	event := new(AuditRoleGranted)
	if err := _Audit.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the Audit contract.
type AuditRoleRevokedIterator struct {
	Event *AuditRoleRevoked // Event containing the contract specifics and raw log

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
func (it *AuditRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditRoleRevoked)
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
		it.Event = new(AuditRoleRevoked)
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
func (it *AuditRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditRoleRevoked represents a RoleRevoked event raised by the Audit contract.
type AuditRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Audit *AuditFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*AuditRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &AuditRoleRevokedIterator{contract: _Audit.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Audit *AuditFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *AuditRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditRoleRevoked)
				if err := _Audit.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Audit *AuditFilterer) ParseRoleRevoked(log types.Log) (*AuditRoleRevoked, error) {
	event := new(AuditRoleRevoked)
	if err := _Audit.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the Audit contract.
type AuditUpgradedIterator struct {
	Event *AuditUpgraded // Event containing the contract specifics and raw log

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
func (it *AuditUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditUpgraded)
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
		it.Event = new(AuditUpgraded)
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
func (it *AuditUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditUpgraded represents a Upgraded event raised by the Audit contract.
type AuditUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Audit *AuditFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*AuditUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _Audit.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &AuditUpgradedIterator{contract: _Audit.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Audit *AuditFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *AuditUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _Audit.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditUpgraded)
				if err := _Audit.contract.UnpackLog(event, "Upgraded", log); err != nil {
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

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Audit *AuditFilterer) ParseUpgraded(log types.Log) (*AuditUpgraded, error) {
	event := new(AuditUpgraded)
	if err := _Audit.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditVerifierQuorumUpdatedIterator is returned from FilterVerifierQuorumUpdated and is used to iterate over the raw logs and unpacked data for VerifierQuorumUpdated events raised by the Audit contract.
type AuditVerifierQuorumUpdatedIterator struct {
	Event *AuditVerifierQuorumUpdated // Event containing the contract specifics and raw log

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
func (it *AuditVerifierQuorumUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditVerifierQuorumUpdated)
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
		it.Event = new(AuditVerifierQuorumUpdated)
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
func (it *AuditVerifierQuorumUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditVerifierQuorumUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditVerifierQuorumUpdated represents a VerifierQuorumUpdated event raised by the Audit contract.
type AuditVerifierQuorumUpdated struct {
	OldQuorum uint8
	NewQuorum uint8
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterVerifierQuorumUpdated is a free log retrieval operation binding the contract event 0x4b97d9b5e06e4f725dd32105c5dcc47ef35b7e5dfb559bd6070b5edd74df873e.
//
// Solidity: event VerifierQuorumUpdated(uint8 oldQuorum, uint8 newQuorum)
func (_Audit *AuditFilterer) FilterVerifierQuorumUpdated(opts *bind.FilterOpts) (*AuditVerifierQuorumUpdatedIterator, error) {

	logs, sub, err := _Audit.contract.FilterLogs(opts, "VerifierQuorumUpdated")
	if err != nil {
		return nil, err
	}
	return &AuditVerifierQuorumUpdatedIterator{contract: _Audit.contract, event: "VerifierQuorumUpdated", logs: logs, sub: sub}, nil
}

// WatchVerifierQuorumUpdated is a free log subscription operation binding the contract event 0x4b97d9b5e06e4f725dd32105c5dcc47ef35b7e5dfb559bd6070b5edd74df873e.
//
// Solidity: event VerifierQuorumUpdated(uint8 oldQuorum, uint8 newQuorum)
func (_Audit *AuditFilterer) WatchVerifierQuorumUpdated(opts *bind.WatchOpts, sink chan<- *AuditVerifierQuorumUpdated) (event.Subscription, error) {

	logs, sub, err := _Audit.contract.WatchLogs(opts, "VerifierQuorumUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditVerifierQuorumUpdated)
				if err := _Audit.contract.UnpackLog(event, "VerifierQuorumUpdated", log); err != nil {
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

// ParseVerifierQuorumUpdated is a log parse operation binding the contract event 0x4b97d9b5e06e4f725dd32105c5dcc47ef35b7e5dfb559bd6070b5edd74df873e.
//
// Solidity: event VerifierQuorumUpdated(uint8 oldQuorum, uint8 newQuorum)
func (_Audit *AuditFilterer) ParseVerifierQuorumUpdated(log types.Log) (*AuditVerifierQuorumUpdated, error) {
	event := new(AuditVerifierQuorumUpdated)
	if err := _Audit.contract.UnpackLog(event, "VerifierQuorumUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
