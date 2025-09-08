// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package NB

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

// NBMetaData contains all meta data concerning the NB contract.
var NBMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"isNB\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nbs\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"setNB\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x6080604052348015600e575f5ffd5b506103858061001c5f395ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c8063618a05511461004357806368528d6714610073578063bc470d301461008f575b5f5ffd5b61005d60048036038101906100589190610261565b6100bf565b60405161006a91906102a6565b60405180910390f35b61008d60048036038101906100889190610261565b6100db565b005b6100a960048036038101906100a49190610261565b610132565b6040516100b6919061032f565b60405180910390f35b5f602052805f5260405f205f915054906101000a900460ff1681565b60015f5f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff02191690831515021790555050565b6060600115155f5f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff161515036101c5576040518060400160405280601281526020017fe8bea3e698afe79c9fe79a84e7899be79aae000000000000000000000000000081525090506101fe565b6040518060400160405280600f81526020017fe8bea3e585b6e5ae9ee4b880e888ac000000000000000000000000000000000081525090505b919050565b5f5ffd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f61023082610207565b9050919050565b61024081610226565b811461024a575f5ffd5b50565b5f8135905061025b81610237565b92915050565b5f6020828403121561027657610275610203565b5b5f6102838482850161024d565b91505092915050565b5f8115159050919050565b6102a08161028c565b82525050565b5f6020820190506102b95f830184610297565b92915050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f610301826102bf565b61030b81856102c9565b935061031b8185602086016102d9565b610324816102e7565b840191505092915050565b5f6020820190508181035f83015261034781846102f7565b90509291505056fea264697066735822122078030fbd49de287591117f7182cec2ca95ff6b7cc93ee6b050a95345f980fc2d64736f6c634300081e0033",
}

// NBABI is the input ABI used to generate the binding from.
// Deprecated: Use NBMetaData.ABI instead.
var NBABI = NBMetaData.ABI

// NBBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use NBMetaData.Bin instead.
var NBBin = NBMetaData.Bin

// DeployNB deploys a new Ethereum contract, binding an instance of NB to it.
func DeployNB(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *NB, error) {
	parsed, err := NBMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(NBBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &NB{NBCaller: NBCaller{contract: contract}, NBTransactor: NBTransactor{contract: contract}, NBFilterer: NBFilterer{contract: contract}}, nil
}

// NB is an auto generated Go binding around an Ethereum contract.
type NB struct {
	NBCaller     // Read-only binding to the contract
	NBTransactor // Write-only binding to the contract
	NBFilterer   // Log filterer for contract events
}

// NBCaller is an auto generated read-only Go binding around an Ethereum contract.
type NBCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NBTransactor is an auto generated write-only Go binding around an Ethereum contract.
type NBTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NBFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type NBFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NBSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type NBSession struct {
	Contract     *NB               // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// NBCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type NBCallerSession struct {
	Contract *NBCaller     // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// NBTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type NBTransactorSession struct {
	Contract     *NBTransactor     // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// NBRaw is an auto generated low-level Go binding around an Ethereum contract.
type NBRaw struct {
	Contract *NB // Generic contract binding to access the raw methods on
}

// NBCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type NBCallerRaw struct {
	Contract *NBCaller // Generic read-only contract binding to access the raw methods on
}

// NBTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type NBTransactorRaw struct {
	Contract *NBTransactor // Generic write-only contract binding to access the raw methods on
}

// NewNB creates a new instance of NB, bound to a specific deployed contract.
func NewNB(address common.Address, backend bind.ContractBackend) (*NB, error) {
	contract, err := bindNB(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &NB{NBCaller: NBCaller{contract: contract}, NBTransactor: NBTransactor{contract: contract}, NBFilterer: NBFilterer{contract: contract}}, nil
}

// NewNBCaller creates a new read-only instance of NB, bound to a specific deployed contract.
func NewNBCaller(address common.Address, caller bind.ContractCaller) (*NBCaller, error) {
	contract, err := bindNB(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &NBCaller{contract: contract}, nil
}

// NewNBTransactor creates a new write-only instance of NB, bound to a specific deployed contract.
func NewNBTransactor(address common.Address, transactor bind.ContractTransactor) (*NBTransactor, error) {
	contract, err := bindNB(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &NBTransactor{contract: contract}, nil
}

// NewNBFilterer creates a new log filterer instance of NB, bound to a specific deployed contract.
func NewNBFilterer(address common.Address, filterer bind.ContractFilterer) (*NBFilterer, error) {
	contract, err := bindNB(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &NBFilterer{contract: contract}, nil
}

// bindNB binds a generic wrapper to an already deployed contract.
func bindNB(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := NBMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NB *NBRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NB.Contract.NBCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NB *NBRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NB.Contract.NBTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NB *NBRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NB.Contract.NBTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NB *NBCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NB.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NB *NBTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NB.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NB *NBTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NB.Contract.contract.Transact(opts, method, params...)
}

// IsNB is a free data retrieval call binding the contract method 0xbc470d30.
//
// Solidity: function isNB(address addr) view returns(string)
func (_NB *NBCaller) IsNB(opts *bind.CallOpts, addr common.Address) (string, error) {
	var out []interface{}
	err := _NB.contract.Call(opts, &out, "isNB", addr)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// IsNB is a free data retrieval call binding the contract method 0xbc470d30.
//
// Solidity: function isNB(address addr) view returns(string)
func (_NB *NBSession) IsNB(addr common.Address) (string, error) {
	return _NB.Contract.IsNB(&_NB.CallOpts, addr)
}

// IsNB is a free data retrieval call binding the contract method 0xbc470d30.
//
// Solidity: function isNB(address addr) view returns(string)
func (_NB *NBCallerSession) IsNB(addr common.Address) (string, error) {
	return _NB.Contract.IsNB(&_NB.CallOpts, addr)
}

// Nbs is a free data retrieval call binding the contract method 0x618a0551.
//
// Solidity: function nbs(address ) view returns(bool)
func (_NB *NBCaller) Nbs(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _NB.contract.Call(opts, &out, "nbs", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Nbs is a free data retrieval call binding the contract method 0x618a0551.
//
// Solidity: function nbs(address ) view returns(bool)
func (_NB *NBSession) Nbs(arg0 common.Address) (bool, error) {
	return _NB.Contract.Nbs(&_NB.CallOpts, arg0)
}

// Nbs is a free data retrieval call binding the contract method 0x618a0551.
//
// Solidity: function nbs(address ) view returns(bool)
func (_NB *NBCallerSession) Nbs(arg0 common.Address) (bool, error) {
	return _NB.Contract.Nbs(&_NB.CallOpts, arg0)
}

// SetNB is a paid mutator transaction binding the contract method 0x68528d67.
//
// Solidity: function setNB(address addr) returns()
func (_NB *NBTransactor) SetNB(opts *bind.TransactOpts, addr common.Address) (*types.Transaction, error) {
	return _NB.contract.Transact(opts, "setNB", addr)
}

// SetNB is a paid mutator transaction binding the contract method 0x68528d67.
//
// Solidity: function setNB(address addr) returns()
func (_NB *NBSession) SetNB(addr common.Address) (*types.Transaction, error) {
	return _NB.Contract.SetNB(&_NB.TransactOpts, addr)
}

// SetNB is a paid mutator transaction binding the contract method 0x68528d67.
//
// Solidity: function setNB(address addr) returns()
func (_NB *NBTransactorSession) SetNB(addr common.Address) (*types.Transaction, error) {
	return _NB.Contract.SetNB(&_NB.TransactOpts, addr)
}
