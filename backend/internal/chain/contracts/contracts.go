// Package contracts holds the bindings generated from the Solidity sources.
package contracts

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

//go:generate ../../../scripts/sync-abi.sh

// ABIHash identifies the version of both ABIs that this binary was built with.
func ABIHash() common.Hash {
	return crypto.Keccak256Hash([]byte(CapitalCallsMetaData.ABI), []byte(MockUSDMetaData.ABI))
}
