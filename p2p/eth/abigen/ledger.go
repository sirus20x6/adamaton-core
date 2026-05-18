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

// LedgerStealthSettlement is an auto generated low-level Go binding around an user-defined struct.
type LedgerStealthSettlement struct {
	JobId           [32]byte
	StealthAddress  common.Address
	SchemeId        *big.Int
	EphemeralPubKey []byte
	Metadata        []byte
	PoolTaxBps      uint16
}

// LedgerMetaData contains all meta data concerning the Ledger contract.
var LedgerMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"AUDIT_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"GOVERNANCE_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MAX_COMBINED_TAX_BPS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"NETWORK_TAX_CEILING_BPS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"NETWORK_TAX_FLOOR_BPS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ORCHESTRATOR_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADER_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADE_INTERFACE_VERSION\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"adminReleaseFromJob\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"reasonHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"availableWei\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"commitStealth\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"stealthAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"schemeId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ephemeralPubKey\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"metadata\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"depositStake\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getStake\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"available\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"lockedTotal\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"safe\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"orchestratorRoleHolder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"auditRoleHolder\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"insuranceReserveWei\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isStealthCommitted\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"lockForJob\",\"inputs\":[{\"name\":\"worker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"publisher\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"stakeWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"grossWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"lockedWei\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"locks\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"worker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"publisher\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"stakeWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"grossWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"networkTaxBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"payoutFromReserve\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"reasonHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"proxiableUUID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"releaseFromJob\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"slashFractionBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"outputs\":[{\"name\":\"slashedStake\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"returnedStake\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"callerConfirmation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setStealthAnnouncer\",\"inputs\":[{\"name\":\"newAnnouncer\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"settleJob\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"poolTaxBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"outputs\":[{\"name\":\"paidWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"settleJobToStealth\",\"inputs\":[{\"name\":\"s\",\"type\":\"tuple\",\"internalType\":\"structLedger.StealthSettlement\",\"components\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"stealthAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"schemeId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ephemeralPubKey\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"metadata\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"poolTaxBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]}],\"outputs\":[{\"name\":\"paidWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"stealthAnnouncer\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"stealthCommits\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"stealthAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"schemeId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ephemeralPubKey\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"metadata\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"exists\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"updateNetworkTaxBps\",\"inputs\":[{\"name\":\"newBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeToAndCall\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"withdrawStake\",\"inputs\":[{\"name\":\"weiAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"JobSettled\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"paidWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"networkTaxWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"poolTaxWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"JobSettledToStealth\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"stealthAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"paidWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"networkTaxWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"poolTaxWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"JobSlashed\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"slashedStakeWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"slashFractionBps\",\"type\":\"uint16\",\"indexed\":false,\"internalType\":\"uint16\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"LockAdminReleased\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"publisher\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"stakeWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"grossWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"reasonHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"NetworkTaxUpdated\",\"inputs\":[{\"name\":\"oldBps\",\"type\":\"uint16\",\"indexed\":false,\"internalType\":\"uint16\"},{\"name\":\"newBps\",\"type\":\"uint16\",\"indexed\":false,\"internalType\":\"uint16\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ReservePayout\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"reasonHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StakeDeposited\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StakeLocked\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"worker\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"publisher\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"stakeWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"grossWei\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StakeWithdrawn\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StealthAnnouncerUpdated\",\"inputs\":[{\"name\":\"oldAnnouncer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newAnnouncer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StealthCommitted\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"stealthAddress\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Upgraded\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AccessControlBadConfirmation\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AccessControlUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"neededRole\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"AddressEmptyCode\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"AnnounceCallFailed\",\"inputs\":[{\"name\":\"returndata\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]},{\"type\":\"error\",\"name\":\"CombinedTaxTooHigh\",\"inputs\":[{\"name\":\"networkBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"poolBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"maxBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]},{\"type\":\"error\",\"name\":\"ERC1967InvalidImplementation\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC1967NonPayable\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"FailedCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InsufficientReserve\",\"inputs\":[{\"name\":\"requested\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"available\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InsufficientStake\",\"inputs\":[{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"requested\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"available\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidPublisher\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRecipient\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidSlashFraction\",\"inputs\":[{\"name\":\"bps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]},{\"type\":\"error\",\"name\":\"InvalidStealthAddress\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidWorker\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"JobIdReused\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"NetworkTaxOutOfRange\",\"inputs\":[{\"name\":\"bps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ReentrancyGuardReentrantCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"StealthAnnouncerNotSet\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"StealthCommitAlreadySet\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"TransferFailed\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"weiAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"UUPSUnauthorizedCallContext\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UUPSUnsupportedProxiableUUID\",\"inputs\":[{\"name\":\"slot\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"UnknownJob\",\"inputs\":[{\"name\":\"jobId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}]",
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

// AUDITROLE is a free data retrieval call binding the contract method 0x503642bb.
//
// Solidity: function AUDIT_ROLE() view returns(bytes32)
func (_Ledger *LedgerCaller) AUDITROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "AUDIT_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// AUDITROLE is a free data retrieval call binding the contract method 0x503642bb.
//
// Solidity: function AUDIT_ROLE() view returns(bytes32)
func (_Ledger *LedgerSession) AUDITROLE() ([32]byte, error) {
	return _Ledger.Contract.AUDITROLE(&_Ledger.CallOpts)
}

