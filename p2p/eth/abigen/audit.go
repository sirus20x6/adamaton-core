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
	ABI: "[{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"safe\",\"type\":\"address\"},{\"name\":\"ledger\",\"type\":\"address\"},{\"name\":\"federation\",\"type\":\"address\"},{\"name\":\"quorum\",\"type\":\"uint8\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"postOutcome\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\"},{\"name\":\"similarityBps\",\"type\":\"uint16\"},{\"name\":\"pass\",\"type\":\"bool\"},{\"name\":\"severityBps\",\"type\":\"int16\"},{\"name\":\"verifiers\",\"type\":\"address[]\"},{\"name\":\"verifierSigs\",\"type\":\"bytes[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"challengeOutcome\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\"},{\"name\":\"proof\",\"type\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"finalize\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"outcomes\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"outputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\"},{\"name\":\"similarityBps\",\"type\":\"uint16\"},{\"name\":\"pass\",\"type\":\"bool\"},{\"name\":\"severityBps\",\"type\":\"int16\"},{\"name\":\"postedAt\",\"type\":\"uint64\"},{\"name\":\"finalizesAt\",\"type\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"finalized\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"disputeWindowSeconds\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"OutcomePosted\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true},{\"name\":\"worker\",\"type\":\"address\",\"indexed\":true},{\"name\":\"pass\",\"type\":\"bool\",\"indexed\":false},{\"name\":\"similarityBps\",\"type\":\"uint16\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OutcomeChallenged\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true},{\"name\":\"challenger\",\"type\":\"address\",\"indexed\":true}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OutcomeFinalized\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true}],\"anonymous\":false}]",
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

// DisputeWindowSeconds is a free data retrieval call binding the contract method 0x232877d0.
//
// Solidity: function disputeWindowSeconds() view returns(uint64)
func (_Audit *AuditCaller) DisputeWindowSeconds(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Audit.contract.Call(opts, &out, "disputeWindowSeconds")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// DisputeWindowSeconds is a free data retrieval call binding the contract method 0x232877d0.
//
// Solidity: function disputeWindowSeconds() view returns(uint64)
func (_Audit *AuditSession) DisputeWindowSeconds() (uint64, error) {
	return _Audit.Contract.DisputeWindowSeconds(&_Audit.CallOpts)
}

// DisputeWindowSeconds is a free data retrieval call binding the contract method 0x232877d0.
//
// Solidity: function disputeWindowSeconds() view returns(uint64)
func (_Audit *AuditCallerSession) DisputeWindowSeconds() (uint64, error) {
	return _Audit.Contract.DisputeWindowSeconds(&_Audit.CallOpts)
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

// Outcomes is a free data retrieval call binding the contract method 0xd4356e72.
//
// Solidity: function outcomes(bytes32 ) view returns(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, uint64 postedAt, uint64 finalizesAt)
func (_Audit *AuditCaller) Outcomes(opts *bind.CallOpts, arg0 [32]byte) (struct {
	JobId         [32]byte
	Worker        common.Address
	SimilarityBps uint16
	Pass          bool
	SeverityBps   int16
	PostedAt      uint64
	FinalizesAt   uint64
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

	return *outstruct, err

}

// Outcomes is a free data retrieval call binding the contract method 0xd4356e72.
//
// Solidity: function outcomes(bytes32 ) view returns(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, uint64 postedAt, uint64 finalizesAt)
func (_Audit *AuditSession) Outcomes(arg0 [32]byte) (struct {
	JobId         [32]byte
	Worker        common.Address
	SimilarityBps uint16
	Pass          bool
	SeverityBps   int16
	PostedAt      uint64
	FinalizesAt   uint64
}, error) {
	return _Audit.Contract.Outcomes(&_Audit.CallOpts, arg0)
}

// Outcomes is a free data retrieval call binding the contract method 0xd4356e72.
//
// Solidity: function outcomes(bytes32 ) view returns(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, uint64 postedAt, uint64 finalizesAt)
func (_Audit *AuditCallerSession) Outcomes(arg0 [32]byte) (struct {
	JobId         [32]byte
	Worker        common.Address
	SimilarityBps uint16
	Pass          bool
	SeverityBps   int16
	PostedAt      uint64
	FinalizesAt   uint64
}, error) {
	return _Audit.Contract.Outcomes(&_Audit.CallOpts, arg0)
}

// ChallengeOutcome is a paid mutator transaction binding the contract method 0x795df0ee.
//
// Solidity: function challengeOutcome(bytes32 jobId, bytes proof) returns()
func (_Audit *AuditTransactor) ChallengeOutcome(opts *bind.TransactOpts, jobId [32]byte, proof []byte) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "challengeOutcome", jobId, proof)
}

// ChallengeOutcome is a paid mutator transaction binding the contract method 0x795df0ee.
//
// Solidity: function challengeOutcome(bytes32 jobId, bytes proof) returns()
func (_Audit *AuditSession) ChallengeOutcome(jobId [32]byte, proof []byte) (*types.Transaction, error) {
	return _Audit.Contract.ChallengeOutcome(&_Audit.TransactOpts, jobId, proof)
}

// ChallengeOutcome is a paid mutator transaction binding the contract method 0x795df0ee.
//
// Solidity: function challengeOutcome(bytes32 jobId, bytes proof) returns()
func (_Audit *AuditTransactorSession) ChallengeOutcome(jobId [32]byte, proof []byte) (*types.Transaction, error) {
	return _Audit.Contract.ChallengeOutcome(&_Audit.TransactOpts, jobId, proof)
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

// Initialize is a paid mutator transaction binding the contract method 0x3073cecf.
//
// Solidity: function initialize(address safe, address ledger, address federation, uint8 quorum) returns()
func (_Audit *AuditTransactor) Initialize(opts *bind.TransactOpts, safe common.Address, ledger common.Address, federation common.Address, quorum uint8) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "initialize", safe, ledger, federation, quorum)
}

// Initialize is a paid mutator transaction binding the contract method 0x3073cecf.
//
// Solidity: function initialize(address safe, address ledger, address federation, uint8 quorum) returns()
func (_Audit *AuditSession) Initialize(safe common.Address, ledger common.Address, federation common.Address, quorum uint8) (*types.Transaction, error) {
	return _Audit.Contract.Initialize(&_Audit.TransactOpts, safe, ledger, federation, quorum)
}

// Initialize is a paid mutator transaction binding the contract method 0x3073cecf.
//
// Solidity: function initialize(address safe, address ledger, address federation, uint8 quorum) returns()
func (_Audit *AuditTransactorSession) Initialize(safe common.Address, ledger common.Address, federation common.Address, quorum uint8) (*types.Transaction, error) {
	return _Audit.Contract.Initialize(&_Audit.TransactOpts, safe, ledger, federation, quorum)
}

// PostOutcome is a paid mutator transaction binding the contract method 0x19be4695.
//
// Solidity: function postOutcome(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, address[] verifiers, bytes[] verifierSigs) returns()
func (_Audit *AuditTransactor) PostOutcome(opts *bind.TransactOpts, jobId [32]byte, worker common.Address, similarityBps uint16, pass bool, severityBps int16, verifiers []common.Address, verifierSigs [][]byte) (*types.Transaction, error) {
	return _Audit.contract.Transact(opts, "postOutcome", jobId, worker, similarityBps, pass, severityBps, verifiers, verifierSigs)
}

// PostOutcome is a paid mutator transaction binding the contract method 0x19be4695.
//
// Solidity: function postOutcome(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, address[] verifiers, bytes[] verifierSigs) returns()
func (_Audit *AuditSession) PostOutcome(jobId [32]byte, worker common.Address, similarityBps uint16, pass bool, severityBps int16, verifiers []common.Address, verifierSigs [][]byte) (*types.Transaction, error) {
	return _Audit.Contract.PostOutcome(&_Audit.TransactOpts, jobId, worker, similarityBps, pass, severityBps, verifiers, verifierSigs)
}

// PostOutcome is a paid mutator transaction binding the contract method 0x19be4695.
//
// Solidity: function postOutcome(bytes32 jobId, address worker, uint16 similarityBps, bool pass, int16 severityBps, address[] verifiers, bytes[] verifierSigs) returns()
func (_Audit *AuditTransactorSession) PostOutcome(jobId [32]byte, worker common.Address, similarityBps uint16, pass bool, severityBps int16, verifiers []common.Address, verifierSigs [][]byte) (*types.Transaction, error) {
	return _Audit.Contract.PostOutcome(&_Audit.TransactOpts, jobId, worker, similarityBps, pass, severityBps, verifiers, verifierSigs)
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
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOutcomePosted is a free log retrieval operation binding the contract event 0xa4f7d0ddbbe1cc411197d746432641415e865dc7e3e03369b3457190d106e563.
//
// Solidity: event OutcomePosted(bytes32 indexed jobId, address indexed worker, bool pass, uint16 similarityBps)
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

// WatchOutcomePosted is a free log subscription operation binding the contract event 0xa4f7d0ddbbe1cc411197d746432641415e865dc7e3e03369b3457190d106e563.
//
// Solidity: event OutcomePosted(bytes32 indexed jobId, address indexed worker, bool pass, uint16 similarityBps)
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

// ParseOutcomePosted is a log parse operation binding the contract event 0xa4f7d0ddbbe1cc411197d746432641415e865dc7e3e03369b3457190d106e563.
//
// Solidity: event OutcomePosted(bytes32 indexed jobId, address indexed worker, bool pass, uint16 similarityBps)
func (_Audit *AuditFilterer) ParseOutcomePosted(log types.Log) (*AuditOutcomePosted, error) {
	event := new(AuditOutcomePosted)
	if err := _Audit.contract.UnpackLog(event, "OutcomePosted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
