// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"bytes"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = bytes.Equal
	_ = errors.New
	_ = big.NewInt
	_ = common.Big1
	_ = types.BloomLookup
	_ = abi.ConvertType
)

// CapitalCallsCall is an auto generated low-level Go binding around an user-defined struct.
type CapitalCallsCall struct {
	CumulativeBpsBefore *big.Int
	CumulativeBpsAfter  *big.Int
	Deadline            uint64
}

// CapitalCallsMetaData contains all meta data concerning the CapitalCalls contract.
var CapitalCallsMetaData = bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"initialOwner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"paymentToken_\",\"type\":\"address\",\"internalType\":\"contractIERC20\"},{\"name\":\"treasury_\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"BPS_DENOMINATOR\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"amountDue\",\"inputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"investor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"callCount\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"calledBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"commitmentOf\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getCall\",\"inputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structCapitalCalls.Call\",\"components\":[{\"name\":\"cumulativeBpsBefore\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"cumulativeBpsAfter\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"investorAt\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"investorCount\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isInvestor\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"openCall\",\"inputs\":[{\"name\":\"bps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"outstanding\",\"inputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"investor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"paidAmount\",\"inputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"investor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pay\",\"inputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"paymentToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setCommitment\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"totalCalledFor\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalCommitted\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalPaid\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalWithdrawn\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"treasury\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdraw\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdrawable\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"CallOpened\",\"inputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"bps\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"cumulativeBps\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CommitmentSet\",\"inputs\":[{\"name\":\"investor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PaymentReceived\",\"inputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"investor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"paidInCall\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Withdrawn\",\"inputs\":[{\"name\":\"treasury\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"totalWithdrawn\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AmountExceedsOutstanding\",\"inputs\":[{\"name\":\"outstanding\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"AmountExceedsWithdrawable\",\"inputs\":[{\"name\":\"withdrawable\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"CallExceedsCommitments\",\"inputs\":[{\"name\":\"calledBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"requestedBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"CallExpired\",\"inputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]},{\"type\":\"error\",\"name\":\"CommitmentsFrozen\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"DeadlineNotInFuture\",\"inputs\":[{\"name\":\"deadline\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]},{\"type\":\"error\",\"name\":\"NoInvestors\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInvestor\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"SafeERC20FailedOperation\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"UnknownCall\",\"inputs\":[{\"name\":\"callId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ZeroAddress\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroAmount\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroBps\",\"inputs\":[]}]",
	ID:  "CapitalCalls",
}

// CapitalCalls is an auto generated Go binding around an Ethereum contract.
type CapitalCalls struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *CapitalCalls) GetABI() abi.ABI {
	return c.abi
}

// NewCapitalCalls creates a new instance of CapitalCalls.
func NewCapitalCalls() *CapitalCalls {
	parsed, err := CapitalCallsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &CapitalCalls{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *CapitalCalls) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address initialOwner, address paymentToken_, address treasury_) returns()