// AUDITROLE is a free data retrieval call binding the contract method 0x503642bb.
//
// Solidity: function AUDIT_ROLE() view returns(bytes32)
func (_Ledger *LedgerCallerSession) AUDITROLE() ([32]byte, error) {
	return _Ledger.Contract.AUDITROLE(&_Ledger.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Ledger *LedgerCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Ledger *LedgerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Ledger.Contract.DEFAULTADMINROLE(&_Ledger.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Ledger *LedgerCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Ledger.Contract.DEFAULTADMINROLE(&_Ledger.CallOpts)
}

// GOVERNANCEROLE is a free data retrieval call binding the contract method 0xf36c8f5c.
//
// Solidity: function GOVERNANCE_ROLE() view returns(bytes32)
func (_Ledger *LedgerCaller) GOVERNANCEROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "GOVERNANCE_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GOVERNANCEROLE is a free data retrieval call binding the contract method 0xf36c8f5c.
//
// Solidity: function GOVERNANCE_ROLE() view returns(bytes32)
func (_Ledger *LedgerSession) GOVERNANCEROLE() ([32]byte, error) {
	return _Ledger.Contract.GOVERNANCEROLE(&_Ledger.CallOpts)
}

// GOVERNANCEROLE is a free data retrieval call binding the contract method 0xf36c8f5c.
//
// Solidity: function GOVERNANCE_ROLE() view returns(bytes32)
func (_Ledger *LedgerCallerSession) GOVERNANCEROLE() ([32]byte, error) {
	return _Ledger.Contract.GOVERNANCEROLE(&_Ledger.CallOpts)
}

// MAXCOMBINEDTAXBPS is a free data retrieval call binding the contract method 0x58353380.
//
// Solidity: function MAX_COMBINED_TAX_BPS() view returns(uint16)
func (_Ledger *LedgerCaller) MAXCOMBINEDTAXBPS(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "MAX_COMBINED_TAX_BPS")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// MAXCOMBINEDTAXBPS is a free data retrieval call binding the contract method 0x58353380.
//
// Solidity: function MAX_COMBINED_TAX_BPS() view returns(uint16)
func (_Ledger *LedgerSession) MAXCOMBINEDTAXBPS() (uint16, error) {
	return _Ledger.Contract.MAXCOMBINEDTAXBPS(&_Ledger.CallOpts)
}

// MAXCOMBINEDTAXBPS is a free data retrieval call binding the contract method 0x58353380.
//
// Solidity: function MAX_COMBINED_TAX_BPS() view returns(uint16)
func (_Ledger *LedgerCallerSession) MAXCOMBINEDTAXBPS() (uint16, error) {
	return _Ledger.Contract.MAXCOMBINEDTAXBPS(&_Ledger.CallOpts)
}

// NETWORKTAXCEILINGBPS is a free data retrieval call binding the contract method 0xcc3abb90.
//
// Solidity: function NETWORK_TAX_CEILING_BPS() view returns(uint16)
func (_Ledger *LedgerCaller) NETWORKTAXCEILINGBPS(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "NETWORK_TAX_CEILING_BPS")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// NETWORKTAXCEILINGBPS is a free data retrieval call binding the contract method 0xcc3abb90.
//
// Solidity: function NETWORK_TAX_CEILING_BPS() view returns(uint16)
func (_Ledger *LedgerSession) NETWORKTAXCEILINGBPS() (uint16, error) {
	return _Ledger.Contract.NETWORKTAXCEILINGBPS(&_Ledger.CallOpts)
}

// NETWORKTAXCEILINGBPS is a free data retrieval call binding the contract method 0xcc3abb90.
//
// Solidity: function NETWORK_TAX_CEILING_BPS() view returns(uint16)
func (_Ledger *LedgerCallerSession) NETWORKTAXCEILINGBPS() (uint16, error) {
	return _Ledger.Contract.NETWORKTAXCEILINGBPS(&_Ledger.CallOpts)
}

// NETWORKTAXFLOORBPS is a free data retrieval call binding the contract method 0xe49fcefc.
//
// Solidity: function NETWORK_TAX_FLOOR_BPS() view returns(uint16)
func (_Ledger *LedgerCaller) NETWORKTAXFLOORBPS(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "NETWORK_TAX_FLOOR_BPS")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// NETWORKTAXFLOORBPS is a free data retrieval call binding the contract method 0xe49fcefc.
//
// Solidity: function NETWORK_TAX_FLOOR_BPS() view returns(uint16)
func (_Ledger *LedgerSession) NETWORKTAXFLOORBPS() (uint16, error) {
	return _Ledger.Contract.NETWORKTAXFLOORBPS(&_Ledger.CallOpts)
}

// NETWORKTAXFLOORBPS is a free data retrieval call binding the contract method 0xe49fcefc.
//
// Solidity: function NETWORK_TAX_FLOOR_BPS() view returns(uint16)
func (_Ledger *LedgerCallerSession) NETWORKTAXFLOORBPS() (uint16, error) {
	return _Ledger.Contract.NETWORKTAXFLOORBPS(&_Ledger.CallOpts)
}

// ORCHESTRATORROLE is a free data retrieval call binding the contract method 0x09e0a34f.
//
// Solidity: function ORCHESTRATOR_ROLE() view returns(bytes32)
func (_Ledger *LedgerCaller) ORCHESTRATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "ORCHESTRATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ORCHESTRATORROLE is a free data retrieval call binding the contract method 0x09e0a34f.
//
// Solidity: function ORCHESTRATOR_ROLE() view returns(bytes32)
func (_Ledger *LedgerSession) ORCHESTRATORROLE() ([32]byte, error) {
	return _Ledger.Contract.ORCHESTRATORROLE(&_Ledger.CallOpts)
}

// ORCHESTRATORROLE is a free data retrieval call binding the contract method 0x09e0a34f.
//
// Solidity: function ORCHESTRATOR_ROLE() view returns(bytes32)
func (_Ledger *LedgerCallerSession) ORCHESTRATORROLE() ([32]byte, error) {
	return _Ledger.Contract.ORCHESTRATORROLE(&_Ledger.CallOpts)
}

// UPGRADERROLE is a free data retrieval call binding the contract method 0xf72c0d8b.
//
// Solidity: function UPGRADER_ROLE() view returns(bytes32)
func (_Ledger *LedgerCaller) UPGRADERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "UPGRADER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// UPGRADERROLE is a free data retrieval call binding the contract method 0xf72c0d8b.
//
// Solidity: function UPGRADER_ROLE() view returns(bytes32)
func (_Ledger *LedgerSession) UPGRADERROLE() ([32]byte, error) {
	return _Ledger.Contract.UPGRADERROLE(&_Ledger.CallOpts)
}

// UPGRADERROLE is a free data retrieval call binding the contract method 0xf72c0d8b.
//
// Solidity: function UPGRADER_ROLE() view returns(bytes32)
func (_Ledger *LedgerCallerSession) UPGRADERROLE() ([32]byte, error) {
	return _Ledger.Contract.UPGRADERROLE(&_Ledger.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Ledger *LedgerCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Ledger *LedgerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _Ledger.Contract.UPGRADEINTERFACEVERSION(&_Ledger.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Ledger *LedgerCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _Ledger.Contract.UPGRADEINTERFACEVERSION(&_Ledger.CallOpts)
}

// AvailableWei is a free data retrieval call binding the contract method 0x7d69503e.
//
// Solidity: function availableWei(address node) view returns(uint256)
func (_Ledger *LedgerCaller) AvailableWei(opts *bind.CallOpts, node common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "availableWei", node)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AvailableWei is a free data retrieval call binding the contract method 0x7d69503e.
//
// Solidity: function availableWei(address node) view returns(uint256)
func (_Ledger *LedgerSession) AvailableWei(node common.Address) (*big.Int, error) {
	return _Ledger.Contract.AvailableWei(&_Ledger.CallOpts, node)
}

// AvailableWei is a free data retrieval call binding the contract method 0x7d69503e.
//
// Solidity: function availableWei(address node) view returns(uint256)
func (_Ledger *LedgerCallerSession) AvailableWei(node common.Address) (*big.Int, error) {
	return _Ledger.Contract.AvailableWei(&_Ledger.CallOpts, node)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Ledger *LedgerCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Ledger *LedgerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Ledger.Contract.GetRoleAdmin(&_Ledger.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Ledger *LedgerCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Ledger.Contract.GetRoleAdmin(&_Ledger.CallOpts, role)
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

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Ledger *LedgerCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Ledger *LedgerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Ledger.Contract.HasRole(&_Ledger.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Ledger *LedgerCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Ledger.Contract.HasRole(&_Ledger.CallOpts, role, account)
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

// IsStealthCommitted is a free data retrieval call binding the contract method 0x3587928a.
//
// Solidity: function isStealthCommitted(bytes32 jobId) view returns(bool)
func (_Ledger *LedgerCaller) IsStealthCommitted(opts *bind.CallOpts, jobId [32]byte) (bool, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "isStealthCommitted", jobId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsStealthCommitted is a free data retrieval call binding the contract method 0x3587928a.
//
// Solidity: function isStealthCommitted(bytes32 jobId) view returns(bool)
func (_Ledger *LedgerSession) IsStealthCommitted(jobId [32]byte) (bool, error) {
	return _Ledger.Contract.IsStealthCommitted(&_Ledger.CallOpts, jobId)
}

// IsStealthCommitted is a free data retrieval call binding the contract method 0x3587928a.
//
// Solidity: function isStealthCommitted(bytes32 jobId) view returns(bool)
func (_Ledger *LedgerCallerSession) IsStealthCommitted(jobId [32]byte) (bool, error) {
	return _Ledger.Contract.IsStealthCommitted(&_Ledger.CallOpts, jobId)
}

// LockedWei is a free data retrieval call binding the contract method 0xb8a35896.
//
// Solidity: function lockedWei(address node) view returns(uint256)
func (_Ledger *LedgerCaller) LockedWei(opts *bind.CallOpts, node common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "lockedWei", node)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LockedWei is a free data retrieval call binding the contract method 0xb8a35896.
//
// Solidity: function lockedWei(address node) view returns(uint256)
func (_Ledger *LedgerSession) LockedWei(node common.Address) (*big.Int, error) {
	return _Ledger.Contract.LockedWei(&_Ledger.CallOpts, node)
}

// LockedWei is a free data retrieval call binding the contract method 0xb8a35896.
//
// Solidity: function lockedWei(address node) view returns(uint256)
func (_Ledger *LedgerCallerSession) LockedWei(node common.Address) (*big.Int, error) {
	return _Ledger.Contract.LockedWei(&_Ledger.CallOpts, node)
}

// Locks is a free data retrieval call binding the contract method 0xed5e8437.
//
// Solidity: function locks(bytes32 jobId) view returns(address worker, address publisher, uint256 stakeWei, uint256 grossWei)
func (_Ledger *LedgerCaller) Locks(opts *bind.CallOpts, jobId [32]byte) (struct {
	Worker    common.Address
	Publisher common.Address
	StakeWei  *big.Int
	GrossWei  *big.Int
}, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "locks", jobId)

	outstruct := new(struct {
		Worker    common.Address
		Publisher common.Address
		StakeWei  *big.Int
		GrossWei  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Worker = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Publisher = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.StakeWei = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.GrossWei = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Locks is a free data retrieval call binding the contract method 0xed5e8437.
//
// Solidity: function locks(bytes32 jobId) view returns(address worker, address publisher, uint256 stakeWei, uint256 grossWei)
func (_Ledger *LedgerSession) Locks(jobId [32]byte) (struct {
	Worker    common.Address
	Publisher common.Address
	StakeWei  *big.Int
	GrossWei  *big.Int
}, error) {
	return _Ledger.Contract.Locks(&_Ledger.CallOpts, jobId)
}

// Locks is a free data retrieval call binding the contract method 0xed5e8437.
//
// Solidity: function locks(bytes32 jobId) view returns(address worker, address publisher, uint256 stakeWei, uint256 grossWei)
func (_Ledger *LedgerCallerSession) Locks(jobId [32]byte) (struct {
	Worker    common.Address
	Publisher common.Address
	StakeWei  *big.Int
	GrossWei  *big.Int
}, error) {
	return _Ledger.Contract.Locks(&_Ledger.CallOpts, jobId)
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

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Ledger *LedgerCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Ledger *LedgerSession) ProxiableUUID() ([32]byte, error) {
	return _Ledger.Contract.ProxiableUUID(&_Ledger.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Ledger *LedgerCallerSession) ProxiableUUID() ([32]byte, error) {
	return _Ledger.Contract.ProxiableUUID(&_Ledger.CallOpts)
}

// StealthAnnouncer is a free data retrieval call binding the contract method 0x02608c42.
//
// Solidity: function stealthAnnouncer() view returns(address)
func (_Ledger *LedgerCaller) StealthAnnouncer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "stealthAnnouncer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StealthAnnouncer is a free data retrieval call binding the contract method 0x02608c42.
//
// Solidity: function stealthAnnouncer() view returns(address)
func (_Ledger *LedgerSession) StealthAnnouncer() (common.Address, error) {
	return _Ledger.Contract.StealthAnnouncer(&_Ledger.CallOpts)
}

// StealthAnnouncer is a free data retrieval call binding the contract method 0x02608c42.
//
// Solidity: function stealthAnnouncer() view returns(address)
func (_Ledger *LedgerCallerSession) StealthAnnouncer() (common.Address, error) {
	return _Ledger.Contract.StealthAnnouncer(&_Ledger.CallOpts)
}

// StealthCommits is a free data retrieval call binding the contract method 0x54859b2b.
//
// Solidity: function stealthCommits(bytes32 jobId) view returns(address stealthAddress, uint256 schemeId, bytes ephemeralPubKey, bytes metadata, bool exists)
func (_Ledger *LedgerCaller) StealthCommits(opts *bind.CallOpts, jobId [32]byte) (struct {
	StealthAddress  common.Address
	SchemeId        *big.Int
	EphemeralPubKey []byte
	Metadata        []byte
	Exists          bool
}, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "stealthCommits", jobId)

	outstruct := new(struct {
		StealthAddress  common.Address
		SchemeId        *big.Int
		EphemeralPubKey []byte
		Metadata        []byte
		Exists          bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.StealthAddress = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.SchemeId = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.EphemeralPubKey = *abi.ConvertType(out[2], new([]byte)).(*[]byte)
	outstruct.Metadata = *abi.ConvertType(out[3], new([]byte)).(*[]byte)
	outstruct.Exists = *abi.ConvertType(out[4], new(bool)).(*bool)

	return *outstruct, err

}

// StealthCommits is a free data retrieval call binding the contract method 0x54859b2b.
//
// Solidity: function stealthCommits(bytes32 jobId) view returns(address stealthAddress, uint256 schemeId, bytes ephemeralPubKey, bytes metadata, bool exists)
func (_Ledger *LedgerSession) StealthCommits(jobId [32]byte) (struct {
	StealthAddress  common.Address
	SchemeId        *big.Int
	EphemeralPubKey []byte
	Metadata        []byte
	Exists          bool
}, error) {
	return _Ledger.Contract.StealthCommits(&_Ledger.CallOpts, jobId)
}

// StealthCommits is a free data retrieval call binding the contract method 0x54859b2b.
//
// Solidity: function stealthCommits(bytes32 jobId) view returns(address stealthAddress, uint256 schemeId, bytes ephemeralPubKey, bytes metadata, bool exists)
func (_Ledger *LedgerCallerSession) StealthCommits(jobId [32]byte) (struct {
	StealthAddress  common.Address
	SchemeId        *big.Int
	EphemeralPubKey []byte
	Metadata        []byte
	Exists          bool
}, error) {
	return _Ledger.Contract.StealthCommits(&_Ledger.CallOpts, jobId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Ledger *LedgerCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Ledger.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Ledger *LedgerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Ledger.Contract.SupportsInterface(&_Ledger.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Ledger *LedgerCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Ledger.Contract.SupportsInterface(&_Ledger.CallOpts, interfaceId)
}

// AdminReleaseFromJob is a paid mutator transaction binding the contract method 0x15f1fdf4.
//
// Solidity: function adminReleaseFromJob(bytes32 jobId, bytes32 reasonHash) returns()
func (_Ledger *LedgerTransactor) AdminReleaseFromJob(opts *bind.TransactOpts, jobId [32]byte, reasonHash [32]byte) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "adminReleaseFromJob", jobId, reasonHash)
}

// AdminReleaseFromJob is a paid mutator transaction binding the contract method 0x15f1fdf4.
//
// Solidity: function adminReleaseFromJob(bytes32 jobId, bytes32 reasonHash) returns()
func (_Ledger *LedgerSession) AdminReleaseFromJob(jobId [32]byte, reasonHash [32]byte) (*types.Transaction, error) {
	return _Ledger.Contract.AdminReleaseFromJob(&_Ledger.TransactOpts, jobId, reasonHash)
}

// AdminReleaseFromJob is a paid mutator transaction binding the contract method 0x15f1fdf4.
//
// Solidity: function adminReleaseFromJob(bytes32 jobId, bytes32 reasonHash) returns()
func (_Ledger *LedgerTransactorSession) AdminReleaseFromJob(jobId [32]byte, reasonHash [32]byte) (*types.Transaction, error) {
	return _Ledger.Contract.AdminReleaseFromJob(&_Ledger.TransactOpts, jobId, reasonHash)
}

// CommitStealth is a paid mutator transaction binding the contract method 0x15a56d4d.
//
// Solidity: function commitStealth(bytes32 jobId, address stealthAddress, uint256 schemeId, bytes ephemeralPubKey, bytes metadata) returns()
func (_Ledger *LedgerTransactor) CommitStealth(opts *bind.TransactOpts, jobId [32]byte, stealthAddress common.Address, schemeId *big.Int, ephemeralPubKey []byte, metadata []byte) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "commitStealth", jobId, stealthAddress, schemeId, ephemeralPubKey, metadata)
}

// CommitStealth is a paid mutator transaction binding the contract method 0x15a56d4d.
//
// Solidity: function commitStealth(bytes32 jobId, address stealthAddress, uint256 schemeId, bytes ephemeralPubKey, bytes metadata) returns()
func (_Ledger *LedgerSession) CommitStealth(jobId [32]byte, stealthAddress common.Address, schemeId *big.Int, ephemeralPubKey []byte, metadata []byte) (*types.Transaction, error) {
	return _Ledger.Contract.CommitStealth(&_Ledger.TransactOpts, jobId, stealthAddress, schemeId, ephemeralPubKey, metadata)
}

// CommitStealth is a paid mutator transaction binding the contract method 0x15a56d4d.
//
// Solidity: function commitStealth(bytes32 jobId, address stealthAddress, uint256 schemeId, bytes ephemeralPubKey, bytes metadata) returns()
func (_Ledger *LedgerTransactorSession) CommitStealth(jobId [32]byte, stealthAddress common.Address, schemeId *big.Int, ephemeralPubKey []byte, metadata []byte) (*types.Transaction, error) {
	return _Ledger.Contract.CommitStealth(&_Ledger.TransactOpts, jobId, stealthAddress, schemeId, ephemeralPubKey, metadata)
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

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Ledger *LedgerTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Ledger *LedgerSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.GrantRole(&_Ledger.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Ledger *LedgerTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.GrantRole(&_Ledger.TransactOpts, role, account)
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

// LockForJob is a paid mutator transaction binding the contract method 0xf455c468.
//
// Solidity: function lockForJob(address worker, address publisher, bytes32 jobId, uint256 stakeWei, uint256 grossWei) returns()
func (_Ledger *LedgerTransactor) LockForJob(opts *bind.TransactOpts, worker common.Address, publisher common.Address, jobId [32]byte, stakeWei *big.Int, grossWei *big.Int) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "lockForJob", worker, publisher, jobId, stakeWei, grossWei)
}

// LockForJob is a paid mutator transaction binding the contract method 0xf455c468.
//
// Solidity: function lockForJob(address worker, address publisher, bytes32 jobId, uint256 stakeWei, uint256 grossWei) returns()
func (_Ledger *LedgerSession) LockForJob(worker common.Address, publisher common.Address, jobId [32]byte, stakeWei *big.Int, grossWei *big.Int) (*types.Transaction, error) {
	return _Ledger.Contract.LockForJob(&_Ledger.TransactOpts, worker, publisher, jobId, stakeWei, grossWei)
}

// LockForJob is a paid mutator transaction binding the contract method 0xf455c468.
//
// Solidity: function lockForJob(address worker, address publisher, bytes32 jobId, uint256 stakeWei, uint256 grossWei) returns()
func (_Ledger *LedgerTransactorSession) LockForJob(worker common.Address, publisher common.Address, jobId [32]byte, stakeWei *big.Int, grossWei *big.Int) (*types.Transaction, error) {
	return _Ledger.Contract.LockForJob(&_Ledger.TransactOpts, worker, publisher, jobId, stakeWei, grossWei)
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
// Solidity: function releaseFromJob(bytes32 jobId, uint16 slashFractionBps) returns(uint256 slashedStake, uint256 returnedStake)
func (_Ledger *LedgerTransactor) ReleaseFromJob(opts *bind.TransactOpts, jobId [32]byte, slashFractionBps uint16) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "releaseFromJob", jobId, slashFractionBps)
}

// ReleaseFromJob is a paid mutator transaction binding the contract method 0x8b674a62.
//
// Solidity: function releaseFromJob(bytes32 jobId, uint16 slashFractionBps) returns(uint256 slashedStake, uint256 returnedStake)
func (_Ledger *LedgerSession) ReleaseFromJob(jobId [32]byte, slashFractionBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.ReleaseFromJob(&_Ledger.TransactOpts, jobId, slashFractionBps)
}

// ReleaseFromJob is a paid mutator transaction binding the contract method 0x8b674a62.
//
// Solidity: function releaseFromJob(bytes32 jobId, uint16 slashFractionBps) returns(uint256 slashedStake, uint256 returnedStake)
func (_Ledger *LedgerTransactorSession) ReleaseFromJob(jobId [32]byte, slashFractionBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.ReleaseFromJob(&_Ledger.TransactOpts, jobId, slashFractionBps)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Ledger *LedgerTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Ledger *LedgerSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.RenounceRole(&_Ledger.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Ledger *LedgerTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.RenounceRole(&_Ledger.TransactOpts, role, callerConfirmation)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Ledger *LedgerTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Ledger *LedgerSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.RevokeRole(&_Ledger.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Ledger *LedgerTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.RevokeRole(&_Ledger.TransactOpts, role, account)
}

// SetStealthAnnouncer is a paid mutator transaction binding the contract method 0xdc37aa65.
//
// Solidity: function setStealthAnnouncer(address newAnnouncer) returns()
func (_Ledger *LedgerTransactor) SetStealthAnnouncer(opts *bind.TransactOpts, newAnnouncer common.Address) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "setStealthAnnouncer", newAnnouncer)
}

// SetStealthAnnouncer is a paid mutator transaction binding the contract method 0xdc37aa65.
//
// Solidity: function setStealthAnnouncer(address newAnnouncer) returns()
func (_Ledger *LedgerSession) SetStealthAnnouncer(newAnnouncer common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.SetStealthAnnouncer(&_Ledger.TransactOpts, newAnnouncer)
}

// SetStealthAnnouncer is a paid mutator transaction binding the contract method 0xdc37aa65.
//
// Solidity: function setStealthAnnouncer(address newAnnouncer) returns()
func (_Ledger *LedgerTransactorSession) SetStealthAnnouncer(newAnnouncer common.Address) (*types.Transaction, error) {
	return _Ledger.Contract.SetStealthAnnouncer(&_Ledger.TransactOpts, newAnnouncer)
}

// SettleJob is a paid mutator transaction binding the contract method 0xe3236740.
//
// Solidity: function settleJob(bytes32 jobId, uint16 poolTaxBps) returns(uint256 paidWei)
func (_Ledger *LedgerTransactor) SettleJob(opts *bind.TransactOpts, jobId [32]byte, poolTaxBps uint16) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "settleJob", jobId, poolTaxBps)
}

// SettleJob is a paid mutator transaction binding the contract method 0xe3236740.
//
// Solidity: function settleJob(bytes32 jobId, uint16 poolTaxBps) returns(uint256 paidWei)
func (_Ledger *LedgerSession) SettleJob(jobId [32]byte, poolTaxBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.SettleJob(&_Ledger.TransactOpts, jobId, poolTaxBps)
}

// SettleJob is a paid mutator transaction binding the contract method 0xe3236740.
//
// Solidity: function settleJob(bytes32 jobId, uint16 poolTaxBps) returns(uint256 paidWei)
func (_Ledger *LedgerTransactorSession) SettleJob(jobId [32]byte, poolTaxBps uint16) (*types.Transaction, error) {
	return _Ledger.Contract.SettleJob(&_Ledger.TransactOpts, jobId, poolTaxBps)
}

// SettleJobToStealth is a paid mutator transaction binding the contract method 0xffd9fadf.
//
// Solidity: function settleJobToStealth((bytes32,address,uint256,bytes,bytes,uint16) s) returns(uint256 paidWei)
func (_Ledger *LedgerTransactor) SettleJobToStealth(opts *bind.TransactOpts, s LedgerStealthSettlement) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "settleJobToStealth", s)
}

// SettleJobToStealth is a paid mutator transaction binding the contract method 0xffd9fadf.
//
// Solidity: function settleJobToStealth((bytes32,address,uint256,bytes,bytes,uint16) s) returns(uint256 paidWei)
func (_Ledger *LedgerSession) SettleJobToStealth(s LedgerStealthSettlement) (*types.Transaction, error) {
	return _Ledger.Contract.SettleJobToStealth(&_Ledger.TransactOpts, s)
}

// SettleJobToStealth is a paid mutator transaction binding the contract method 0xffd9fadf.
//
// Solidity: function settleJobToStealth((bytes32,address,uint256,bytes,bytes,uint16) s) returns(uint256 paidWei)
func (_Ledger *LedgerTransactorSession) SettleJobToStealth(s LedgerStealthSettlement) (*types.Transaction, error) {
	return _Ledger.Contract.SettleJobToStealth(&_Ledger.TransactOpts, s)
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

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Ledger *LedgerTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Ledger.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Ledger *LedgerSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Ledger.Contract.UpgradeToAndCall(&_Ledger.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Ledger *LedgerTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Ledger.Contract.UpgradeToAndCall(&_Ledger.TransactOpts, newImplementation, data)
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

// LedgerInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the Ledger contract.
type LedgerInitializedIterator struct {
	Event *LedgerInitialized // Event containing the contract specifics and raw log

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
func (it *LedgerInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerInitialized)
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
		it.Event = new(LedgerInitialized)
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
func (it *LedgerInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerInitialized represents a Initialized event raised by the Ledger contract.
type LedgerInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Ledger *LedgerFilterer) FilterInitialized(opts *bind.FilterOpts) (*LedgerInitializedIterator, error) {

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &LedgerInitializedIterator{contract: _Ledger.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Ledger *LedgerFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *LedgerInitialized) (event.Subscription, error) {

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerInitialized)
				if err := _Ledger.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_Ledger *LedgerFilterer) ParseInitialized(log types.Log) (*LedgerInitialized, error) {
	event := new(LedgerInitialized)
	if err := _Ledger.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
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

// LedgerJobSettledToStealthIterator is returned from FilterJobSettledToStealth and is used to iterate over the raw logs and unpacked data for JobSettledToStealth events raised by the Ledger contract.
type LedgerJobSettledToStealthIterator struct {
	Event *LedgerJobSettledToStealth // Event containing the contract specifics and raw log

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
func (it *LedgerJobSettledToStealthIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerJobSettledToStealth)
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
		it.Event = new(LedgerJobSettledToStealth)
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
func (it *LedgerJobSettledToStealthIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerJobSettledToStealthIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerJobSettledToStealth represents a JobSettledToStealth event raised by the Ledger contract.
type LedgerJobSettledToStealth struct {
	JobId          [32]byte
	Worker         common.Address
	StealthAddress common.Address
	PaidWei        *big.Int
	NetworkTaxWei  *big.Int
	PoolTaxWei     *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterJobSettledToStealth is a free log retrieval operation binding the contract event 0x39dce675120e661e7fc2ae7a2f82bc217ade4068b367e19a926fcf70050d7543.
//
// Solidity: event JobSettledToStealth(bytes32 indexed jobId, address indexed worker, address indexed stealthAddress, uint256 paidWei, uint256 networkTaxWei, uint256 poolTaxWei)
func (_Ledger *LedgerFilterer) FilterJobSettledToStealth(opts *bind.FilterOpts, jobId [][32]byte, worker []common.Address, stealthAddress []common.Address) (*LedgerJobSettledToStealthIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}
	var stealthAddressRule []interface{}
	for _, stealthAddressItem := range stealthAddress {
		stealthAddressRule = append(stealthAddressRule, stealthAddressItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "JobSettledToStealth", jobIdRule, workerRule, stealthAddressRule)
	if err != nil {
		return nil, err
	}
	return &LedgerJobSettledToStealthIterator{contract: _Ledger.contract, event: "JobSettledToStealth", logs: logs, sub: sub}, nil
}

// WatchJobSettledToStealth is a free log subscription operation binding the contract event 0x39dce675120e661e7fc2ae7a2f82bc217ade4068b367e19a926fcf70050d7543.
//
// Solidity: event JobSettledToStealth(bytes32 indexed jobId, address indexed worker, address indexed stealthAddress, uint256 paidWei, uint256 networkTaxWei, uint256 poolTaxWei)
func (_Ledger *LedgerFilterer) WatchJobSettledToStealth(opts *bind.WatchOpts, sink chan<- *LedgerJobSettledToStealth, jobId [][32]byte, worker []common.Address, stealthAddress []common.Address) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}
	var stealthAddressRule []interface{}
	for _, stealthAddressItem := range stealthAddress {
		stealthAddressRule = append(stealthAddressRule, stealthAddressItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "JobSettledToStealth", jobIdRule, workerRule, stealthAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerJobSettledToStealth)
				if err := _Ledger.contract.UnpackLog(event, "JobSettledToStealth", log); err != nil {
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

// ParseJobSettledToStealth is a log parse operation binding the contract event 0x39dce675120e661e7fc2ae7a2f82bc217ade4068b367e19a926fcf70050d7543.
//
// Solidity: event JobSettledToStealth(bytes32 indexed jobId, address indexed worker, address indexed stealthAddress, uint256 paidWei, uint256 networkTaxWei, uint256 poolTaxWei)
func (_Ledger *LedgerFilterer) ParseJobSettledToStealth(log types.Log) (*LedgerJobSettledToStealth, error) {
	event := new(LedgerJobSettledToStealth)
	if err := _Ledger.contract.UnpackLog(event, "JobSettledToStealth", log); err != nil {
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
	SlashedStakeWei  *big.Int
	SlashFractionBps uint16
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterJobSlashed is a free log retrieval operation binding the contract event 0xd8fc58b7aeb799741cc08ad727c5502236dd41d3950518d6e14dfba3789d6f66.
//
// Solidity: event JobSlashed(bytes32 indexed jobId, uint256 slashedStakeWei, uint16 slashFractionBps)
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
// Solidity: event JobSlashed(bytes32 indexed jobId, uint256 slashedStakeWei, uint16 slashFractionBps)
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
// Solidity: event JobSlashed(bytes32 indexed jobId, uint256 slashedStakeWei, uint16 slashFractionBps)
func (_Ledger *LedgerFilterer) ParseJobSlashed(log types.Log) (*LedgerJobSlashed, error) {
	event := new(LedgerJobSlashed)
	if err := _Ledger.contract.UnpackLog(event, "JobSlashed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerLockAdminReleasedIterator is returned from FilterLockAdminReleased and is used to iterate over the raw logs and unpacked data for LockAdminReleased events raised by the Ledger contract.
type LedgerLockAdminReleasedIterator struct {
	Event *LedgerLockAdminReleased // Event containing the contract specifics and raw log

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
func (it *LedgerLockAdminReleasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerLockAdminReleased)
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
		it.Event = new(LedgerLockAdminReleased)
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
func (it *LedgerLockAdminReleasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerLockAdminReleasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerLockAdminReleased represents a LockAdminReleased event raised by the Ledger contract.
type LedgerLockAdminReleased struct {
	JobId      [32]byte
	Worker     common.Address
	Publisher  common.Address
	StakeWei   *big.Int
	GrossWei   *big.Int
	ReasonHash [32]byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterLockAdminReleased is a free log retrieval operation binding the contract event 0x4614d33beb17b14b7548ec59b9afbe51304f0709f0825b4ed080552b3d5eef23.
//
// Solidity: event LockAdminReleased(bytes32 indexed jobId, address indexed worker, address indexed publisher, uint256 stakeWei, uint256 grossWei, bytes32 reasonHash)
func (_Ledger *LedgerFilterer) FilterLockAdminReleased(opts *bind.FilterOpts, jobId [][32]byte, worker []common.Address, publisher []common.Address) (*LedgerLockAdminReleasedIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}
	var publisherRule []interface{}
	for _, publisherItem := range publisher {
		publisherRule = append(publisherRule, publisherItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "LockAdminReleased", jobIdRule, workerRule, publisherRule)
	if err != nil {
		return nil, err
	}
	return &LedgerLockAdminReleasedIterator{contract: _Ledger.contract, event: "LockAdminReleased", logs: logs, sub: sub}, nil
}

// WatchLockAdminReleased is a free log subscription operation binding the contract event 0x4614d33beb17b14b7548ec59b9afbe51304f0709f0825b4ed080552b3d5eef23.
//
// Solidity: event LockAdminReleased(bytes32 indexed jobId, address indexed worker, address indexed publisher, uint256 stakeWei, uint256 grossWei, bytes32 reasonHash)
func (_Ledger *LedgerFilterer) WatchLockAdminReleased(opts *bind.WatchOpts, sink chan<- *LedgerLockAdminReleased, jobId [][32]byte, worker []common.Address, publisher []common.Address) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}
	var publisherRule []interface{}
	for _, publisherItem := range publisher {
		publisherRule = append(publisherRule, publisherItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "LockAdminReleased", jobIdRule, workerRule, publisherRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerLockAdminReleased)
				if err := _Ledger.contract.UnpackLog(event, "LockAdminReleased", log); err != nil {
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

// ParseLockAdminReleased is a log parse operation binding the contract event 0x4614d33beb17b14b7548ec59b9afbe51304f0709f0825b4ed080552b3d5eef23.
//
// Solidity: event LockAdminReleased(bytes32 indexed jobId, address indexed worker, address indexed publisher, uint256 stakeWei, uint256 grossWei, bytes32 reasonHash)
func (_Ledger *LedgerFilterer) ParseLockAdminReleased(log types.Log) (*LedgerLockAdminReleased, error) {
	event := new(LedgerLockAdminReleased)
	if err := _Ledger.contract.UnpackLog(event, "LockAdminReleased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerNetworkTaxUpdatedIterator is returned from FilterNetworkTaxUpdated and is used to iterate over the raw logs and unpacked data for NetworkTaxUpdated events raised by the Ledger contract.
type LedgerNetworkTaxUpdatedIterator struct {
	Event *LedgerNetworkTaxUpdated // Event containing the contract specifics and raw log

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
func (it *LedgerNetworkTaxUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerNetworkTaxUpdated)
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
		it.Event = new(LedgerNetworkTaxUpdated)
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
func (it *LedgerNetworkTaxUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerNetworkTaxUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerNetworkTaxUpdated represents a NetworkTaxUpdated event raised by the Ledger contract.
type LedgerNetworkTaxUpdated struct {
	OldBps uint16
	NewBps uint16
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterNetworkTaxUpdated is a free log retrieval operation binding the contract event 0xdbab5a3bb32fa5556597114380e74ad355084691c8df622b9dd179bf774e9dd8.
//
// Solidity: event NetworkTaxUpdated(uint16 oldBps, uint16 newBps)
func (_Ledger *LedgerFilterer) FilterNetworkTaxUpdated(opts *bind.FilterOpts) (*LedgerNetworkTaxUpdatedIterator, error) {

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "NetworkTaxUpdated")
	if err != nil {
		return nil, err
	}
	return &LedgerNetworkTaxUpdatedIterator{contract: _Ledger.contract, event: "NetworkTaxUpdated", logs: logs, sub: sub}, nil
}

// WatchNetworkTaxUpdated is a free log subscription operation binding the contract event 0xdbab5a3bb32fa5556597114380e74ad355084691c8df622b9dd179bf774e9dd8.
//
// Solidity: event NetworkTaxUpdated(uint16 oldBps, uint16 newBps)
func (_Ledger *LedgerFilterer) WatchNetworkTaxUpdated(opts *bind.WatchOpts, sink chan<- *LedgerNetworkTaxUpdated) (event.Subscription, error) {

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "NetworkTaxUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerNetworkTaxUpdated)
				if err := _Ledger.contract.UnpackLog(event, "NetworkTaxUpdated", log); err != nil {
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

// ParseNetworkTaxUpdated is a log parse operation binding the contract event 0xdbab5a3bb32fa5556597114380e74ad355084691c8df622b9dd179bf774e9dd8.
//
// Solidity: event NetworkTaxUpdated(uint16 oldBps, uint16 newBps)
func (_Ledger *LedgerFilterer) ParseNetworkTaxUpdated(log types.Log) (*LedgerNetworkTaxUpdated, error) {
	event := new(LedgerNetworkTaxUpdated)
	if err := _Ledger.contract.UnpackLog(event, "NetworkTaxUpdated", log); err != nil {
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

// LedgerRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the Ledger contract.
type LedgerRoleAdminChangedIterator struct {
	Event *LedgerRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *LedgerRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerRoleAdminChanged)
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
		it.Event = new(LedgerRoleAdminChanged)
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
func (it *LedgerRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerRoleAdminChanged represents a RoleAdminChanged event raised by the Ledger contract.
type LedgerRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Ledger *LedgerFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*LedgerRoleAdminChangedIterator, error) {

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

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &LedgerRoleAdminChangedIterator{contract: _Ledger.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Ledger *LedgerFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *LedgerRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerRoleAdminChanged)
				if err := _Ledger.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_Ledger *LedgerFilterer) ParseRoleAdminChanged(log types.Log) (*LedgerRoleAdminChanged, error) {
	event := new(LedgerRoleAdminChanged)
	if err := _Ledger.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the Ledger contract.
type LedgerRoleGrantedIterator struct {
	Event *LedgerRoleGranted // Event containing the contract specifics and raw log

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
func (it *LedgerRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerRoleGranted)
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
		it.Event = new(LedgerRoleGranted)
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
func (it *LedgerRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerRoleGranted represents a RoleGranted event raised by the Ledger contract.
type LedgerRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Ledger *LedgerFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*LedgerRoleGrantedIterator, error) {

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

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &LedgerRoleGrantedIterator{contract: _Ledger.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Ledger *LedgerFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *LedgerRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerRoleGranted)
				if err := _Ledger.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_Ledger *LedgerFilterer) ParseRoleGranted(log types.Log) (*LedgerRoleGranted, error) {
	event := new(LedgerRoleGranted)
	if err := _Ledger.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the Ledger contract.
type LedgerRoleRevokedIterator struct {
	Event *LedgerRoleRevoked // Event containing the contract specifics and raw log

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
func (it *LedgerRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerRoleRevoked)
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
		it.Event = new(LedgerRoleRevoked)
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
func (it *LedgerRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerRoleRevoked represents a RoleRevoked event raised by the Ledger contract.
type LedgerRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Ledger *LedgerFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*LedgerRoleRevokedIterator, error) {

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

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &LedgerRoleRevokedIterator{contract: _Ledger.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Ledger *LedgerFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *LedgerRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerRoleRevoked)
				if err := _Ledger.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_Ledger *LedgerFilterer) ParseRoleRevoked(log types.Log) (*LedgerRoleRevoked, error) {
	event := new(LedgerRoleRevoked)
	if err := _Ledger.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
	JobId     [32]byte
	Worker    common.Address
	Publisher common.Address
	StakeWei  *big.Int
	GrossWei  *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStakeLocked is a free log retrieval operation binding the contract event 0x4378d884b94a9cc72465dcdec90853ba143a8d5ec9c245d8b62084e6a9d4c073.
//
// Solidity: event StakeLocked(bytes32 indexed jobId, address indexed worker, address indexed publisher, uint256 stakeWei, uint256 grossWei)
func (_Ledger *LedgerFilterer) FilterStakeLocked(opts *bind.FilterOpts, jobId [][32]byte, worker []common.Address, publisher []common.Address) (*LedgerStakeLockedIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}
	var publisherRule []interface{}
	for _, publisherItem := range publisher {
		publisherRule = append(publisherRule, publisherItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "StakeLocked", jobIdRule, workerRule, publisherRule)
	if err != nil {
		return nil, err
	}
	return &LedgerStakeLockedIterator{contract: _Ledger.contract, event: "StakeLocked", logs: logs, sub: sub}, nil
}

// WatchStakeLocked is a free log subscription operation binding the contract event 0x4378d884b94a9cc72465dcdec90853ba143a8d5ec9c245d8b62084e6a9d4c073.
//
// Solidity: event StakeLocked(bytes32 indexed jobId, address indexed worker, address indexed publisher, uint256 stakeWei, uint256 grossWei)
func (_Ledger *LedgerFilterer) WatchStakeLocked(opts *bind.WatchOpts, sink chan<- *LedgerStakeLocked, jobId [][32]byte, worker []common.Address, publisher []common.Address) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}
	var publisherRule []interface{}
	for _, publisherItem := range publisher {
		publisherRule = append(publisherRule, publisherItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "StakeLocked", jobIdRule, workerRule, publisherRule)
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

// ParseStakeLocked is a log parse operation binding the contract event 0x4378d884b94a9cc72465dcdec90853ba143a8d5ec9c245d8b62084e6a9d4c073.
//
// Solidity: event StakeLocked(bytes32 indexed jobId, address indexed worker, address indexed publisher, uint256 stakeWei, uint256 grossWei)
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

// LedgerStealthAnnouncerUpdatedIterator is returned from FilterStealthAnnouncerUpdated and is used to iterate over the raw logs and unpacked data for StealthAnnouncerUpdated events raised by the Ledger contract.
type LedgerStealthAnnouncerUpdatedIterator struct {
	Event *LedgerStealthAnnouncerUpdated // Event containing the contract specifics and raw log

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
func (it *LedgerStealthAnnouncerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerStealthAnnouncerUpdated)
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
		it.Event = new(LedgerStealthAnnouncerUpdated)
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
func (it *LedgerStealthAnnouncerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerStealthAnnouncerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerStealthAnnouncerUpdated represents a StealthAnnouncerUpdated event raised by the Ledger contract.
type LedgerStealthAnnouncerUpdated struct {
	OldAnnouncer common.Address
	NewAnnouncer common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterStealthAnnouncerUpdated is a free log retrieval operation binding the contract event 0x4ae747fcf85fa32ac727cb354cc91e60141a1b350c676f54879d415159900ee8.
//
// Solidity: event StealthAnnouncerUpdated(address indexed oldAnnouncer, address indexed newAnnouncer)
func (_Ledger *LedgerFilterer) FilterStealthAnnouncerUpdated(opts *bind.FilterOpts, oldAnnouncer []common.Address, newAnnouncer []common.Address) (*LedgerStealthAnnouncerUpdatedIterator, error) {

	var oldAnnouncerRule []interface{}
	for _, oldAnnouncerItem := range oldAnnouncer {
		oldAnnouncerRule = append(oldAnnouncerRule, oldAnnouncerItem)
	}
	var newAnnouncerRule []interface{}
	for _, newAnnouncerItem := range newAnnouncer {
		newAnnouncerRule = append(newAnnouncerRule, newAnnouncerItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "StealthAnnouncerUpdated", oldAnnouncerRule, newAnnouncerRule)
	if err != nil {
		return nil, err
	}
	return &LedgerStealthAnnouncerUpdatedIterator{contract: _Ledger.contract, event: "StealthAnnouncerUpdated", logs: logs, sub: sub}, nil
}

// WatchStealthAnnouncerUpdated is a free log subscription operation binding the contract event 0x4ae747fcf85fa32ac727cb354cc91e60141a1b350c676f54879d415159900ee8.
//
// Solidity: event StealthAnnouncerUpdated(address indexed oldAnnouncer, address indexed newAnnouncer)
func (_Ledger *LedgerFilterer) WatchStealthAnnouncerUpdated(opts *bind.WatchOpts, sink chan<- *LedgerStealthAnnouncerUpdated, oldAnnouncer []common.Address, newAnnouncer []common.Address) (event.Subscription, error) {

	var oldAnnouncerRule []interface{}
	for _, oldAnnouncerItem := range oldAnnouncer {
		oldAnnouncerRule = append(oldAnnouncerRule, oldAnnouncerItem)
	}
	var newAnnouncerRule []interface{}
	for _, newAnnouncerItem := range newAnnouncer {
		newAnnouncerRule = append(newAnnouncerRule, newAnnouncerItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "StealthAnnouncerUpdated", oldAnnouncerRule, newAnnouncerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerStealthAnnouncerUpdated)
				if err := _Ledger.contract.UnpackLog(event, "StealthAnnouncerUpdated", log); err != nil {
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

// ParseStealthAnnouncerUpdated is a log parse operation binding the contract event 0x4ae747fcf85fa32ac727cb354cc91e60141a1b350c676f54879d415159900ee8.
//
// Solidity: event StealthAnnouncerUpdated(address indexed oldAnnouncer, address indexed newAnnouncer)
func (_Ledger *LedgerFilterer) ParseStealthAnnouncerUpdated(log types.Log) (*LedgerStealthAnnouncerUpdated, error) {
	event := new(LedgerStealthAnnouncerUpdated)
	if err := _Ledger.contract.UnpackLog(event, "StealthAnnouncerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerStealthCommittedIterator is returned from FilterStealthCommitted and is used to iterate over the raw logs and unpacked data for StealthCommitted events raised by the Ledger contract.
type LedgerStealthCommittedIterator struct {
	Event *LedgerStealthCommitted // Event containing the contract specifics and raw log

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
func (it *LedgerStealthCommittedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerStealthCommitted)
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
		it.Event = new(LedgerStealthCommitted)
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
func (it *LedgerStealthCommittedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerStealthCommittedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerStealthCommitted represents a StealthCommitted event raised by the Ledger contract.
type LedgerStealthCommitted struct {
	JobId          [32]byte
	StealthAddress common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterStealthCommitted is a free log retrieval operation binding the contract event 0x91613496a51594a85b3bb3cb59263040e551b84fe9d50c64d88def03ddd2f8a4.
//
// Solidity: event StealthCommitted(bytes32 indexed jobId, address indexed stealthAddress)
func (_Ledger *LedgerFilterer) FilterStealthCommitted(opts *bind.FilterOpts, jobId [][32]byte, stealthAddress []common.Address) (*LedgerStealthCommittedIterator, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var stealthAddressRule []interface{}
	for _, stealthAddressItem := range stealthAddress {
		stealthAddressRule = append(stealthAddressRule, stealthAddressItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "StealthCommitted", jobIdRule, stealthAddressRule)
	if err != nil {
		return nil, err
	}
	return &LedgerStealthCommittedIterator{contract: _Ledger.contract, event: "StealthCommitted", logs: logs, sub: sub}, nil
}

// WatchStealthCommitted is a free log subscription operation binding the contract event 0x91613496a51594a85b3bb3cb59263040e551b84fe9d50c64d88def03ddd2f8a4.
//
// Solidity: event StealthCommitted(bytes32 indexed jobId, address indexed stealthAddress)
func (_Ledger *LedgerFilterer) WatchStealthCommitted(opts *bind.WatchOpts, sink chan<- *LedgerStealthCommitted, jobId [][32]byte, stealthAddress []common.Address) (event.Subscription, error) {

	var jobIdRule []interface{}
	for _, jobIdItem := range jobId {
		jobIdRule = append(jobIdRule, jobIdItem)
	}
	var stealthAddressRule []interface{}
	for _, stealthAddressItem := range stealthAddress {
		stealthAddressRule = append(stealthAddressRule, stealthAddressItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "StealthCommitted", jobIdRule, stealthAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerStealthCommitted)
				if err := _Ledger.contract.UnpackLog(event, "StealthCommitted", log); err != nil {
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

// ParseStealthCommitted is a log parse operation binding the contract event 0x91613496a51594a85b3bb3cb59263040e551b84fe9d50c64d88def03ddd2f8a4.
//
// Solidity: event StealthCommitted(bytes32 indexed jobId, address indexed stealthAddress)
func (_Ledger *LedgerFilterer) ParseStealthCommitted(log types.Log) (*LedgerStealthCommitted, error) {
	event := new(LedgerStealthCommitted)
	if err := _Ledger.contract.UnpackLog(event, "StealthCommitted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LedgerUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the Ledger contract.
type LedgerUpgradedIterator struct {
	Event *LedgerUpgraded // Event containing the contract specifics and raw log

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
func (it *LedgerUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LedgerUpgraded)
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
		it.Event = new(LedgerUpgraded)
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
func (it *LedgerUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LedgerUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LedgerUpgraded represents a Upgraded event raised by the Ledger contract.
type LedgerUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Ledger *LedgerFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*LedgerUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _Ledger.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &LedgerUpgradedIterator{contract: _Ledger.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Ledger *LedgerFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *LedgerUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _Ledger.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LedgerUpgraded)
				if err := _Ledger.contract.UnpackLog(event, "Upgraded", log); err != nil {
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
func (_Ledger *LedgerFilterer) ParseUpgraded(log types.Log) (*LedgerUpgraded, error) {
	event := new(LedgerUpgraded)
	if err := _Ledger.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
