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
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"AUDIT_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DEFAULT_BURN_THRESHOLD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"GENESIS_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"HEAVY_DEFAULT_SEVERITY_BPS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"int16\",\"internalType\":\"int16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MAX_POOL_TAX_BPS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ORCHESTRATOR_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"SOLO_REP_CAP\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"int256\",\"internalType\":\"int256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADER_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADE_INTERFACE_VERSION\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"addDonationCredit\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"bootstrapGenesis\",\"inputs\":[{\"name\":\"founder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"premineEarnedScore\",\"type\":\"int256\",\"internalType\":\"int256\"},{\"name\":\"premineDonatedWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"consumeCredit\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"debtor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"creditPolicies\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"perNodeMaxWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"totalExposureWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"debtWei\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"debtor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"defaultCount\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"effectiveReputationCap\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"int256\",\"internalType\":\"int256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"genesisDone\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"safe\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"registry_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"minDonationWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"joinPool\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"leavePool\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"minIdentityCreationDonationWei\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"onAuditOutcome\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"pass\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"severityBps\",\"type\":\"int16\",\"internalType\":\"int16\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"outstandingExposure\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"poolOf\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"poolTaxBps\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pools\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"taxBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"tier\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"kycRequired\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"totalStake\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"volume\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proxiableUUID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registerPool\",\"inputs\":[{\"name\":\"taxBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"kycRequired\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"registry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"callerConfirmation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"repayCredit\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"debtor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"reputations\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"earnedScore\",\"type\":\"int256\",\"internalType\":\"int256\"},{\"name\":\"donatedVerified\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"poolEndorsement\",\"type\":\"int256\",\"internalType\":\"int256\"},{\"name\":\"defaultCount\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setPerClientCredit\",\"inputs\":[{\"name\":\"perNodeMaxWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"totalExposureWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"soloRepCapWei\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"updateMinIdentityCreationDonation\",\"inputs\":[{\"name\":\"newMinWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updateSoloRepCap\",\"inputs\":[{\"name\":\"newCapWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeToAndCall\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"event\",\"name\":\"CreditExtended\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"debtor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CreditPolicySet\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"perNodeMaxWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"totalExposureWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CreditRepaid\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"debtor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"DonationCredited\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"GenesisBootstrapped\",\"inputs\":[{\"name\":\"founder\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"premineEarnedScore\",\"type\":\"int256\",\"indexed\":false,\"internalType\":\"int256\"},{\"name\":\"premineDonatedWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"IdentityBurnTriggered\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MinDonationUpdated\",\"inputs\":[{\"name\":\"oldMinWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"newMinWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolJoined\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"poolId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolLeft\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"poolId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolRegistered\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"operator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"taxBps\",\"type\":\"uint16\",\"indexed\":false,\"internalType\":\"uint16\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RepUpdated\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newEarnedScore\",\"type\":\"int256\",\"indexed\":false,\"internalType\":\"int256\"},{\"name\":\"newDefaultCount\",\"type\":\"uint32\",\"indexed\":false,\"internalType\":\"uint32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SoloRepCapUpdated\",\"inputs\":[{\"name\":\"oldCapWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"newCapWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Upgraded\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AccessControlBadConfirmation\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AccessControlUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"neededRole\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"AddressEmptyCode\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"AlreadyInPool\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"poolId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"ERC1967InvalidImplementation\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC1967NonPayable\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"FailedCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"GenesisAlreadyDone\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InsufficientDebt\",\"inputs\":[{\"name\":\"creditor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"debtor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"outstanding\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"requested\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InvalidCreditPolicy\",\"inputs\":[{\"name\":\"perNodeMaxWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"totalExposureWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInPool\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"PoolTaxTooHigh\",\"inputs\":[{\"name\":\"taxBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]},{\"type\":\"error\",\"name\":\"SybilFloorViolation\",\"inputs\":[{\"name\":\"perNodeMaxWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minDonationWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"UUPSUnauthorizedCallContext\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UUPSUnsupportedProxiableUUID\",\"inputs\":[{\"name\":\"slot\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"UnknownPool\",\"inputs\":[{\"name\":\"poolId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}]",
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

// AUDITROLE is a free data retrieval call binding the contract method 0x503642bb.
//
// Solidity: function AUDIT_ROLE() view returns(bytes32)
func (_Federation *FederationCaller) AUDITROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "AUDIT_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// AUDITROLE is a free data retrieval call binding the contract method 0x503642bb.
//
// Solidity: function AUDIT_ROLE() view returns(bytes32)
func (_Federation *FederationSession) AUDITROLE() ([32]byte, error) {
	return _Federation.Contract.AUDITROLE(&_Federation.CallOpts)
}

