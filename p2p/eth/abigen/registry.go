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

// RegistryMetaData contains all meta data concerning the Registry contract.
var RegistryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"safe\",\"type\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"mintIdentity\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\"},{\"name\":\"donationProof\",\"type\":\"bytes32\"}],\"outputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"burnIdentity\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"nodeOf\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"tokenOf\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isMinted\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"commitmentRootOf\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setCommitmentRoot\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\"},{\"name\":\"root\",\"type\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"stealthMetaAddressOf\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setStealthMetaAddress\",\"inputs\":[{\"name\":\"tokenId\",\"type\":\"uint256\"},{\"name\":\"meta\",\"type\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"IdentityMinted\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true},{\"name\":\"tokenId\",\"type\":\"uint256\",\"indexed\":true}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"IdentityBurned\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true},{\"name\":\"tokenId\",\"type\":\"uint256\",\"indexed\":true}],\"anonymous\":false}]",
}

// RegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use RegistryMetaData.ABI instead.
var RegistryABI = RegistryMetaData.ABI

// Registry is an auto generated Go binding around an Ethereum contract.
type Registry struct {
	RegistryCaller     // Read-only binding to the contract
	RegistryTransactor // Write-only binding to the contract
	RegistryFilterer   // Log filterer for contract events
}

// RegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type RegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RegistrySession struct {
	Contract     *Registry         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RegistryCallerSession struct {
	Contract *RegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// RegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RegistryTransactorSession struct {
	Contract     *RegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// RegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type RegistryRaw struct {
	Contract *Registry // Generic contract binding to access the raw methods on
}

// RegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RegistryCallerRaw struct {
	Contract *RegistryCaller // Generic read-only contract binding to access the raw methods on
}

// RegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RegistryTransactorRaw struct {
	Contract *RegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRegistry creates a new instance of Registry, bound to a specific deployed contract.
func NewRegistry(address common.Address, backend bind.ContractBackend) (*Registry, error) {
	contract, err := bindRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Registry{RegistryCaller: RegistryCaller{contract: contract}, RegistryTransactor: RegistryTransactor{contract: contract}, RegistryFilterer: RegistryFilterer{contract: contract}}, nil
}

// NewRegistryCaller creates a new read-only instance of Registry, bound to a specific deployed contract.
func NewRegistryCaller(address common.Address, caller bind.ContractCaller) (*RegistryCaller, error) {
	contract, err := bindRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RegistryCaller{contract: contract}, nil
}

// NewRegistryTransactor creates a new write-only instance of Registry, bound to a specific deployed contract.
func NewRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*RegistryTransactor, error) {
	contract, err := bindRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RegistryTransactor{contract: contract}, nil
}

// NewRegistryFilterer creates a new log filterer instance of Registry, bound to a specific deployed contract.
func NewRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*RegistryFilterer, error) {
	contract, err := bindRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RegistryFilterer{contract: contract}, nil
}

// bindRegistry binds a generic wrapper to an already deployed contract.
func bindRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Registry *RegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Registry.Contract.RegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Registry *RegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Registry.Contract.RegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Registry *RegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Registry.Contract.RegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Registry *RegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Registry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Registry *RegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Registry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Registry *RegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Registry.Contract.contract.Transact(opts, method, params...)
}

