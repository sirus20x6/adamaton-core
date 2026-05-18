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

// StealthAnnouncerMetaData contains all meta data concerning the StealthAnnouncer contract.
var StealthAnnouncerMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"SCHEME_SECP256K1\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"announce\",\"inputs\":[{\"name\":\"schemeId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"stealthAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"ephemeralPubKey\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"metadata\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Announce\",\"inputs\":[{\"name\":\"schemeId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"stealthAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"ephemeralPubKey\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"metadata\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidEphemeralPubKey\",\"inputs\":[{\"name\":\"actualLength\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"UnknownScheme\",\"inputs\":[{\"name\":\"schemeId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}]",
}

// StealthAnnouncerABI is the input ABI used to generate the binding from.
// Deprecated: Use StealthAnnouncerMetaData.ABI instead.
var StealthAnnouncerABI = StealthAnnouncerMetaData.ABI

// StealthAnnouncer is an auto generated Go binding around an Ethereum contract.
type StealthAnnouncer struct {
	StealthAnnouncerCaller     // Read-only binding to the contract
	StealthAnnouncerTransactor // Write-only binding to the contract
	StealthAnnouncerFilterer   // Log filterer for contract events
}

// StealthAnnouncerCaller is an auto generated read-only Go binding around an Ethereum contract.
type StealthAnnouncerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StealthAnnouncerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StealthAnnouncerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StealthAnnouncerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StealthAnnouncerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StealthAnnouncerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StealthAnnouncerSession struct {
	Contract     *StealthAnnouncer // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// StealthAnnouncerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StealthAnnouncerCallerSession struct {
	Contract *StealthAnnouncerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// StealthAnnouncerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StealthAnnouncerTransactorSession struct {
	Contract     *StealthAnnouncerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// StealthAnnouncerRaw is an auto generated low-level Go binding around an Ethereum contract.
type StealthAnnouncerRaw struct {
	Contract *StealthAnnouncer // Generic contract binding to access the raw methods on
}

// StealthAnnouncerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StealthAnnouncerCallerRaw struct {
	Contract *StealthAnnouncerCaller // Generic read-only contract binding to access the raw methods on
}

// StealthAnnouncerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StealthAnnouncerTransactorRaw struct {
	Contract *StealthAnnouncerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStealthAnnouncer creates a new instance of StealthAnnouncer, bound to a specific deployed contract.