func (capitalCalls *CapitalCalls) PackConstructor(initialOwner common.Address, paymentToken_ common.Address, treasury_ common.Address) []byte {
	enc, err := capitalCalls.abi.Pack("", initialOwner, paymentToken_, treasury_)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBPSDENOMINATOR is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe1a45218.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function BPS_DENOMINATOR() view returns(uint256)
func (capitalCalls *CapitalCalls) PackBPSDENOMINATOR() []byte {
	enc, err := capitalCalls.abi.Pack("BPS_DENOMINATOR")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBPSDENOMINATOR is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe1a45218.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function BPS_DENOMINATOR() view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackBPSDENOMINATOR() ([]byte, error) {
	return capitalCalls.abi.Pack("BPS_DENOMINATOR")
}

// UnpackBPSDENOMINATOR is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe1a45218.
//
// Solidity: function BPS_DENOMINATOR() view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackBPSDENOMINATOR(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("BPS_DENOMINATOR", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackAmountDue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb30801cd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function amountDue(uint256 callId, address investor) view returns(uint256)
func (capitalCalls *CapitalCalls) PackAmountDue(callId *big.Int, investor common.Address) []byte {
	enc, err := capitalCalls.abi.Pack("amountDue", callId, investor)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAmountDue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb30801cd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function amountDue(uint256 callId, address investor) view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackAmountDue(callId *big.Int, investor common.Address) ([]byte, error) {
	return capitalCalls.abi.Pack("amountDue", callId, investor)
}

// UnpackAmountDue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb30801cd.
//
// Solidity: function amountDue(uint256 callId, address investor) view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackAmountDue(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("amountDue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackCallCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4b28f9a2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function callCount() view returns(uint256)
func (capitalCalls *CapitalCalls) PackCallCount() []byte {
	enc, err := capitalCalls.abi.Pack("callCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCallCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4b28f9a2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function callCount() view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackCallCount() ([]byte, error) {
	return capitalCalls.abi.Pack("callCount")
}

// UnpackCallCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4b28f9a2.
//
// Solidity: function callCount() view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackCallCount(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("callCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackCalledBps is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe01c7b74.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function calledBps() view returns(uint256)
func (capitalCalls *CapitalCalls) PackCalledBps() []byte {
	enc, err := capitalCalls.abi.Pack("calledBps")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCalledBps is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe01c7b74.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function calledBps() view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackCalledBps() ([]byte, error) {
	return capitalCalls.abi.Pack("calledBps")
}

// UnpackCalledBps is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe01c7b74.
//
// Solidity: function calledBps() view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackCalledBps(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("calledBps", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackCommitmentOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf662b881.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function commitmentOf(address investor) view returns(uint256 amount)
func (capitalCalls *CapitalCalls) PackCommitmentOf(investor common.Address) []byte {
	enc, err := capitalCalls.abi.Pack("commitmentOf", investor)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCommitmentOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf662b881.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function commitmentOf(address investor) view returns(uint256 amount)
func (capitalCalls *CapitalCalls) TryPackCommitmentOf(investor common.Address) ([]byte, error) {
	return capitalCalls.abi.Pack("commitmentOf", investor)
}

// UnpackCommitmentOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf662b881.
//
// Solidity: function commitmentOf(address investor) view returns(uint256 amount)
func (capitalCalls *CapitalCalls) UnpackCommitmentOf(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("commitmentOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetCall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a320581.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCall(uint256 callId) view returns((uint256,uint256,uint64))
func (capitalCalls *CapitalCalls) PackGetCall(callId *big.Int) []byte {
	enc, err := capitalCalls.abi.Pack("getCall", callId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a320581.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCall(uint256 callId) view returns((uint256,uint256,uint64))
func (capitalCalls *CapitalCalls) TryPackGetCall(callId *big.Int) ([]byte, error) {
	return capitalCalls.abi.Pack("getCall", callId)
}

// UnpackGetCall is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3a320581.
//
// Solidity: function getCall(uint256 callId) view returns((uint256,uint256,uint64))
func (capitalCalls *CapitalCalls) UnpackGetCall(data []byte) (CapitalCallsCall, error) {
	out, err := capitalCalls.abi.Unpack("getCall", data)
	if err != nil {
		return *new(CapitalCallsCall), err
	}
	out0 := *abi.ConvertType(out[0], new(CapitalCallsCall)).(*CapitalCallsCall)
	return out0, nil
}

// PackInvestorAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8454b818.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function investorAt(uint256 index) view returns(address)
func (capitalCalls *CapitalCalls) PackInvestorAt(index *big.Int) []byte {
	enc, err := capitalCalls.abi.Pack("investorAt", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInvestorAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8454b818.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function investorAt(uint256 index) view returns(address)
func (capitalCalls *CapitalCalls) TryPackInvestorAt(index *big.Int) ([]byte, error) {
	return capitalCalls.abi.Pack("investorAt", index)
}

// UnpackInvestorAt is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8454b818.
//
// Solidity: function investorAt(uint256 index) view returns(address)
func (capitalCalls *CapitalCalls) UnpackInvestorAt(data []byte) (common.Address, error) {
	out, err := capitalCalls.abi.Unpack("investorAt", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackInvestorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd7e64c00.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function investorCount() view returns(uint256)
func (capitalCalls *CapitalCalls) PackInvestorCount() []byte {
	enc, err := capitalCalls.abi.Pack("investorCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInvestorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd7e64c00.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function investorCount() view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackInvestorCount() ([]byte, error) {
	return capitalCalls.abi.Pack("investorCount")
}

// UnpackInvestorCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd7e64c00.
//
// Solidity: function investorCount() view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackInvestorCount(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("investorCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackIsInvestor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcee2a9cf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isInvestor(address account) view returns(bool)
func (capitalCalls *CapitalCalls) PackIsInvestor(account common.Address) []byte {
	enc, err := capitalCalls.abi.Pack("isInvestor", account)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsInvestor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcee2a9cf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isInvestor(address account) view returns(bool)
func (capitalCalls *CapitalCalls) TryPackIsInvestor(account common.Address) ([]byte, error) {
	return capitalCalls.abi.Pack("isInvestor", account)
}

// UnpackIsInvestor is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcee2a9cf.
//
// Solidity: function isInvestor(address account) view returns(bool)
func (capitalCalls *CapitalCalls) UnpackIsInvestor(data []byte) (bool, error) {
	out, err := capitalCalls.abi.Unpack("isInvestor", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackOpenCall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x12dc9c5c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function openCall(uint256 bps, uint64 deadline) returns(uint256 callId)
func (capitalCalls *CapitalCalls) PackOpenCall(bps *big.Int, deadline uint64) []byte {
	enc, err := capitalCalls.abi.Pack("openCall", bps, deadline)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOpenCall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x12dc9c5c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function openCall(uint256 bps, uint64 deadline) returns(uint256 callId)
func (capitalCalls *CapitalCalls) TryPackOpenCall(bps *big.Int, deadline uint64) ([]byte, error) {
	return capitalCalls.abi.Pack("openCall", bps, deadline)
}

// UnpackOpenCall is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x12dc9c5c.
//
// Solidity: function openCall(uint256 bps, uint64 deadline) returns(uint256 callId)
func (capitalCalls *CapitalCalls) UnpackOpenCall(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("openCall", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackOutstanding is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x320bce5d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function outstanding(uint256 callId, address investor) view returns(uint256)
func (capitalCalls *CapitalCalls) PackOutstanding(callId *big.Int, investor common.Address) []byte {
	enc, err := capitalCalls.abi.Pack("outstanding", callId, investor)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOutstanding is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x320bce5d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function outstanding(uint256 callId, address investor) view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackOutstanding(callId *big.Int, investor common.Address) ([]byte, error) {
	return capitalCalls.abi.Pack("outstanding", callId, investor)
}

// UnpackOutstanding is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x320bce5d.
//
// Solidity: function outstanding(uint256 callId, address investor) view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackOutstanding(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("outstanding", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (capitalCalls *CapitalCalls) PackOwner() []byte {
	enc, err := capitalCalls.abi.Pack("owner")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function owner() view returns(address)
func (capitalCalls *CapitalCalls) TryPackOwner() ([]byte, error) {
	return capitalCalls.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (capitalCalls *CapitalCalls) UnpackOwner(data []byte) (common.Address, error) {
	out, err := capitalCalls.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackPaidAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x999a27fe.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function paidAmount(uint256 callId, address investor) view returns(uint256 amount)
func (capitalCalls *CapitalCalls) PackPaidAmount(callId *big.Int, investor common.Address) []byte {
	enc, err := capitalCalls.abi.Pack("paidAmount", callId, investor)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPaidAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x999a27fe.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function paidAmount(uint256 callId, address investor) view returns(uint256 amount)
func (capitalCalls *CapitalCalls) TryPackPaidAmount(callId *big.Int, investor common.Address) ([]byte, error) {
	return capitalCalls.abi.Pack("paidAmount", callId, investor)
}

// UnpackPaidAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x999a27fe.
//
// Solidity: function paidAmount(uint256 callId, address investor) view returns(uint256 amount)
func (capitalCalls *CapitalCalls) UnpackPaidAmount(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("paidAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef48eee6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function pay(uint256 callId, uint256 amount) returns()
func (capitalCalls *CapitalCalls) PackPay(callId *big.Int, amount *big.Int) []byte {
	enc, err := capitalCalls.abi.Pack("pay", callId, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef48eee6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function pay(uint256 callId, uint256 amount) returns()
func (capitalCalls *CapitalCalls) TryPackPay(callId *big.Int, amount *big.Int) ([]byte, error) {
	return capitalCalls.abi.Pack("pay", callId, amount)
}

// PackPaymentToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3013ce29.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function paymentToken() view returns(address)
func (capitalCalls *CapitalCalls) PackPaymentToken() []byte {
	enc, err := capitalCalls.abi.Pack("paymentToken")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPaymentToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3013ce29.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function paymentToken() view returns(address)
func (capitalCalls *CapitalCalls) TryPackPaymentToken() ([]byte, error) {
	return capitalCalls.abi.Pack("paymentToken")
}

// UnpackPaymentToken is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3013ce29.
//
// Solidity: function paymentToken() view returns(address)
func (capitalCalls *CapitalCalls) UnpackPaymentToken(data []byte) (common.Address, error) {
	out, err := capitalCalls.abi.Unpack("paymentToken", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackRenounceOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x715018a6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function renounceOwnership() returns()
func (capitalCalls *CapitalCalls) PackRenounceOwnership() []byte {
	enc, err := capitalCalls.abi.Pack("renounceOwnership")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRenounceOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x715018a6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function renounceOwnership() returns()
func (capitalCalls *CapitalCalls) TryPackRenounceOwnership() ([]byte, error) {
	return capitalCalls.abi.Pack("renounceOwnership")
}

// PackSetCommitment is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x73c69781.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setCommitment(address investor, uint256 amount) returns()
func (capitalCalls *CapitalCalls) PackSetCommitment(investor common.Address, amount *big.Int) []byte {
	enc, err := capitalCalls.abi.Pack("setCommitment", investor, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetCommitment is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x73c69781.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setCommitment(address investor, uint256 amount) returns()
func (capitalCalls *CapitalCalls) TryPackSetCommitment(investor common.Address, amount *big.Int) ([]byte, error) {
	return capitalCalls.abi.Pack("setCommitment", investor, amount)
}

// PackTotalCalledFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0b610580.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalCalledFor(address investor) view returns(uint256)
func (capitalCalls *CapitalCalls) PackTotalCalledFor(investor common.Address) []byte {
	enc, err := capitalCalls.abi.Pack("totalCalledFor", investor)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotalCalledFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0b610580.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function totalCalledFor(address investor) view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackTotalCalledFor(investor common.Address) ([]byte, error) {
	return capitalCalls.abi.Pack("totalCalledFor", investor)
}

// UnpackTotalCalledFor is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0b610580.
//
// Solidity: function totalCalledFor(address investor) view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackTotalCalledFor(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("totalCalledFor", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTotalCommitted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d3231d4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalCommitted() view returns(uint256)
func (capitalCalls *CapitalCalls) PackTotalCommitted() []byte {
	enc, err := capitalCalls.abi.Pack("totalCommitted")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotalCommitted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d3231d4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function totalCommitted() view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackTotalCommitted() ([]byte, error) {
	return capitalCalls.abi.Pack("totalCommitted")
}

// UnpackTotalCommitted is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1d3231d4.
//
// Solidity: function totalCommitted() view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackTotalCommitted(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("totalCommitted", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTotalPaid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe7b0f666.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalPaid() view returns(uint256)
func (capitalCalls *CapitalCalls) PackTotalPaid() []byte {
	enc, err := capitalCalls.abi.Pack("totalPaid")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotalPaid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe7b0f666.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function totalPaid() view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackTotalPaid() ([]byte, error) {
	return capitalCalls.abi.Pack("totalPaid")
}

// UnpackTotalPaid is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe7b0f666.
//
// Solidity: function totalPaid() view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackTotalPaid(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("totalPaid", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTotalWithdrawn is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4b319713.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalWithdrawn() view returns(uint256)
func (capitalCalls *CapitalCalls) PackTotalWithdrawn() []byte {
	enc, err := capitalCalls.abi.Pack("totalWithdrawn")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotalWithdrawn is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4b319713.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function totalWithdrawn() view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackTotalWithdrawn() ([]byte, error) {
	return capitalCalls.abi.Pack("totalWithdrawn")
}

// UnpackTotalWithdrawn is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4b319713.
//
// Solidity: function totalWithdrawn() view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackTotalWithdrawn(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("totalWithdrawn", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTransferOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2fde38b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (capitalCalls *CapitalCalls) PackTransferOwnership(newOwner common.Address) []byte {
	enc, err := capitalCalls.abi.Pack("transferOwnership", newOwner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2fde38b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (capitalCalls *CapitalCalls) TryPackTransferOwnership(newOwner common.Address) ([]byte, error) {
	return capitalCalls.abi.Pack("transferOwnership", newOwner)
}

// PackTreasury is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x61d027b3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function treasury() view returns(address)
func (capitalCalls *CapitalCalls) PackTreasury() []byte {
	enc, err := capitalCalls.abi.Pack("treasury")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTreasury is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x61d027b3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function treasury() view returns(address)
func (capitalCalls *CapitalCalls) TryPackTreasury() ([]byte, error) {
	return capitalCalls.abi.Pack("treasury")
}

// UnpackTreasury is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (capitalCalls *CapitalCalls) UnpackTreasury(data []byte) (common.Address, error) {
	out, err := capitalCalls.abi.Unpack("treasury", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2e1a7d4d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdraw(uint256 amount) returns()
func (capitalCalls *CapitalCalls) PackWithdraw(amount *big.Int) []byte {
	enc, err := capitalCalls.abi.Pack("withdraw", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2e1a7d4d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdraw(uint256 amount) returns()
func (capitalCalls *CapitalCalls) TryPackWithdraw(amount *big.Int) ([]byte, error) {
	return capitalCalls.abi.Pack("withdraw", amount)
}

// PackWithdrawable is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x50188301.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawable() view returns(uint256)
func (capitalCalls *CapitalCalls) PackWithdrawable() []byte {
	enc, err := capitalCalls.abi.Pack("withdrawable")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawable is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x50188301.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawable() view returns(uint256)
func (capitalCalls *CapitalCalls) TryPackWithdrawable() ([]byte, error) {
	return capitalCalls.abi.Pack("withdrawable")
}

// UnpackWithdrawable is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x50188301.
//
// Solidity: function withdrawable() view returns(uint256)
func (capitalCalls *CapitalCalls) UnpackWithdrawable(data []byte) (*big.Int, error) {
	out, err := capitalCalls.abi.Unpack("withdrawable", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// CapitalCallsCallOpened represents a CallOpened event raised by the CapitalCalls contract.
type CapitalCallsCallOpened struct {
	CallId        *big.Int
	Bps           *big.Int
	CumulativeBps *big.Int
	Deadline      uint64
	Raw           *types.Log // Blockchain specific contextual infos
}

const CapitalCallsCallOpenedEventName = "CallOpened"

// ContractEventName returns the user-defined event name.
func (CapitalCallsCallOpened) ContractEventName() string {
	return CapitalCallsCallOpenedEventName
}

// UnpackCallOpenedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event CallOpened(uint256 indexed callId, uint256 bps, uint256 cumulativeBps, uint64 deadline)
func (capitalCalls *CapitalCalls) UnpackCallOpenedEvent(log *types.Log) (*CapitalCallsCallOpened, error) {
	event := "CallOpened"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != capitalCalls.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(CapitalCallsCallOpened)
	if len(log.Data) > 0 {
		if err := capitalCalls.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range capitalCalls.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// CapitalCallsCommitmentSet represents a CommitmentSet event raised by the CapitalCalls contract.
type CapitalCallsCommitmentSet struct {
	Investor common.Address
	Amount   *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const CapitalCallsCommitmentSetEventName = "CommitmentSet"

// ContractEventName returns the user-defined event name.
func (CapitalCallsCommitmentSet) ContractEventName() string {
	return CapitalCallsCommitmentSetEventName
}

// UnpackCommitmentSetEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event CommitmentSet(address indexed investor, uint256 amount)
func (capitalCalls *CapitalCalls) UnpackCommitmentSetEvent(log *types.Log) (*CapitalCallsCommitmentSet, error) {
	event := "CommitmentSet"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != capitalCalls.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(CapitalCallsCommitmentSet)
	if len(log.Data) > 0 {
		if err := capitalCalls.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range capitalCalls.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// CapitalCallsOwnershipTransferred represents a OwnershipTransferred event raised by the CapitalCalls contract.
type CapitalCallsOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           *types.Log // Blockchain specific contextual infos
}

const CapitalCallsOwnershipTransferredEventName = "OwnershipTransferred"

// ContractEventName returns the user-defined event name.
func (CapitalCallsOwnershipTransferred) ContractEventName() string {
	return CapitalCallsOwnershipTransferredEventName
}

// UnpackOwnershipTransferredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (capitalCalls *CapitalCalls) UnpackOwnershipTransferredEvent(log *types.Log) (*CapitalCallsOwnershipTransferred, error) {
	event := "OwnershipTransferred"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != capitalCalls.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(CapitalCallsOwnershipTransferred)
	if len(log.Data) > 0 {
		if err := capitalCalls.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range capitalCalls.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// CapitalCallsPaymentReceived represents a PaymentReceived event raised by the CapitalCalls contract.
type CapitalCallsPaymentReceived struct {
	CallId     *big.Int
	Investor   common.Address
	Amount     *big.Int
	PaidInCall *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const CapitalCallsPaymentReceivedEventName = "PaymentReceived"

// ContractEventName returns the user-defined event name.
func (CapitalCallsPaymentReceived) ContractEventName() string {
	return CapitalCallsPaymentReceivedEventName
}

// UnpackPaymentReceivedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PaymentReceived(uint256 indexed callId, address indexed investor, uint256 amount, uint256 paidInCall)
func (capitalCalls *CapitalCalls) UnpackPaymentReceivedEvent(log *types.Log) (*CapitalCallsPaymentReceived, error) {
	event := "PaymentReceived"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != capitalCalls.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(CapitalCallsPaymentReceived)
	if len(log.Data) > 0 {
		if err := capitalCalls.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range capitalCalls.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// CapitalCallsWithdrawn represents a Withdrawn event raised by the CapitalCalls contract.
type CapitalCallsWithdrawn struct {
	Treasury       common.Address
	Amount         *big.Int
	TotalWithdrawn *big.Int
	Raw            *types.Log // Blockchain specific contextual infos
}

const CapitalCallsWithdrawnEventName = "Withdrawn"

// ContractEventName returns the user-defined event name.
func (CapitalCallsWithdrawn) ContractEventName() string {
	return CapitalCallsWithdrawnEventName
}

// UnpackWithdrawnEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Withdrawn(address indexed treasury, uint256 amount, uint256 totalWithdrawn)
func (capitalCalls *CapitalCalls) UnpackWithdrawnEvent(log *types.Log) (*CapitalCallsWithdrawn, error) {
	event := "Withdrawn"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != capitalCalls.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(CapitalCallsWithdrawn)
	if len(log.Data) > 0 {
		if err := capitalCalls.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range capitalCalls.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (capitalCalls *CapitalCalls) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["AmountExceedsOutstanding"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackAmountExceedsOutstandingError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["AmountExceedsWithdrawable"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackAmountExceedsWithdrawableError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["CallExceedsCommitments"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackCallExceedsCommitmentsError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["CallExpired"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackCallExpiredError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["CommitmentsFrozen"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackCommitmentsFrozenError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["DeadlineNotInFuture"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackDeadlineNotInFutureError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["NoInvestors"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackNoInvestorsError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["NotInvestor"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackNotInvestorError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["OwnableInvalidOwner"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackOwnableInvalidOwnerError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["OwnableUnauthorizedAccount"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackOwnableUnauthorizedAccountError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["SafeERC20FailedOperation"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackSafeERC20FailedOperationError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["UnknownCall"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackUnknownCallError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["ZeroAddress"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackZeroAddressError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["ZeroAmount"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackZeroAmountError(raw[4:])
	}
	if bytes.Equal(raw[:4], capitalCalls.abi.Errors["ZeroBps"].ID.Bytes()[:4]) {
		return capitalCalls.UnpackZeroBpsError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// CapitalCallsAmountExceedsOutstanding represents a AmountExceedsOutstanding error raised by the CapitalCalls contract.
type CapitalCallsAmountExceedsOutstanding struct {
	Outstanding *big.Int
	Amount      *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AmountExceedsOutstanding(uint256 outstanding, uint256 amount)
func CapitalCallsAmountExceedsOutstandingErrorID() common.Hash {
	return common.HexToHash("0x9fdf9464b8a689b1d598aceef5a5fb62f024306e8f0f7a3301e46275490f39c1")
}

// UnpackAmountExceedsOutstandingError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AmountExceedsOutstanding(uint256 outstanding, uint256 amount)
func (capitalCalls *CapitalCalls) UnpackAmountExceedsOutstandingError(raw []byte) (*CapitalCallsAmountExceedsOutstanding, error) {
	out := new(CapitalCallsAmountExceedsOutstanding)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "AmountExceedsOutstanding", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsAmountExceedsWithdrawable represents a AmountExceedsWithdrawable error raised by the CapitalCalls contract.
type CapitalCallsAmountExceedsWithdrawable struct {
	Withdrawable *big.Int
	Amount       *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error AmountExceedsWithdrawable(uint256 withdrawable, uint256 amount)
func CapitalCallsAmountExceedsWithdrawableErrorID() common.Hash {
	return common.HexToHash("0xfc58f65975f7c04d19df70bb68ca6531ee404f1ba0429ba2c3011380a92e08d7")
}

// UnpackAmountExceedsWithdrawableError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error AmountExceedsWithdrawable(uint256 withdrawable, uint256 amount)
func (capitalCalls *CapitalCalls) UnpackAmountExceedsWithdrawableError(raw []byte) (*CapitalCallsAmountExceedsWithdrawable, error) {
	out := new(CapitalCallsAmountExceedsWithdrawable)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "AmountExceedsWithdrawable", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsCallExceedsCommitments represents a CallExceedsCommitments error raised by the CapitalCalls contract.
type CapitalCallsCallExceedsCommitments struct {
	CalledBps    *big.Int
	RequestedBps *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error CallExceedsCommitments(uint256 calledBps, uint256 requestedBps)
func CapitalCallsCallExceedsCommitmentsErrorID() common.Hash {
	return common.HexToHash("0xb871961d9a6eacec1db8e05cec4a279a4f370a4212f8c4a78e99306c1c411994")
}

// UnpackCallExceedsCommitmentsError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error CallExceedsCommitments(uint256 calledBps, uint256 requestedBps)
func (capitalCalls *CapitalCalls) UnpackCallExceedsCommitmentsError(raw []byte) (*CapitalCallsCallExceedsCommitments, error) {
	out := new(CapitalCallsCallExceedsCommitments)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "CallExceedsCommitments", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsCallExpired represents a CallExpired error raised by the CapitalCalls contract.
type CapitalCallsCallExpired struct {
	CallId   *big.Int
	Deadline uint64
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error CallExpired(uint256 callId, uint64 deadline)
func CapitalCallsCallExpiredErrorID() common.Hash {
	return common.HexToHash("0x56cdd2713518b47055cc2b4fd2dc7538c038b32e1c84271d5d619d3d8879f4b2")
}

// UnpackCallExpiredError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error CallExpired(uint256 callId, uint64 deadline)
func (capitalCalls *CapitalCalls) UnpackCallExpiredError(raw []byte) (*CapitalCallsCallExpired, error) {
	out := new(CapitalCallsCallExpired)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "CallExpired", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsCommitmentsFrozen represents a CommitmentsFrozen error raised by the CapitalCalls contract.
type CapitalCallsCommitmentsFrozen struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error CommitmentsFrozen()
func CapitalCallsCommitmentsFrozenErrorID() common.Hash {
	return common.HexToHash("0x1284940f0d299cb3ea550b7d73baa4f65b6c55ad437e42bc4ed819f24f356e9e")
}

// UnpackCommitmentsFrozenError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error CommitmentsFrozen()
func (capitalCalls *CapitalCalls) UnpackCommitmentsFrozenError(raw []byte) (*CapitalCallsCommitmentsFrozen, error) {
	out := new(CapitalCallsCommitmentsFrozen)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "CommitmentsFrozen", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsDeadlineNotInFuture represents a DeadlineNotInFuture error raised by the CapitalCalls contract.
type CapitalCallsDeadlineNotInFuture struct {
	Deadline uint64
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error DeadlineNotInFuture(uint64 deadline)
func CapitalCallsDeadlineNotInFutureErrorID() common.Hash {
	return common.HexToHash("0xf4f970ec2d05a99260f84c607a7c1b680419b685ccdd3975c6858e1f1e785e6b")
}

// UnpackDeadlineNotInFutureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error DeadlineNotInFuture(uint64 deadline)
func (capitalCalls *CapitalCalls) UnpackDeadlineNotInFutureError(raw []byte) (*CapitalCallsDeadlineNotInFuture, error) {
	out := new(CapitalCallsDeadlineNotInFuture)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "DeadlineNotInFuture", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsNoInvestors represents a NoInvestors error raised by the CapitalCalls contract.
type CapitalCallsNoInvestors struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NoInvestors()
func CapitalCallsNoInvestorsErrorID() common.Hash {
	return common.HexToHash("0x5d7f33bdd1868503ef600e90e3e7973d09a87602bf29d7526eac5d53d0804dc8")
}

// UnpackNoInvestorsError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NoInvestors()
func (capitalCalls *CapitalCalls) UnpackNoInvestorsError(raw []byte) (*CapitalCallsNoInvestors, error) {
	out := new(CapitalCallsNoInvestors)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "NoInvestors", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsNotInvestor represents a NotInvestor error raised by the CapitalCalls contract.
type CapitalCallsNotInvestor struct {
	Account common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NotInvestor(address account)
func CapitalCallsNotInvestorErrorID() common.Hash {
	return common.HexToHash("0xb72a4255ffddcdbcac3ad1c4489f297ad1b8b2571aa27ba3d0328935981f6bc0")
}

// UnpackNotInvestorError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NotInvestor(address account)
func (capitalCalls *CapitalCalls) UnpackNotInvestorError(raw []byte) (*CapitalCallsNotInvestor, error) {
	out := new(CapitalCallsNotInvestor)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "NotInvestor", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsOwnableInvalidOwner represents a OwnableInvalidOwner error raised by the CapitalCalls contract.
type CapitalCallsOwnableInvalidOwner struct {
	Owner common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OwnableInvalidOwner(address owner)
func CapitalCallsOwnableInvalidOwnerErrorID() common.Hash {
	return common.HexToHash("0x1e4fbdf7f3ef8bcaa855599e3abf48b232380f183f08f6f813d9ffa5bd585188")
}

// UnpackOwnableInvalidOwnerError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OwnableInvalidOwner(address owner)
func (capitalCalls *CapitalCalls) UnpackOwnableInvalidOwnerError(raw []byte) (*CapitalCallsOwnableInvalidOwner, error) {
	out := new(CapitalCallsOwnableInvalidOwner)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "OwnableInvalidOwner", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsOwnableUnauthorizedAccount represents a OwnableUnauthorizedAccount error raised by the CapitalCalls contract.
type CapitalCallsOwnableUnauthorizedAccount struct {
	Account common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error OwnableUnauthorizedAccount(address account)
func CapitalCallsOwnableUnauthorizedAccountErrorID() common.Hash {
	return common.HexToHash("0x118cdaa7a341953d1887a2245fd6665d741c67c8c50581daa59e1d03373fa188")
}

// UnpackOwnableUnauthorizedAccountError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error OwnableUnauthorizedAccount(address account)
func (capitalCalls *CapitalCalls) UnpackOwnableUnauthorizedAccountError(raw []byte) (*CapitalCallsOwnableUnauthorizedAccount, error) {
	out := new(CapitalCallsOwnableUnauthorizedAccount)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "OwnableUnauthorizedAccount", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsSafeERC20FailedOperation represents a SafeERC20FailedOperation error raised by the CapitalCalls contract.
type CapitalCallsSafeERC20FailedOperation struct {
	Token common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error SafeERC20FailedOperation(address token)
func CapitalCallsSafeERC20FailedOperationErrorID() common.Hash {
	return common.HexToHash("0x5274afe73c98b4749fc91ffae6b7b574e7842cb2144a159e9377a5f20b32edf9")
}

// UnpackSafeERC20FailedOperationError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error SafeERC20FailedOperation(address token)
func (capitalCalls *CapitalCalls) UnpackSafeERC20FailedOperationError(raw []byte) (*CapitalCallsSafeERC20FailedOperation, error) {
	out := new(CapitalCallsSafeERC20FailedOperation)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "SafeERC20FailedOperation", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsUnknownCall represents a UnknownCall error raised by the CapitalCalls contract.
type CapitalCallsUnknownCall struct {
	CallId *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error UnknownCall(uint256 callId)
func CapitalCallsUnknownCallErrorID() common.Hash {
	return common.HexToHash("0x3712c515e790378db598554a3c6bb70e512e99a63634dd704ac4a6d90d729899")
}

// UnpackUnknownCallError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error UnknownCall(uint256 callId)
func (capitalCalls *CapitalCalls) UnpackUnknownCallError(raw []byte) (*CapitalCallsUnknownCall, error) {
	out := new(CapitalCallsUnknownCall)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "UnknownCall", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsZeroAddress represents a ZeroAddress error raised by the CapitalCalls contract.
type CapitalCallsZeroAddress struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ZeroAddress()
func CapitalCallsZeroAddressErrorID() common.Hash {
	return common.HexToHash("0xd92e233df2717d4a40030e20904abd27b68fcbeede117eaaccbbdac9618c8c73")
}

// UnpackZeroAddressError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ZeroAddress()
func (capitalCalls *CapitalCalls) UnpackZeroAddressError(raw []byte) (*CapitalCallsZeroAddress, error) {
	out := new(CapitalCallsZeroAddress)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "ZeroAddress", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsZeroAmount represents a ZeroAmount error raised by the CapitalCalls contract.
type CapitalCallsZeroAmount struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ZeroAmount()
func CapitalCallsZeroAmountErrorID() common.Hash {
	return common.HexToHash("0x1f2a2005cb66a8e145327e8814e243a0996aec9bfe1e15a495778b1236dbd485")
}

// UnpackZeroAmountError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ZeroAmount()
func (capitalCalls *CapitalCalls) UnpackZeroAmountError(raw []byte) (*CapitalCallsZeroAmount, error) {
	out := new(CapitalCallsZeroAmount)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "ZeroAmount", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CapitalCallsZeroBps represents a ZeroBps error raised by the CapitalCalls contract.
type CapitalCallsZeroBps struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error ZeroBps()
func CapitalCallsZeroBpsErrorID() common.Hash {
	return common.HexToHash("0x2556fe03f6216a5563bd6878a2632f3299b81a33a8c489b4e04216b01b8c1024")
}

// UnpackZeroBpsError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error ZeroBps()
func (capitalCalls *CapitalCalls) UnpackZeroBpsError(raw []byte) (*CapitalCallsZeroBps, error) {
	out := new(CapitalCallsZeroBps)
	if err := capitalCalls.abi.UnpackIntoInterface(out, "ZeroBps", raw); err != nil {
		return nil, err
	}
	return out, nil
}
