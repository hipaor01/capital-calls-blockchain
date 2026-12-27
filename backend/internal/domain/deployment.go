// Package domain holds the types shared by the workers, the store and the API.
package domain

import "github.com/ethereum/go-ethereum/common"

// Deployment is one CapitalCalls contract on one chain. Nothing in it can change once deployed.
type Deployment struct {
	ChainID  uint64
	Fund     common.Address
	Token    common.Address
	Treasury common.Address
	// StartBlock is the first block to index: the one that contains the deployment.
	StartBlock uint64
	ABIHash    common.Hash
}