func NewStealthAnnouncer(address common.Address, backend bind.ContractBackend) (*StealthAnnouncer, error) {
	contract, err := bindStealthAnnouncer(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &StealthAnnouncer{StealthAnnouncerCaller: StealthAnnouncerCaller{contract: contract}, StealthAnnouncerTransactor: StealthAnnouncerTransactor{contract: contract}, StealthAnnouncerFilterer: StealthAnnouncerFilterer{contract: contract}}, nil
}

// NewStealthAnnouncerCaller creates a new read-only instance of StealthAnnouncer, bound to a specific deployed contract.
func NewStealthAnnouncerCaller(address common.Address, caller bind.ContractCaller) (*StealthAnnouncerCaller, error) {
	contract, err := bindStealthAnnouncer(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StealthAnnouncerCaller{contract: contract}, nil
}

// NewStealthAnnouncerTransactor creates a new write-only instance of StealthAnnouncer, bound to a specific deployed contract.
func NewStealthAnnouncerTransactor(address common.Address, transactor bind.ContractTransactor) (*StealthAnnouncerTransactor, error) {
	contract, err := bindStealthAnnouncer(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StealthAnnouncerTransactor{contract: contract}, nil
}

// NewStealthAnnouncerFilterer creates a new log filterer instance of StealthAnnouncer, bound to a specific deployed contract.
func NewStealthAnnouncerFilterer(address common.Address, filterer bind.ContractFilterer) (*StealthAnnouncerFilterer, error) {
	contract, err := bindStealthAnnouncer(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StealthAnnouncerFilterer{contract: contract}, nil
}

// bindStealthAnnouncer binds a generic wrapper to an already deployed contract.
func bindStealthAnnouncer(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StealthAnnouncerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StealthAnnouncer *StealthAnnouncerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StealthAnnouncer.Contract.StealthAnnouncerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StealthAnnouncer *StealthAnnouncerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StealthAnnouncer.Contract.StealthAnnouncerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StealthAnnouncer *StealthAnnouncerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StealthAnnouncer.Contract.StealthAnnouncerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StealthAnnouncer *StealthAnnouncerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StealthAnnouncer.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StealthAnnouncer *StealthAnnouncerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StealthAnnouncer.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StealthAnnouncer *StealthAnnouncerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StealthAnnouncer.Contract.contract.Transact(opts, method, params...)
}

// SCHEMESECP256K1 is a free data retrieval call binding the contract method 0xc8179375.
//
// Solidity: function SCHEME_SECP256K1() view returns(uint256)
func (_StealthAnnouncer *StealthAnnouncerCaller) SCHEMESECP256K1(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StealthAnnouncer.contract.Call(opts, &out, "SCHEME_SECP256K1")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SCHEMESECP256K1 is a free data retrieval call binding the contract method 0xc8179375.
//
// Solidity: function SCHEME_SECP256K1() view returns(uint256)
func (_StealthAnnouncer *StealthAnnouncerSession) SCHEMESECP256K1() (*big.Int, error) {
	return _StealthAnnouncer.Contract.SCHEMESECP256K1(&_StealthAnnouncer.CallOpts)
}

// SCHEMESECP256K1 is a free data retrieval call binding the contract method 0xc8179375.
//
// Solidity: function SCHEME_SECP256K1() view returns(uint256)
func (_StealthAnnouncer *StealthAnnouncerCallerSession) SCHEMESECP256K1() (*big.Int, error) {
	return _StealthAnnouncer.Contract.SCHEMESECP256K1(&_StealthAnnouncer.CallOpts)
}

// Announce is a paid mutator transaction binding the contract method 0x4d1f9583.
//
// Solidity: function announce(uint256 schemeId, address stealthAddress, bytes ephemeralPubKey, bytes metadata) returns()
func (_StealthAnnouncer *StealthAnnouncerTransactor) Announce(opts *bind.TransactOpts, schemeId *big.Int, stealthAddress common.Address, ephemeralPubKey []byte, metadata []byte) (*types.Transaction, error) {
	return _StealthAnnouncer.contract.Transact(opts, "announce", schemeId, stealthAddress, ephemeralPubKey, metadata)
}

// Announce is a paid mutator transaction binding the contract method 0x4d1f9583.
//
// Solidity: function announce(uint256 schemeId, address stealthAddress, bytes ephemeralPubKey, bytes metadata) returns()
func (_StealthAnnouncer *StealthAnnouncerSession) Announce(schemeId *big.Int, stealthAddress common.Address, ephemeralPubKey []byte, metadata []byte) (*types.Transaction, error) {
	return _StealthAnnouncer.Contract.Announce(&_StealthAnnouncer.TransactOpts, schemeId, stealthAddress, ephemeralPubKey, metadata)
}

// Announce is a paid mutator transaction binding the contract method 0x4d1f9583.
//
// Solidity: function announce(uint256 schemeId, address stealthAddress, bytes ephemeralPubKey, bytes metadata) returns()
func (_StealthAnnouncer *StealthAnnouncerTransactorSession) Announce(schemeId *big.Int, stealthAddress common.Address, ephemeralPubKey []byte, metadata []byte) (*types.Transaction, error) {
	return _StealthAnnouncer.Contract.Announce(&_StealthAnnouncer.TransactOpts, schemeId, stealthAddress, ephemeralPubKey, metadata)
}

// StealthAnnouncerAnnounceIterator is returned from FilterAnnounce and is used to iterate over the raw logs and unpacked data for Announce events raised by the StealthAnnouncer contract.
type StealthAnnouncerAnnounceIterator struct {
	Event *StealthAnnouncerAnnounce // Event containing the contract specifics and raw log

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
func (it *StealthAnnouncerAnnounceIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StealthAnnouncerAnnounce)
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
		it.Event = new(StealthAnnouncerAnnounce)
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
func (it *StealthAnnouncerAnnounceIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StealthAnnouncerAnnounceIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StealthAnnouncerAnnounce represents a Announce event raised by the StealthAnnouncer contract.
type StealthAnnouncerAnnounce struct {
	SchemeId        *big.Int
	StealthAddress  common.Address
	Caller          common.Address
	EphemeralPubKey []byte
	Metadata        []byte
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterAnnounce is a free log retrieval operation binding the contract event 0x4604556c28259778594f6ea7a0ceaa34b23ea2b5ddcdab5182776d145c1ecf7d.
//
// Solidity: event Announce(uint256 indexed schemeId, address indexed stealthAddress, address indexed caller, bytes ephemeralPubKey, bytes metadata)
func (_StealthAnnouncer *StealthAnnouncerFilterer) FilterAnnounce(opts *bind.FilterOpts, schemeId []*big.Int, stealthAddress []common.Address, caller []common.Address) (*StealthAnnouncerAnnounceIterator, error) {

	var schemeIdRule []interface{}
	for _, schemeIdItem := range schemeId {
		schemeIdRule = append(schemeIdRule, schemeIdItem)
	}
	var stealthAddressRule []interface{}
	for _, stealthAddressItem := range stealthAddress {
		stealthAddressRule = append(stealthAddressRule, stealthAddressItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}

	logs, sub, err := _StealthAnnouncer.contract.FilterLogs(opts, "Announce", schemeIdRule, stealthAddressRule, callerRule)
	if err != nil {
		return nil, err
	}
	return &StealthAnnouncerAnnounceIterator{contract: _StealthAnnouncer.contract, event: "Announce", logs: logs, sub: sub}, nil
}

// WatchAnnounce is a free log subscription operation binding the contract event 0x4604556c28259778594f6ea7a0ceaa34b23ea2b5ddcdab5182776d145c1ecf7d.
//
// Solidity: event Announce(uint256 indexed schemeId, address indexed stealthAddress, address indexed caller, bytes ephemeralPubKey, bytes metadata)
func (_StealthAnnouncer *StealthAnnouncerFilterer) WatchAnnounce(opts *bind.WatchOpts, sink chan<- *StealthAnnouncerAnnounce, schemeId []*big.Int, stealthAddress []common.Address, caller []common.Address) (event.Subscription, error) {

	var schemeIdRule []interface{}
	for _, schemeIdItem := range schemeId {
		schemeIdRule = append(schemeIdRule, schemeIdItem)
	}
	var stealthAddressRule []interface{}
	for _, stealthAddressItem := range stealthAddress {
		stealthAddressRule = append(stealthAddressRule, stealthAddressItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}

	logs, sub, err := _StealthAnnouncer.contract.WatchLogs(opts, "Announce", schemeIdRule, stealthAddressRule, callerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StealthAnnouncerAnnounce)
				if err := _StealthAnnouncer.contract.UnpackLog(event, "Announce", log); err != nil {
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

// ParseAnnounce is a log parse operation binding the contract event 0x4604556c28259778594f6ea7a0ceaa34b23ea2b5ddcdab5182776d145c1ecf7d.
//
// Solidity: event Announce(uint256 indexed schemeId, address indexed stealthAddress, address indexed caller, bytes ephemeralPubKey, bytes metadata)
func (_StealthAnnouncer *StealthAnnouncerFilterer) ParseAnnounce(log types.Log) (*StealthAnnouncerAnnounce, error) {
	event := new(StealthAnnouncerAnnounce)
	if err := _StealthAnnouncer.contract.UnpackLog(event, "Announce", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