// CommitmentRootOf is a free data retrieval call binding the contract method 0x8701d70d.
//
// Solidity: function commitmentRootOf(uint256 tokenId) view returns(bytes32)
func (_Registry *RegistryCaller) CommitmentRootOf(opts *bind.CallOpts, tokenId *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _Registry.contract.Call(opts, &out, "commitmentRootOf", tokenId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// CommitmentRootOf is a free data retrieval call binding the contract method 0x8701d70d.
//
// Solidity: function commitmentRootOf(uint256 tokenId) view returns(bytes32)
func (_Registry *RegistrySession) CommitmentRootOf(tokenId *big.Int) ([32]byte, error) {
	return _Registry.Contract.CommitmentRootOf(&_Registry.CallOpts, tokenId)
}

// CommitmentRootOf is a free data retrieval call binding the contract method 0x8701d70d.
//
// Solidity: function commitmentRootOf(uint256 tokenId) view returns(bytes32)
func (_Registry *RegistryCallerSession) CommitmentRootOf(tokenId *big.Int) ([32]byte, error) {
	return _Registry.Contract.CommitmentRootOf(&_Registry.CallOpts, tokenId)
}

// IsMinted is a free data retrieval call binding the contract method 0xf9f2a7ce.
//
// Solidity: function isMinted(address node) view returns(bool)
func (_Registry *RegistryCaller) IsMinted(opts *bind.CallOpts, node common.Address) (bool, error) {
	var out []interface{}
	err := _Registry.contract.Call(opts, &out, "isMinted", node)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsMinted is a free data retrieval call binding the contract method 0xf9f2a7ce.
//
// Solidity: function isMinted(address node) view returns(bool)
func (_Registry *RegistrySession) IsMinted(node common.Address) (bool, error) {
	return _Registry.Contract.IsMinted(&_Registry.CallOpts, node)
}

// IsMinted is a free data retrieval call binding the contract method 0xf9f2a7ce.
//
// Solidity: function isMinted(address node) view returns(bool)
func (_Registry *RegistryCallerSession) IsMinted(node common.Address) (bool, error) {
	return _Registry.Contract.IsMinted(&_Registry.CallOpts, node)
}

// NodeOf is a free data retrieval call binding the contract method 0xa67aa194.
//
// Solidity: function nodeOf(uint256 tokenId) view returns(address)
func (_Registry *RegistryCaller) NodeOf(opts *bind.CallOpts, tokenId *big.Int) (common.Address, error) {
	var out []interface{}
	err := _Registry.contract.Call(opts, &out, "nodeOf", tokenId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NodeOf is a free data retrieval call binding the contract method 0xa67aa194.
//
// Solidity: function nodeOf(uint256 tokenId) view returns(address)
func (_Registry *RegistrySession) NodeOf(tokenId *big.Int) (common.Address, error) {
	return _Registry.Contract.NodeOf(&_Registry.CallOpts, tokenId)
}

// NodeOf is a free data retrieval call binding the contract method 0xa67aa194.
//
// Solidity: function nodeOf(uint256 tokenId) view returns(address)
func (_Registry *RegistryCallerSession) NodeOf(tokenId *big.Int) (common.Address, error) {
	return _Registry.Contract.NodeOf(&_Registry.CallOpts, tokenId)
}

// StealthMetaAddressOf is a free data retrieval call binding the contract method 0x2879f289.
//
// Solidity: function stealthMetaAddressOf(uint256 tokenId) view returns(bytes)
func (_Registry *RegistryCaller) StealthMetaAddressOf(opts *bind.CallOpts, tokenId *big.Int) ([]byte, error) {
	var out []interface{}
	err := _Registry.contract.Call(opts, &out, "stealthMetaAddressOf", tokenId)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// StealthMetaAddressOf is a free data retrieval call binding the contract method 0x2879f289.
//
// Solidity: function stealthMetaAddressOf(uint256 tokenId) view returns(bytes)
func (_Registry *RegistrySession) StealthMetaAddressOf(tokenId *big.Int) ([]byte, error) {
	return _Registry.Contract.StealthMetaAddressOf(&_Registry.CallOpts, tokenId)
}

// StealthMetaAddressOf is a free data retrieval call binding the contract method 0x2879f289.
//
// Solidity: function stealthMetaAddressOf(uint256 tokenId) view returns(bytes)
func (_Registry *RegistryCallerSession) StealthMetaAddressOf(tokenId *big.Int) ([]byte, error) {
	return _Registry.Contract.StealthMetaAddressOf(&_Registry.CallOpts, tokenId)
}

// TokenOf is a free data retrieval call binding the contract method 0x42ec38e2.
//
// Solidity: function tokenOf(address node) view returns(uint256)
func (_Registry *RegistryCaller) TokenOf(opts *bind.CallOpts, node common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Registry.contract.Call(opts, &out, "tokenOf", node)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenOf is a free data retrieval call binding the contract method 0x42ec38e2.
//
// Solidity: function tokenOf(address node) view returns(uint256)
func (_Registry *RegistrySession) TokenOf(node common.Address) (*big.Int, error) {
	return _Registry.Contract.TokenOf(&_Registry.CallOpts, node)
}

// TokenOf is a free data retrieval call binding the contract method 0x42ec38e2.
//
// Solidity: function tokenOf(address node) view returns(uint256)
func (_Registry *RegistryCallerSession) TokenOf(node common.Address) (*big.Int, error) {
	return _Registry.Contract.TokenOf(&_Registry.CallOpts, node)
}

// BurnIdentity is a paid mutator transaction binding the contract method 0xc5d56ec7.
//
// Solidity: function burnIdentity(uint256 tokenId) returns()
func (_Registry *RegistryTransactor) BurnIdentity(opts *bind.TransactOpts, tokenId *big.Int) (*types.Transaction, error) {
	return _Registry.contract.Transact(opts, "burnIdentity", tokenId)
}

// BurnIdentity is a paid mutator transaction binding the contract method 0xc5d56ec7.
//
// Solidity: function burnIdentity(uint256 tokenId) returns()
func (_Registry *RegistrySession) BurnIdentity(tokenId *big.Int) (*types.Transaction, error) {
	return _Registry.Contract.BurnIdentity(&_Registry.TransactOpts, tokenId)
}

// BurnIdentity is a paid mutator transaction binding the contract method 0xc5d56ec7.
//
// Solidity: function burnIdentity(uint256 tokenId) returns()
func (_Registry *RegistryTransactorSession) BurnIdentity(tokenId *big.Int) (*types.Transaction, error) {
	return _Registry.Contract.BurnIdentity(&_Registry.TransactOpts, tokenId)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address safe) returns()
func (_Registry *RegistryTransactor) Initialize(opts *bind.TransactOpts, safe common.Address) (*types.Transaction, error) {
	return _Registry.contract.Transact(opts, "initialize", safe)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address safe) returns()
func (_Registry *RegistrySession) Initialize(safe common.Address) (*types.Transaction, error) {
	return _Registry.Contract.Initialize(&_Registry.TransactOpts, safe)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address safe) returns()
func (_Registry *RegistryTransactorSession) Initialize(safe common.Address) (*types.Transaction, error) {
	return _Registry.Contract.Initialize(&_Registry.TransactOpts, safe)
}

// MintIdentity is a paid mutator transaction binding the contract method 0x33fc45c5.
//
// Solidity: function mintIdentity(address node, bytes32 donationProof) returns(uint256 tokenId)
func (_Registry *RegistryTransactor) MintIdentity(opts *bind.TransactOpts, node common.Address, donationProof [32]byte) (*types.Transaction, error) {
	return _Registry.contract.Transact(opts, "mintIdentity", node, donationProof)
}

// MintIdentity is a paid mutator transaction binding the contract method 0x33fc45c5.
//
// Solidity: function mintIdentity(address node, bytes32 donationProof) returns(uint256 tokenId)
func (_Registry *RegistrySession) MintIdentity(node common.Address, donationProof [32]byte) (*types.Transaction, error) {
	return _Registry.Contract.MintIdentity(&_Registry.TransactOpts, node, donationProof)
}

// MintIdentity is a paid mutator transaction binding the contract method 0x33fc45c5.
//
// Solidity: function mintIdentity(address node, bytes32 donationProof) returns(uint256 tokenId)
func (_Registry *RegistryTransactorSession) MintIdentity(node common.Address, donationProof [32]byte) (*types.Transaction, error) {
	return _Registry.Contract.MintIdentity(&_Registry.TransactOpts, node, donationProof)
}

// SetCommitmentRoot is a paid mutator transaction binding the contract method 0x21510eaa.
//
// Solidity: function setCommitmentRoot(uint256 tokenId, bytes32 root) returns()
func (_Registry *RegistryTransactor) SetCommitmentRoot(opts *bind.TransactOpts, tokenId *big.Int, root [32]byte) (*types.Transaction, error) {
	return _Registry.contract.Transact(opts, "setCommitmentRoot", tokenId, root)
}

// SetCommitmentRoot is a paid mutator transaction binding the contract method 0x21510eaa.
//
// Solidity: function setCommitmentRoot(uint256 tokenId, bytes32 root) returns()
func (_Registry *RegistrySession) SetCommitmentRoot(tokenId *big.Int, root [32]byte) (*types.Transaction, error) {
	return _Registry.Contract.SetCommitmentRoot(&_Registry.TransactOpts, tokenId, root)
}

// SetCommitmentRoot is a paid mutator transaction binding the contract method 0x21510eaa.
//
// Solidity: function setCommitmentRoot(uint256 tokenId, bytes32 root) returns()
func (_Registry *RegistryTransactorSession) SetCommitmentRoot(tokenId *big.Int, root [32]byte) (*types.Transaction, error) {
	return _Registry.Contract.SetCommitmentRoot(&_Registry.TransactOpts, tokenId, root)
}

// SetStealthMetaAddress is a paid mutator transaction binding the contract method 0xec491679.
//
// Solidity: function setStealthMetaAddress(uint256 tokenId, bytes meta) returns()
func (_Registry *RegistryTransactor) SetStealthMetaAddress(opts *bind.TransactOpts, tokenId *big.Int, meta []byte) (*types.Transaction, error) {
	return _Registry.contract.Transact(opts, "setStealthMetaAddress", tokenId, meta)
}

// SetStealthMetaAddress is a paid mutator transaction binding the contract method 0xec491679.
//
// Solidity: function setStealthMetaAddress(uint256 tokenId, bytes meta) returns()
func (_Registry *RegistrySession) SetStealthMetaAddress(tokenId *big.Int, meta []byte) (*types.Transaction, error) {
	return _Registry.Contract.SetStealthMetaAddress(&_Registry.TransactOpts, tokenId, meta)
}

// SetStealthMetaAddress is a paid mutator transaction binding the contract method 0xec491679.
//
// Solidity: function setStealthMetaAddress(uint256 tokenId, bytes meta) returns()
func (_Registry *RegistryTransactorSession) SetStealthMetaAddress(tokenId *big.Int, meta []byte) (*types.Transaction, error) {
	return _Registry.Contract.SetStealthMetaAddress(&_Registry.TransactOpts, tokenId, meta)
}

// RegistryIdentityBurnedIterator is returned from FilterIdentityBurned and is used to iterate over the raw logs and unpacked data for IdentityBurned events raised by the Registry contract.
type RegistryIdentityBurnedIterator struct {
	Event *RegistryIdentityBurned // Event containing the contract specifics and raw log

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
func (it *RegistryIdentityBurnedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RegistryIdentityBurned)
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
		it.Event = new(RegistryIdentityBurned)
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
func (it *RegistryIdentityBurnedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RegistryIdentityBurnedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RegistryIdentityBurned represents a IdentityBurned event raised by the Registry contract.
type RegistryIdentityBurned struct {
	Node    common.Address
	TokenId *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterIdentityBurned is a free log retrieval operation binding the contract event 0x2bc755544d00724e3e0a554cdee31d8f33fecc351cfeee92ab6c52fa6785f7b6.
//
// Solidity: event IdentityBurned(address indexed node, uint256 indexed tokenId)
func (_Registry *RegistryFilterer) FilterIdentityBurned(opts *bind.FilterOpts, node []common.Address, tokenId []*big.Int) (*RegistryIdentityBurnedIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _Registry.contract.FilterLogs(opts, "IdentityBurned", nodeRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &RegistryIdentityBurnedIterator{contract: _Registry.contract, event: "IdentityBurned", logs: logs, sub: sub}, nil
}

// WatchIdentityBurned is a free log subscription operation binding the contract event 0x2bc755544d00724e3e0a554cdee31d8f33fecc351cfeee92ab6c52fa6785f7b6.
//
// Solidity: event IdentityBurned(address indexed node, uint256 indexed tokenId)
func (_Registry *RegistryFilterer) WatchIdentityBurned(opts *bind.WatchOpts, sink chan<- *RegistryIdentityBurned, node []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _Registry.contract.WatchLogs(opts, "IdentityBurned", nodeRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RegistryIdentityBurned)
				if err := _Registry.contract.UnpackLog(event, "IdentityBurned", log); err != nil {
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

// ParseIdentityBurned is a log parse operation binding the contract event 0x2bc755544d00724e3e0a554cdee31d8f33fecc351cfeee92ab6c52fa6785f7b6.
//
// Solidity: event IdentityBurned(address indexed node, uint256 indexed tokenId)
func (_Registry *RegistryFilterer) ParseIdentityBurned(log types.Log) (*RegistryIdentityBurned, error) {
	event := new(RegistryIdentityBurned)
	if err := _Registry.contract.UnpackLog(event, "IdentityBurned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RegistryIdentityMintedIterator is returned from FilterIdentityMinted and is used to iterate over the raw logs and unpacked data for IdentityMinted events raised by the Registry contract.
type RegistryIdentityMintedIterator struct {
	Event *RegistryIdentityMinted // Event containing the contract specifics and raw log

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
func (it *RegistryIdentityMintedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RegistryIdentityMinted)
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
		it.Event = new(RegistryIdentityMinted)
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
func (it *RegistryIdentityMintedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RegistryIdentityMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RegistryIdentityMinted represents a IdentityMinted event raised by the Registry contract.
type RegistryIdentityMinted struct {
	Node    common.Address
	TokenId *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterIdentityMinted is a free log retrieval operation binding the contract event 0xaf62702571aa2959cc884d2d2f058f2dde9f91f8cb7b5a5c62887ec1aef856e7.
//
// Solidity: event IdentityMinted(address indexed node, uint256 indexed tokenId)
func (_Registry *RegistryFilterer) FilterIdentityMinted(opts *bind.FilterOpts, node []common.Address, tokenId []*big.Int) (*RegistryIdentityMintedIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _Registry.contract.FilterLogs(opts, "IdentityMinted", nodeRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &RegistryIdentityMintedIterator{contract: _Registry.contract, event: "IdentityMinted", logs: logs, sub: sub}, nil
}

// WatchIdentityMinted is a free log subscription operation binding the contract event 0xaf62702571aa2959cc884d2d2f058f2dde9f91f8cb7b5a5c62887ec1aef856e7.
//
// Solidity: event IdentityMinted(address indexed node, uint256 indexed tokenId)
func (_Registry *RegistryFilterer) WatchIdentityMinted(opts *bind.WatchOpts, sink chan<- *RegistryIdentityMinted, node []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _Registry.contract.WatchLogs(opts, "IdentityMinted", nodeRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RegistryIdentityMinted)
				if err := _Registry.contract.UnpackLog(event, "IdentityMinted", log); err != nil {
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

// ParseIdentityMinted is a log parse operation binding the contract event 0xaf62702571aa2959cc884d2d2f058f2dde9f91f8cb7b5a5c62887ec1aef856e7.
//
// Solidity: event IdentityMinted(address indexed node, uint256 indexed tokenId)
func (_Registry *RegistryFilterer) ParseIdentityMinted(log types.Log) (*RegistryIdentityMinted, error) {
	event := new(RegistryIdentityMinted)
	if err := _Registry.contract.UnpackLog(event, "IdentityMinted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