// AUDITROLE is a free data retrieval call binding the contract method 0x503642bb.
//
// Solidity: function AUDIT_ROLE() view returns(bytes32)
func (_Federation *FederationCallerSession) AUDITROLE() ([32]byte, error) {
	return _Federation.Contract.AUDITROLE(&_Federation.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Federation *FederationCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Federation *FederationSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Federation.Contract.DEFAULTADMINROLE(&_Federation.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Federation *FederationCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Federation.Contract.DEFAULTADMINROLE(&_Federation.CallOpts)
}

// DEFAULTBURNTHRESHOLD is a free data retrieval call binding the contract method 0x349ff567.
//
// Solidity: function DEFAULT_BURN_THRESHOLD() view returns(uint32)
func (_Federation *FederationCaller) DEFAULTBURNTHRESHOLD(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "DEFAULT_BURN_THRESHOLD")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// DEFAULTBURNTHRESHOLD is a free data retrieval call binding the contract method 0x349ff567.
//
// Solidity: function DEFAULT_BURN_THRESHOLD() view returns(uint32)
func (_Federation *FederationSession) DEFAULTBURNTHRESHOLD() (uint32, error) {
	return _Federation.Contract.DEFAULTBURNTHRESHOLD(&_Federation.CallOpts)
}

// DEFAULTBURNTHRESHOLD is a free data retrieval call binding the contract method 0x349ff567.
//
// Solidity: function DEFAULT_BURN_THRESHOLD() view returns(uint32)
func (_Federation *FederationCallerSession) DEFAULTBURNTHRESHOLD() (uint32, error) {
	return _Federation.Contract.DEFAULTBURNTHRESHOLD(&_Federation.CallOpts)
}

// GENESISROLE is a free data retrieval call binding the contract method 0x055860e9.
//
// Solidity: function GENESIS_ROLE() view returns(bytes32)
func (_Federation *FederationCaller) GENESISROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "GENESIS_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GENESISROLE is a free data retrieval call binding the contract method 0x055860e9.
//
// Solidity: function GENESIS_ROLE() view returns(bytes32)
func (_Federation *FederationSession) GENESISROLE() ([32]byte, error) {
	return _Federation.Contract.GENESISROLE(&_Federation.CallOpts)
}

// GENESISROLE is a free data retrieval call binding the contract method 0x055860e9.
//
// Solidity: function GENESIS_ROLE() view returns(bytes32)
func (_Federation *FederationCallerSession) GENESISROLE() ([32]byte, error) {
	return _Federation.Contract.GENESISROLE(&_Federation.CallOpts)
}

// HEAVYDEFAULTSEVERITYBPS is a free data retrieval call binding the contract method 0x0a677d72.
//
// Solidity: function HEAVY_DEFAULT_SEVERITY_BPS() view returns(int16)
func (_Federation *FederationCaller) HEAVYDEFAULTSEVERITYBPS(opts *bind.CallOpts) (int16, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "HEAVY_DEFAULT_SEVERITY_BPS")

	if err != nil {
		return *new(int16), err
	}

	out0 := *abi.ConvertType(out[0], new(int16)).(*int16)

	return out0, err

}

// HEAVYDEFAULTSEVERITYBPS is a free data retrieval call binding the contract method 0x0a677d72.
//
// Solidity: function HEAVY_DEFAULT_SEVERITY_BPS() view returns(int16)
func (_Federation *FederationSession) HEAVYDEFAULTSEVERITYBPS() (int16, error) {
	return _Federation.Contract.HEAVYDEFAULTSEVERITYBPS(&_Federation.CallOpts)
}

// HEAVYDEFAULTSEVERITYBPS is a free data retrieval call binding the contract method 0x0a677d72.
//
// Solidity: function HEAVY_DEFAULT_SEVERITY_BPS() view returns(int16)
func (_Federation *FederationCallerSession) HEAVYDEFAULTSEVERITYBPS() (int16, error) {
	return _Federation.Contract.HEAVYDEFAULTSEVERITYBPS(&_Federation.CallOpts)
}

// MAXPOOLTAXBPS is a free data retrieval call binding the contract method 0xd71ebf05.
//
// Solidity: function MAX_POOL_TAX_BPS() view returns(uint16)
func (_Federation *FederationCaller) MAXPOOLTAXBPS(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "MAX_POOL_TAX_BPS")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// MAXPOOLTAXBPS is a free data retrieval call binding the contract method 0xd71ebf05.
//
// Solidity: function MAX_POOL_TAX_BPS() view returns(uint16)
func (_Federation *FederationSession) MAXPOOLTAXBPS() (uint16, error) {
	return _Federation.Contract.MAXPOOLTAXBPS(&_Federation.CallOpts)
}

// MAXPOOLTAXBPS is a free data retrieval call binding the contract method 0xd71ebf05.
//
// Solidity: function MAX_POOL_TAX_BPS() view returns(uint16)
func (_Federation *FederationCallerSession) MAXPOOLTAXBPS() (uint16, error) {
	return _Federation.Contract.MAXPOOLTAXBPS(&_Federation.CallOpts)
}

// ORCHESTRATORROLE is a free data retrieval call binding the contract method 0x09e0a34f.
//
// Solidity: function ORCHESTRATOR_ROLE() view returns(bytes32)
func (_Federation *FederationCaller) ORCHESTRATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "ORCHESTRATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ORCHESTRATORROLE is a free data retrieval call binding the contract method 0x09e0a34f.
//
// Solidity: function ORCHESTRATOR_ROLE() view returns(bytes32)
func (_Federation *FederationSession) ORCHESTRATORROLE() ([32]byte, error) {
	return _Federation.Contract.ORCHESTRATORROLE(&_Federation.CallOpts)
}

// ORCHESTRATORROLE is a free data retrieval call binding the contract method 0x09e0a34f.
//
// Solidity: function ORCHESTRATOR_ROLE() view returns(bytes32)
func (_Federation *FederationCallerSession) ORCHESTRATORROLE() ([32]byte, error) {
	return _Federation.Contract.ORCHESTRATORROLE(&_Federation.CallOpts)
}

// SOLOREPCAP is a free data retrieval call binding the contract method 0x7e67fc0b.
//
// Solidity: function SOLO_REP_CAP() view returns(int256)
func (_Federation *FederationCaller) SOLOREPCAP(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "SOLO_REP_CAP")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SOLOREPCAP is a free data retrieval call binding the contract method 0x7e67fc0b.
//
// Solidity: function SOLO_REP_CAP() view returns(int256)
func (_Federation *FederationSession) SOLOREPCAP() (*big.Int, error) {
	return _Federation.Contract.SOLOREPCAP(&_Federation.CallOpts)
}

// SOLOREPCAP is a free data retrieval call binding the contract method 0x7e67fc0b.
//
// Solidity: function SOLO_REP_CAP() view returns(int256)
func (_Federation *FederationCallerSession) SOLOREPCAP() (*big.Int, error) {
	return _Federation.Contract.SOLOREPCAP(&_Federation.CallOpts)
}

// UPGRADERROLE is a free data retrieval call binding the contract method 0xf72c0d8b.
//
// Solidity: function UPGRADER_ROLE() view returns(bytes32)
func (_Federation *FederationCaller) UPGRADERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "UPGRADER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// UPGRADERROLE is a free data retrieval call binding the contract method 0xf72c0d8b.
//
// Solidity: function UPGRADER_ROLE() view returns(bytes32)
func (_Federation *FederationSession) UPGRADERROLE() ([32]byte, error) {
	return _Federation.Contract.UPGRADERROLE(&_Federation.CallOpts)
}

// UPGRADERROLE is a free data retrieval call binding the contract method 0xf72c0d8b.
//
// Solidity: function UPGRADER_ROLE() view returns(bytes32)
func (_Federation *FederationCallerSession) UPGRADERROLE() ([32]byte, error) {
	return _Federation.Contract.UPGRADERROLE(&_Federation.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Federation *FederationCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Federation *FederationSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _Federation.Contract.UPGRADEINTERFACEVERSION(&_Federation.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Federation *FederationCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _Federation.Contract.UPGRADEINTERFACEVERSION(&_Federation.CallOpts)
}

// CreditPolicies is a free data retrieval call binding the contract method 0xf7214169.
//
// Solidity: function creditPolicies(address creditor) view returns(uint256 perNodeMaxWei, uint256 totalExposureWei)
func (_Federation *FederationCaller) CreditPolicies(opts *bind.CallOpts, creditor common.Address) (struct {
	PerNodeMaxWei    *big.Int
	TotalExposureWei *big.Int
}, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "creditPolicies", creditor)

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
// Solidity: function creditPolicies(address creditor) view returns(uint256 perNodeMaxWei, uint256 totalExposureWei)
func (_Federation *FederationSession) CreditPolicies(creditor common.Address) (struct {
	PerNodeMaxWei    *big.Int
	TotalExposureWei *big.Int
}, error) {
	return _Federation.Contract.CreditPolicies(&_Federation.CallOpts, creditor)
}

// CreditPolicies is a free data retrieval call binding the contract method 0xf7214169.
//
// Solidity: function creditPolicies(address creditor) view returns(uint256 perNodeMaxWei, uint256 totalExposureWei)
func (_Federation *FederationCallerSession) CreditPolicies(creditor common.Address) (struct {
	PerNodeMaxWei    *big.Int
	TotalExposureWei *big.Int
}, error) {
	return _Federation.Contract.CreditPolicies(&_Federation.CallOpts, creditor)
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

// GenesisDone is a free data retrieval call binding the contract method 0x0235dfde.
//
// Solidity: function genesisDone() view returns(bool)
func (_Federation *FederationCaller) GenesisDone(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "genesisDone")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GenesisDone is a free data retrieval call binding the contract method 0x0235dfde.
//
// Solidity: function genesisDone() view returns(bool)
func (_Federation *FederationSession) GenesisDone() (bool, error) {
	return _Federation.Contract.GenesisDone(&_Federation.CallOpts)
}

// GenesisDone is a free data retrieval call binding the contract method 0x0235dfde.
//
// Solidity: function genesisDone() view returns(bool)
func (_Federation *FederationCallerSession) GenesisDone() (bool, error) {
	return _Federation.Contract.GenesisDone(&_Federation.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Federation *FederationCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Federation *FederationSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Federation.Contract.GetRoleAdmin(&_Federation.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Federation *FederationCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Federation.Contract.GetRoleAdmin(&_Federation.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Federation *FederationCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Federation *FederationSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Federation.Contract.HasRole(&_Federation.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Federation *FederationCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Federation.Contract.HasRole(&_Federation.CallOpts, role, account)
}

// MinIdentityCreationDonationWei is a free data retrieval call binding the contract method 0x72b9e00f.
//
// Solidity: function minIdentityCreationDonationWei() view returns(uint256)
func (_Federation *FederationCaller) MinIdentityCreationDonationWei(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "minIdentityCreationDonationWei")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinIdentityCreationDonationWei is a free data retrieval call binding the contract method 0x72b9e00f.
//
// Solidity: function minIdentityCreationDonationWei() view returns(uint256)
func (_Federation *FederationSession) MinIdentityCreationDonationWei() (*big.Int, error) {
	return _Federation.Contract.MinIdentityCreationDonationWei(&_Federation.CallOpts)
}

// MinIdentityCreationDonationWei is a free data retrieval call binding the contract method 0x72b9e00f.
//
// Solidity: function minIdentityCreationDonationWei() view returns(uint256)
func (_Federation *FederationCallerSession) MinIdentityCreationDonationWei() (*big.Int, error) {
	return _Federation.Contract.MinIdentityCreationDonationWei(&_Federation.CallOpts)
}

// OutstandingExposure is a free data retrieval call binding the contract method 0xd1835786.
//
// Solidity: function outstandingExposure(address creditor) view returns(uint256)
func (_Federation *FederationCaller) OutstandingExposure(opts *bind.CallOpts, creditor common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "outstandingExposure", creditor)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OutstandingExposure is a free data retrieval call binding the contract method 0xd1835786.
//
// Solidity: function outstandingExposure(address creditor) view returns(uint256)
func (_Federation *FederationSession) OutstandingExposure(creditor common.Address) (*big.Int, error) {
	return _Federation.Contract.OutstandingExposure(&_Federation.CallOpts, creditor)
}

// OutstandingExposure is a free data retrieval call binding the contract method 0xd1835786.
//
// Solidity: function outstandingExposure(address creditor) view returns(uint256)
func (_Federation *FederationCallerSession) OutstandingExposure(creditor common.Address) (*big.Int, error) {
	return _Federation.Contract.OutstandingExposure(&_Federation.CallOpts, creditor)
}

// PoolOf is a free data retrieval call binding the contract method 0x988b1fa7.
//
// Solidity: function poolOf(address node) view returns(bytes32 poolId)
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
// Solidity: function poolOf(address node) view returns(bytes32 poolId)
func (_Federation *FederationSession) PoolOf(node common.Address) ([32]byte, error) {
	return _Federation.Contract.PoolOf(&_Federation.CallOpts, node)
}

// PoolOf is a free data retrieval call binding the contract method 0x988b1fa7.
//
// Solidity: function poolOf(address node) view returns(bytes32 poolId)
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

// Pools is a free data retrieval call binding the contract method 0xb5217bb4.
//
// Solidity: function pools(bytes32 poolId) view returns(address operator, uint16 taxBps, uint8 tier, bool kycRequired, uint256 totalStake, uint256 volume)
func (_Federation *FederationCaller) Pools(opts *bind.CallOpts, poolId [32]byte) (struct {
	Operator    common.Address
	TaxBps      uint16
	Tier        uint8
	KycRequired bool
	TotalStake  *big.Int
	Volume      *big.Int
}, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "pools", poolId)

	outstruct := new(struct {
		Operator    common.Address
		TaxBps      uint16
		Tier        uint8
		KycRequired bool
		TotalStake  *big.Int
		Volume      *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Operator = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.TaxBps = *abi.ConvertType(out[1], new(uint16)).(*uint16)
	outstruct.Tier = *abi.ConvertType(out[2], new(uint8)).(*uint8)
	outstruct.KycRequired = *abi.ConvertType(out[3], new(bool)).(*bool)
	outstruct.TotalStake = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.Volume = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Pools is a free data retrieval call binding the contract method 0xb5217bb4.
//
// Solidity: function pools(bytes32 poolId) view returns(address operator, uint16 taxBps, uint8 tier, bool kycRequired, uint256 totalStake, uint256 volume)
func (_Federation *FederationSession) Pools(poolId [32]byte) (struct {
	Operator    common.Address
	TaxBps      uint16
	Tier        uint8
	KycRequired bool
	TotalStake  *big.Int
	Volume      *big.Int
}, error) {
	return _Federation.Contract.Pools(&_Federation.CallOpts, poolId)
}

// Pools is a free data retrieval call binding the contract method 0xb5217bb4.
//
// Solidity: function pools(bytes32 poolId) view returns(address operator, uint16 taxBps, uint8 tier, bool kycRequired, uint256 totalStake, uint256 volume)
func (_Federation *FederationCallerSession) Pools(poolId [32]byte) (struct {
	Operator    common.Address
	TaxBps      uint16
	Tier        uint8
	KycRequired bool
	TotalStake  *big.Int
	Volume      *big.Int
}, error) {
	return _Federation.Contract.Pools(&_Federation.CallOpts, poolId)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Federation *FederationCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Federation *FederationSession) ProxiableUUID() ([32]byte, error) {
	return _Federation.Contract.ProxiableUUID(&_Federation.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Federation *FederationCallerSession) ProxiableUUID() ([32]byte, error) {
	return _Federation.Contract.ProxiableUUID(&_Federation.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Federation *FederationCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Federation *FederationSession) Registry() (common.Address, error) {
	return _Federation.Contract.Registry(&_Federation.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Federation *FederationCallerSession) Registry() (common.Address, error) {
	return _Federation.Contract.Registry(&_Federation.CallOpts)
}

// Reputations is a free data retrieval call binding the contract method 0x06fa15a7.
//
// Solidity: function reputations(address node) view returns(int256 earnedScore, uint256 donatedVerified, int256 poolEndorsement, uint32 defaultCount)
func (_Federation *FederationCaller) Reputations(opts *bind.CallOpts, node common.Address) (struct {
	EarnedScore     *big.Int
	DonatedVerified *big.Int
	PoolEndorsement *big.Int
	DefaultCount    uint32
}, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "reputations", node)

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
// Solidity: function reputations(address node) view returns(int256 earnedScore, uint256 donatedVerified, int256 poolEndorsement, uint32 defaultCount)
func (_Federation *FederationSession) Reputations(node common.Address) (struct {
	EarnedScore     *big.Int
	DonatedVerified *big.Int
	PoolEndorsement *big.Int
	DefaultCount    uint32
}, error) {
	return _Federation.Contract.Reputations(&_Federation.CallOpts, node)
}

// Reputations is a free data retrieval call binding the contract method 0x06fa15a7.
//
// Solidity: function reputations(address node) view returns(int256 earnedScore, uint256 donatedVerified, int256 poolEndorsement, uint32 defaultCount)
func (_Federation *FederationCallerSession) Reputations(node common.Address) (struct {
	EarnedScore     *big.Int
	DonatedVerified *big.Int
	PoolEndorsement *big.Int
	DefaultCount    uint32
}, error) {
	return _Federation.Contract.Reputations(&_Federation.CallOpts, node)
}

// SoloRepCapWei is a free data retrieval call binding the contract method 0xc33f9a23.
//
// Solidity: function soloRepCapWei() view returns(uint256)
func (_Federation *FederationCaller) SoloRepCapWei(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "soloRepCapWei")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SoloRepCapWei is a free data retrieval call binding the contract method 0xc33f9a23.
//
// Solidity: function soloRepCapWei() view returns(uint256)
func (_Federation *FederationSession) SoloRepCapWei() (*big.Int, error) {
	return _Federation.Contract.SoloRepCapWei(&_Federation.CallOpts)
}

// SoloRepCapWei is a free data retrieval call binding the contract method 0xc33f9a23.
//
// Solidity: function soloRepCapWei() view returns(uint256)
func (_Federation *FederationCallerSession) SoloRepCapWei() (*big.Int, error) {
	return _Federation.Contract.SoloRepCapWei(&_Federation.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Federation *FederationCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Federation.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Federation *FederationSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Federation.Contract.SupportsInterface(&_Federation.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Federation *FederationCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Federation.Contract.SupportsInterface(&_Federation.CallOpts, interfaceId)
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

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Federation *FederationTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Federation *FederationSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Federation.Contract.GrantRole(&_Federation.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Federation *FederationTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Federation.Contract.GrantRole(&_Federation.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0x1794bb3c.
//
// Solidity: function initialize(address safe, address registry_, uint256 minDonationWei) returns()
func (_Federation *FederationTransactor) Initialize(opts *bind.TransactOpts, safe common.Address, registry_ common.Address, minDonationWei *big.Int) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "initialize", safe, registry_, minDonationWei)
}

// Initialize is a paid mutator transaction binding the contract method 0x1794bb3c.
//
// Solidity: function initialize(address safe, address registry_, uint256 minDonationWei) returns()
func (_Federation *FederationSession) Initialize(safe common.Address, registry_ common.Address, minDonationWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.Initialize(&_Federation.TransactOpts, safe, registry_, minDonationWei)
}

// Initialize is a paid mutator transaction binding the contract method 0x1794bb3c.
//
// Solidity: function initialize(address safe, address registry_, uint256 minDonationWei) returns()
func (_Federation *FederationTransactorSession) Initialize(safe common.Address, registry_ common.Address, minDonationWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.Initialize(&_Federation.TransactOpts, safe, registry_, minDonationWei)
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
// Solidity: function onAuditOutcome(bytes32 , address worker, bool pass, int16 severityBps) returns()
func (_Federation *FederationTransactor) OnAuditOutcome(opts *bind.TransactOpts, arg0 [32]byte, worker common.Address, pass bool, severityBps int16) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "onAuditOutcome", arg0, worker, pass, severityBps)
}

// OnAuditOutcome is a paid mutator transaction binding the contract method 0x126af5dc.
//
// Solidity: function onAuditOutcome(bytes32 , address worker, bool pass, int16 severityBps) returns()
func (_Federation *FederationSession) OnAuditOutcome(arg0 [32]byte, worker common.Address, pass bool, severityBps int16) (*types.Transaction, error) {
	return _Federation.Contract.OnAuditOutcome(&_Federation.TransactOpts, arg0, worker, pass, severityBps)
}

// OnAuditOutcome is a paid mutator transaction binding the contract method 0x126af5dc.
//
// Solidity: function onAuditOutcome(bytes32 , address worker, bool pass, int16 severityBps) returns()
func (_Federation *FederationTransactorSession) OnAuditOutcome(arg0 [32]byte, worker common.Address, pass bool, severityBps int16) (*types.Transaction, error) {
	return _Federation.Contract.OnAuditOutcome(&_Federation.TransactOpts, arg0, worker, pass, severityBps)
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

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Federation *FederationTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Federation *FederationSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Federation.Contract.RenounceRole(&_Federation.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Federation *FederationTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Federation.Contract.RenounceRole(&_Federation.TransactOpts, role, callerConfirmation)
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

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Federation *FederationTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Federation *FederationSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Federation.Contract.RevokeRole(&_Federation.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Federation *FederationTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Federation.Contract.RevokeRole(&_Federation.TransactOpts, role, account)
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

// UpdateMinIdentityCreationDonation is a paid mutator transaction binding the contract method 0xffbb5d9a.
//
// Solidity: function updateMinIdentityCreationDonation(uint256 newMinWei) returns()
func (_Federation *FederationTransactor) UpdateMinIdentityCreationDonation(opts *bind.TransactOpts, newMinWei *big.Int) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "updateMinIdentityCreationDonation", newMinWei)
}

// UpdateMinIdentityCreationDonation is a paid mutator transaction binding the contract method 0xffbb5d9a.
//
// Solidity: function updateMinIdentityCreationDonation(uint256 newMinWei) returns()
func (_Federation *FederationSession) UpdateMinIdentityCreationDonation(newMinWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.UpdateMinIdentityCreationDonation(&_Federation.TransactOpts, newMinWei)
}

// UpdateMinIdentityCreationDonation is a paid mutator transaction binding the contract method 0xffbb5d9a.
//
// Solidity: function updateMinIdentityCreationDonation(uint256 newMinWei) returns()
func (_Federation *FederationTransactorSession) UpdateMinIdentityCreationDonation(newMinWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.UpdateMinIdentityCreationDonation(&_Federation.TransactOpts, newMinWei)
}

// UpdateSoloRepCap is a paid mutator transaction binding the contract method 0xca422ab3.
//
// Solidity: function updateSoloRepCap(uint256 newCapWei) returns()
func (_Federation *FederationTransactor) UpdateSoloRepCap(opts *bind.TransactOpts, newCapWei *big.Int) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "updateSoloRepCap", newCapWei)
}

// UpdateSoloRepCap is a paid mutator transaction binding the contract method 0xca422ab3.
//
// Solidity: function updateSoloRepCap(uint256 newCapWei) returns()
func (_Federation *FederationSession) UpdateSoloRepCap(newCapWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.UpdateSoloRepCap(&_Federation.TransactOpts, newCapWei)
}

// UpdateSoloRepCap is a paid mutator transaction binding the contract method 0xca422ab3.
//
// Solidity: function updateSoloRepCap(uint256 newCapWei) returns()
func (_Federation *FederationTransactorSession) UpdateSoloRepCap(newCapWei *big.Int) (*types.Transaction, error) {
	return _Federation.Contract.UpdateSoloRepCap(&_Federation.TransactOpts, newCapWei)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Federation *FederationTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Federation.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Federation *FederationSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Federation.Contract.UpgradeToAndCall(&_Federation.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Federation *FederationTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Federation.Contract.UpgradeToAndCall(&_Federation.TransactOpts, newImplementation, data)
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

// FederationCreditPolicySetIterator is returned from FilterCreditPolicySet and is used to iterate over the raw logs and unpacked data for CreditPolicySet events raised by the Federation contract.
type FederationCreditPolicySetIterator struct {
	Event *FederationCreditPolicySet // Event containing the contract specifics and raw log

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
func (it *FederationCreditPolicySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationCreditPolicySet)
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
		it.Event = new(FederationCreditPolicySet)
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
func (it *FederationCreditPolicySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationCreditPolicySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationCreditPolicySet represents a CreditPolicySet event raised by the Federation contract.
type FederationCreditPolicySet struct {
	Creditor         common.Address
	PerNodeMaxWei    *big.Int
	TotalExposureWei *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterCreditPolicySet is a free log retrieval operation binding the contract event 0xb8e81b06d5aac675c9f4fcb5581484007757d261b4639c438ad5aa0d3cd0dd9f.
//
// Solidity: event CreditPolicySet(address indexed creditor, uint256 perNodeMaxWei, uint256 totalExposureWei)
func (_Federation *FederationFilterer) FilterCreditPolicySet(opts *bind.FilterOpts, creditor []common.Address) (*FederationCreditPolicySetIterator, error) {

	var creditorRule []interface{}
	for _, creditorItem := range creditor {
		creditorRule = append(creditorRule, creditorItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "CreditPolicySet", creditorRule)
	if err != nil {
		return nil, err
	}
	return &FederationCreditPolicySetIterator{contract: _Federation.contract, event: "CreditPolicySet", logs: logs, sub: sub}, nil
}

// WatchCreditPolicySet is a free log subscription operation binding the contract event 0xb8e81b06d5aac675c9f4fcb5581484007757d261b4639c438ad5aa0d3cd0dd9f.
//
// Solidity: event CreditPolicySet(address indexed creditor, uint256 perNodeMaxWei, uint256 totalExposureWei)
func (_Federation *FederationFilterer) WatchCreditPolicySet(opts *bind.WatchOpts, sink chan<- *FederationCreditPolicySet, creditor []common.Address) (event.Subscription, error) {

	var creditorRule []interface{}
	for _, creditorItem := range creditor {
		creditorRule = append(creditorRule, creditorItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "CreditPolicySet", creditorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationCreditPolicySet)
				if err := _Federation.contract.UnpackLog(event, "CreditPolicySet", log); err != nil {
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

// ParseCreditPolicySet is a log parse operation binding the contract event 0xb8e81b06d5aac675c9f4fcb5581484007757d261b4639c438ad5aa0d3cd0dd9f.
//
// Solidity: event CreditPolicySet(address indexed creditor, uint256 perNodeMaxWei, uint256 totalExposureWei)
func (_Federation *FederationFilterer) ParseCreditPolicySet(log types.Log) (*FederationCreditPolicySet, error) {
	event := new(FederationCreditPolicySet)
	if err := _Federation.contract.UnpackLog(event, "CreditPolicySet", log); err != nil {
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

// FederationDonationCreditedIterator is returned from FilterDonationCredited and is used to iterate over the raw logs and unpacked data for DonationCredited events raised by the Federation contract.
type FederationDonationCreditedIterator struct {
	Event *FederationDonationCredited // Event containing the contract specifics and raw log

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
func (it *FederationDonationCreditedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationDonationCredited)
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
		it.Event = new(FederationDonationCredited)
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
func (it *FederationDonationCreditedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationDonationCreditedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationDonationCredited represents a DonationCredited event raised by the Federation contract.
type FederationDonationCredited struct {
	Node      common.Address
	WeiAmount *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDonationCredited is a free log retrieval operation binding the contract event 0x4726376270c38efdd2aebc1e3407dea4391669e82a16e3f2adaf19704c2079d7.
//
// Solidity: event DonationCredited(address indexed node, uint256 weiAmount)
func (_Federation *FederationFilterer) FilterDonationCredited(opts *bind.FilterOpts, node []common.Address) (*FederationDonationCreditedIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "DonationCredited", nodeRule)
	if err != nil {
		return nil, err
	}
	return &FederationDonationCreditedIterator{contract: _Federation.contract, event: "DonationCredited", logs: logs, sub: sub}, nil
}

// WatchDonationCredited is a free log subscription operation binding the contract event 0x4726376270c38efdd2aebc1e3407dea4391669e82a16e3f2adaf19704c2079d7.
//
// Solidity: event DonationCredited(address indexed node, uint256 weiAmount)
func (_Federation *FederationFilterer) WatchDonationCredited(opts *bind.WatchOpts, sink chan<- *FederationDonationCredited, node []common.Address) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "DonationCredited", nodeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationDonationCredited)
				if err := _Federation.contract.UnpackLog(event, "DonationCredited", log); err != nil {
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

// ParseDonationCredited is a log parse operation binding the contract event 0x4726376270c38efdd2aebc1e3407dea4391669e82a16e3f2adaf19704c2079d7.
//
// Solidity: event DonationCredited(address indexed node, uint256 weiAmount)
func (_Federation *FederationFilterer) ParseDonationCredited(log types.Log) (*FederationDonationCredited, error) {
	event := new(FederationDonationCredited)
	if err := _Federation.contract.UnpackLog(event, "DonationCredited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationGenesisBootstrappedIterator is returned from FilterGenesisBootstrapped and is used to iterate over the raw logs and unpacked data for GenesisBootstrapped events raised by the Federation contract.
type FederationGenesisBootstrappedIterator struct {
	Event *FederationGenesisBootstrapped // Event containing the contract specifics and raw log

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
func (it *FederationGenesisBootstrappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationGenesisBootstrapped)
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
		it.Event = new(FederationGenesisBootstrapped)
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
func (it *FederationGenesisBootstrappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationGenesisBootstrappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationGenesisBootstrapped represents a GenesisBootstrapped event raised by the Federation contract.
type FederationGenesisBootstrapped struct {
	Founder            common.Address
	PremineEarnedScore *big.Int
	PremineDonatedWei  *big.Int
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterGenesisBootstrapped is a free log retrieval operation binding the contract event 0x2b43237ad554ed5b4feb276a16a1191264390844c5fccabd20baf5434bea8d93.
//
// Solidity: event GenesisBootstrapped(address indexed founder, int256 premineEarnedScore, uint256 premineDonatedWei)
func (_Federation *FederationFilterer) FilterGenesisBootstrapped(opts *bind.FilterOpts, founder []common.Address) (*FederationGenesisBootstrappedIterator, error) {

	var founderRule []interface{}
	for _, founderItem := range founder {
		founderRule = append(founderRule, founderItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "GenesisBootstrapped", founderRule)
	if err != nil {
		return nil, err
	}
	return &FederationGenesisBootstrappedIterator{contract: _Federation.contract, event: "GenesisBootstrapped", logs: logs, sub: sub}, nil
}

// WatchGenesisBootstrapped is a free log subscription operation binding the contract event 0x2b43237ad554ed5b4feb276a16a1191264390844c5fccabd20baf5434bea8d93.
//
// Solidity: event GenesisBootstrapped(address indexed founder, int256 premineEarnedScore, uint256 premineDonatedWei)
func (_Federation *FederationFilterer) WatchGenesisBootstrapped(opts *bind.WatchOpts, sink chan<- *FederationGenesisBootstrapped, founder []common.Address) (event.Subscription, error) {

	var founderRule []interface{}
	for _, founderItem := range founder {
		founderRule = append(founderRule, founderItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "GenesisBootstrapped", founderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationGenesisBootstrapped)
				if err := _Federation.contract.UnpackLog(event, "GenesisBootstrapped", log); err != nil {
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

// ParseGenesisBootstrapped is a log parse operation binding the contract event 0x2b43237ad554ed5b4feb276a16a1191264390844c5fccabd20baf5434bea8d93.
//
// Solidity: event GenesisBootstrapped(address indexed founder, int256 premineEarnedScore, uint256 premineDonatedWei)
func (_Federation *FederationFilterer) ParseGenesisBootstrapped(log types.Log) (*FederationGenesisBootstrapped, error) {
	event := new(FederationGenesisBootstrapped)
	if err := _Federation.contract.UnpackLog(event, "GenesisBootstrapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationIdentityBurnTriggeredIterator is returned from FilterIdentityBurnTriggered and is used to iterate over the raw logs and unpacked data for IdentityBurnTriggered events raised by the Federation contract.
type FederationIdentityBurnTriggeredIterator struct {
	Event *FederationIdentityBurnTriggered // Event containing the contract specifics and raw log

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
func (it *FederationIdentityBurnTriggeredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationIdentityBurnTriggered)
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
		it.Event = new(FederationIdentityBurnTriggered)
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
func (it *FederationIdentityBurnTriggeredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationIdentityBurnTriggeredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationIdentityBurnTriggered represents a IdentityBurnTriggered event raised by the Federation contract.
type FederationIdentityBurnTriggered struct {
	Node common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterIdentityBurnTriggered is a free log retrieval operation binding the contract event 0x5912d7d7bafb1fb6f15a39be184b70eef8a98a3d271efa0d22218d05203b8909.
//
// Solidity: event IdentityBurnTriggered(address indexed node)
func (_Federation *FederationFilterer) FilterIdentityBurnTriggered(opts *bind.FilterOpts, node []common.Address) (*FederationIdentityBurnTriggeredIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "IdentityBurnTriggered", nodeRule)
	if err != nil {
		return nil, err
	}
	return &FederationIdentityBurnTriggeredIterator{contract: _Federation.contract, event: "IdentityBurnTriggered", logs: logs, sub: sub}, nil
}

// WatchIdentityBurnTriggered is a free log subscription operation binding the contract event 0x5912d7d7bafb1fb6f15a39be184b70eef8a98a3d271efa0d22218d05203b8909.
//
// Solidity: event IdentityBurnTriggered(address indexed node)
func (_Federation *FederationFilterer) WatchIdentityBurnTriggered(opts *bind.WatchOpts, sink chan<- *FederationIdentityBurnTriggered, node []common.Address) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "IdentityBurnTriggered", nodeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationIdentityBurnTriggered)
				if err := _Federation.contract.UnpackLog(event, "IdentityBurnTriggered", log); err != nil {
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

// ParseIdentityBurnTriggered is a log parse operation binding the contract event 0x5912d7d7bafb1fb6f15a39be184b70eef8a98a3d271efa0d22218d05203b8909.
//
// Solidity: event IdentityBurnTriggered(address indexed node)
func (_Federation *FederationFilterer) ParseIdentityBurnTriggered(log types.Log) (*FederationIdentityBurnTriggered, error) {
	event := new(FederationIdentityBurnTriggered)
	if err := _Federation.contract.UnpackLog(event, "IdentityBurnTriggered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the Federation contract.
type FederationInitializedIterator struct {
	Event *FederationInitialized // Event containing the contract specifics and raw log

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
func (it *FederationInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationInitialized)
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
		it.Event = new(FederationInitialized)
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
func (it *FederationInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationInitialized represents a Initialized event raised by the Federation contract.
type FederationInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Federation *FederationFilterer) FilterInitialized(opts *bind.FilterOpts) (*FederationInitializedIterator, error) {

	logs, sub, err := _Federation.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &FederationInitializedIterator{contract: _Federation.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Federation *FederationFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *FederationInitialized) (event.Subscription, error) {

	logs, sub, err := _Federation.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationInitialized)
				if err := _Federation.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_Federation *FederationFilterer) ParseInitialized(log types.Log) (*FederationInitialized, error) {
	event := new(FederationInitialized)
	if err := _Federation.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationMinDonationUpdatedIterator is returned from FilterMinDonationUpdated and is used to iterate over the raw logs and unpacked data for MinDonationUpdated events raised by the Federation contract.
type FederationMinDonationUpdatedIterator struct {
	Event *FederationMinDonationUpdated // Event containing the contract specifics and raw log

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
func (it *FederationMinDonationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationMinDonationUpdated)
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
		it.Event = new(FederationMinDonationUpdated)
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
func (it *FederationMinDonationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationMinDonationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationMinDonationUpdated represents a MinDonationUpdated event raised by the Federation contract.
type FederationMinDonationUpdated struct {
	OldMinWei *big.Int
	NewMinWei *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMinDonationUpdated is a free log retrieval operation binding the contract event 0x5ea550ac8c7659a888a74cd0c76fe78fbc4eab52adfc759a001803710e9b7ab9.
//
// Solidity: event MinDonationUpdated(uint256 oldMinWei, uint256 newMinWei)
func (_Federation *FederationFilterer) FilterMinDonationUpdated(opts *bind.FilterOpts) (*FederationMinDonationUpdatedIterator, error) {

	logs, sub, err := _Federation.contract.FilterLogs(opts, "MinDonationUpdated")
	if err != nil {
		return nil, err
	}
	return &FederationMinDonationUpdatedIterator{contract: _Federation.contract, event: "MinDonationUpdated", logs: logs, sub: sub}, nil
}

// WatchMinDonationUpdated is a free log subscription operation binding the contract event 0x5ea550ac8c7659a888a74cd0c76fe78fbc4eab52adfc759a001803710e9b7ab9.
//
// Solidity: event MinDonationUpdated(uint256 oldMinWei, uint256 newMinWei)
func (_Federation *FederationFilterer) WatchMinDonationUpdated(opts *bind.WatchOpts, sink chan<- *FederationMinDonationUpdated) (event.Subscription, error) {

	logs, sub, err := _Federation.contract.WatchLogs(opts, "MinDonationUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationMinDonationUpdated)
				if err := _Federation.contract.UnpackLog(event, "MinDonationUpdated", log); err != nil {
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

// ParseMinDonationUpdated is a log parse operation binding the contract event 0x5ea550ac8c7659a888a74cd0c76fe78fbc4eab52adfc759a001803710e9b7ab9.
//
// Solidity: event MinDonationUpdated(uint256 oldMinWei, uint256 newMinWei)
func (_Federation *FederationFilterer) ParseMinDonationUpdated(log types.Log) (*FederationMinDonationUpdated, error) {
	event := new(FederationMinDonationUpdated)
	if err := _Federation.contract.UnpackLog(event, "MinDonationUpdated", log); err != nil {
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
	Node   common.Address
	PoolId [32]byte
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPoolJoined is a free log retrieval operation binding the contract event 0xd1f6b7e0e0f20201f16d25b0b0d3f4caca02c90ed9e056a8aee3fef4c03e5f90.
//
// Solidity: event PoolJoined(address indexed node, bytes32 indexed poolId)
func (_Federation *FederationFilterer) FilterPoolJoined(opts *bind.FilterOpts, node []common.Address, poolId [][32]byte) (*FederationPoolJoinedIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "PoolJoined", nodeRule, poolIdRule)
	if err != nil {
		return nil, err
	}
	return &FederationPoolJoinedIterator{contract: _Federation.contract, event: "PoolJoined", logs: logs, sub: sub}, nil
}

// WatchPoolJoined is a free log subscription operation binding the contract event 0xd1f6b7e0e0f20201f16d25b0b0d3f4caca02c90ed9e056a8aee3fef4c03e5f90.
//
// Solidity: event PoolJoined(address indexed node, bytes32 indexed poolId)
func (_Federation *FederationFilterer) WatchPoolJoined(opts *bind.WatchOpts, sink chan<- *FederationPoolJoined, node []common.Address, poolId [][32]byte) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "PoolJoined", nodeRule, poolIdRule)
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

// ParsePoolJoined is a log parse operation binding the contract event 0xd1f6b7e0e0f20201f16d25b0b0d3f4caca02c90ed9e056a8aee3fef4c03e5f90.
//
// Solidity: event PoolJoined(address indexed node, bytes32 indexed poolId)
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
	Node   common.Address
	PoolId [32]byte
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPoolLeft is a free log retrieval operation binding the contract event 0x8c09d84c3e4d69f40e6bd91d8dca6ba871b4585c515084620e67b6cf0a469b77.
//
// Solidity: event PoolLeft(address indexed node, bytes32 indexed poolId)
func (_Federation *FederationFilterer) FilterPoolLeft(opts *bind.FilterOpts, node []common.Address, poolId [][32]byte) (*FederationPoolLeftIterator, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "PoolLeft", nodeRule, poolIdRule)
	if err != nil {
		return nil, err
	}
	return &FederationPoolLeftIterator{contract: _Federation.contract, event: "PoolLeft", logs: logs, sub: sub}, nil
}

// WatchPoolLeft is a free log subscription operation binding the contract event 0x8c09d84c3e4d69f40e6bd91d8dca6ba871b4585c515084620e67b6cf0a469b77.
//
// Solidity: event PoolLeft(address indexed node, bytes32 indexed poolId)
func (_Federation *FederationFilterer) WatchPoolLeft(opts *bind.WatchOpts, sink chan<- *FederationPoolLeft, node []common.Address, poolId [][32]byte) (event.Subscription, error) {

	var nodeRule []interface{}
	for _, nodeItem := range node {
		nodeRule = append(nodeRule, nodeItem)
	}
	var poolIdRule []interface{}
	for _, poolIdItem := range poolId {
		poolIdRule = append(poolIdRule, poolIdItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "PoolLeft", nodeRule, poolIdRule)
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

// ParsePoolLeft is a log parse operation binding the contract event 0x8c09d84c3e4d69f40e6bd91d8dca6ba871b4585c515084620e67b6cf0a469b77.
//
// Solidity: event PoolLeft(address indexed node, bytes32 indexed poolId)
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
	TaxBps   uint16
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterPoolRegistered is a free log retrieval operation binding the contract event 0x7a9784dd3b5d3ef2d78655625fa38700fba6b8dbf59881015d1eca9ea500699d.
//
// Solidity: event PoolRegistered(bytes32 indexed poolId, address indexed operator, uint16 taxBps)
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

// WatchPoolRegistered is a free log subscription operation binding the contract event 0x7a9784dd3b5d3ef2d78655625fa38700fba6b8dbf59881015d1eca9ea500699d.
//
// Solidity: event PoolRegistered(bytes32 indexed poolId, address indexed operator, uint16 taxBps)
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

// ParsePoolRegistered is a log parse operation binding the contract event 0x7a9784dd3b5d3ef2d78655625fa38700fba6b8dbf59881015d1eca9ea500699d.
//
// Solidity: event PoolRegistered(bytes32 indexed poolId, address indexed operator, uint16 taxBps)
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
	NewEarnedScore  *big.Int
	NewDefaultCount uint32
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterRepUpdated is a free log retrieval operation binding the contract event 0xe5e6d07893881a2e3dc1975bd764de6b29c2f53c1ec2ff70810ee4c4af894152.
//
// Solidity: event RepUpdated(address indexed node, int256 newEarnedScore, uint32 newDefaultCount)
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
// Solidity: event RepUpdated(address indexed node, int256 newEarnedScore, uint32 newDefaultCount)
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
// Solidity: event RepUpdated(address indexed node, int256 newEarnedScore, uint32 newDefaultCount)
func (_Federation *FederationFilterer) ParseRepUpdated(log types.Log) (*FederationRepUpdated, error) {
	event := new(FederationRepUpdated)
	if err := _Federation.contract.UnpackLog(event, "RepUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the Federation contract.
type FederationRoleAdminChangedIterator struct {
	Event *FederationRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *FederationRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationRoleAdminChanged)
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
		it.Event = new(FederationRoleAdminChanged)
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
func (it *FederationRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationRoleAdminChanged represents a RoleAdminChanged event raised by the Federation contract.
type FederationRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Federation *FederationFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*FederationRoleAdminChangedIterator, error) {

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

	logs, sub, err := _Federation.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &FederationRoleAdminChangedIterator{contract: _Federation.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Federation *FederationFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *FederationRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _Federation.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationRoleAdminChanged)
				if err := _Federation.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_Federation *FederationFilterer) ParseRoleAdminChanged(log types.Log) (*FederationRoleAdminChanged, error) {
	event := new(FederationRoleAdminChanged)
	if err := _Federation.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the Federation contract.
type FederationRoleGrantedIterator struct {
	Event *FederationRoleGranted // Event containing the contract specifics and raw log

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
func (it *FederationRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationRoleGranted)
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
		it.Event = new(FederationRoleGranted)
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
func (it *FederationRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationRoleGranted represents a RoleGranted event raised by the Federation contract.
type FederationRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Federation *FederationFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*FederationRoleGrantedIterator, error) {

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

	logs, sub, err := _Federation.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &FederationRoleGrantedIterator{contract: _Federation.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Federation *FederationFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *FederationRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Federation.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationRoleGranted)
				if err := _Federation.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_Federation *FederationFilterer) ParseRoleGranted(log types.Log) (*FederationRoleGranted, error) {
	event := new(FederationRoleGranted)
	if err := _Federation.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the Federation contract.
type FederationRoleRevokedIterator struct {
	Event *FederationRoleRevoked // Event containing the contract specifics and raw log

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
func (it *FederationRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationRoleRevoked)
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
		it.Event = new(FederationRoleRevoked)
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
func (it *FederationRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationRoleRevoked represents a RoleRevoked event raised by the Federation contract.
type FederationRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Federation *FederationFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*FederationRoleRevokedIterator, error) {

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

	logs, sub, err := _Federation.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &FederationRoleRevokedIterator{contract: _Federation.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Federation *FederationFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *FederationRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Federation.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationRoleRevoked)
				if err := _Federation.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_Federation *FederationFilterer) ParseRoleRevoked(log types.Log) (*FederationRoleRevoked, error) {
	event := new(FederationRoleRevoked)
	if err := _Federation.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationSoloRepCapUpdatedIterator is returned from FilterSoloRepCapUpdated and is used to iterate over the raw logs and unpacked data for SoloRepCapUpdated events raised by the Federation contract.
type FederationSoloRepCapUpdatedIterator struct {
	Event *FederationSoloRepCapUpdated // Event containing the contract specifics and raw log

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
func (it *FederationSoloRepCapUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationSoloRepCapUpdated)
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
		it.Event = new(FederationSoloRepCapUpdated)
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
func (it *FederationSoloRepCapUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationSoloRepCapUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationSoloRepCapUpdated represents a SoloRepCapUpdated event raised by the Federation contract.
type FederationSoloRepCapUpdated struct {
	OldCapWei *big.Int
	NewCapWei *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSoloRepCapUpdated is a free log retrieval operation binding the contract event 0x38fbdd0cdccccb16a9cd51441c2e4b49904a33f3ddf043250ba346cc452db587.
//
// Solidity: event SoloRepCapUpdated(uint256 oldCapWei, uint256 newCapWei)
func (_Federation *FederationFilterer) FilterSoloRepCapUpdated(opts *bind.FilterOpts) (*FederationSoloRepCapUpdatedIterator, error) {

	logs, sub, err := _Federation.contract.FilterLogs(opts, "SoloRepCapUpdated")
	if err != nil {
		return nil, err
	}
	return &FederationSoloRepCapUpdatedIterator{contract: _Federation.contract, event: "SoloRepCapUpdated", logs: logs, sub: sub}, nil
}

// WatchSoloRepCapUpdated is a free log subscription operation binding the contract event 0x38fbdd0cdccccb16a9cd51441c2e4b49904a33f3ddf043250ba346cc452db587.
//
// Solidity: event SoloRepCapUpdated(uint256 oldCapWei, uint256 newCapWei)
func (_Federation *FederationFilterer) WatchSoloRepCapUpdated(opts *bind.WatchOpts, sink chan<- *FederationSoloRepCapUpdated) (event.Subscription, error) {

	logs, sub, err := _Federation.contract.WatchLogs(opts, "SoloRepCapUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationSoloRepCapUpdated)
				if err := _Federation.contract.UnpackLog(event, "SoloRepCapUpdated", log); err != nil {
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

// ParseSoloRepCapUpdated is a log parse operation binding the contract event 0x38fbdd0cdccccb16a9cd51441c2e4b49904a33f3ddf043250ba346cc452db587.
//
// Solidity: event SoloRepCapUpdated(uint256 oldCapWei, uint256 newCapWei)
func (_Federation *FederationFilterer) ParseSoloRepCapUpdated(log types.Log) (*FederationSoloRepCapUpdated, error) {
	event := new(FederationSoloRepCapUpdated)
	if err := _Federation.contract.UnpackLog(event, "SoloRepCapUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FederationUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the Federation contract.
type FederationUpgradedIterator struct {
	Event *FederationUpgraded // Event containing the contract specifics and raw log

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
func (it *FederationUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FederationUpgraded)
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
		it.Event = new(FederationUpgraded)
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
func (it *FederationUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FederationUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FederationUpgraded represents a Upgraded event raised by the Federation contract.
type FederationUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Federation *FederationFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*FederationUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _Federation.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &FederationUpgradedIterator{contract: _Federation.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Federation *FederationFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *FederationUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _Federation.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FederationUpgraded)
				if err := _Federation.contract.UnpackLog(event, "Upgraded", log); err != nil {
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
func (_Federation *FederationFilterer) ParseUpgraded(log types.Log) (*FederationUpgraded, error) {
	event := new(FederationUpgraded)
	if err := _Federation.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
