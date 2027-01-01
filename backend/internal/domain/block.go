package domain

import (
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type Block struct {
	Number     uint64
	Hash       common.Hash
	ParentHash common.Hash
	Time       time.Time
}

// Batch is everything read from a range of blocks.
type Batch struct {
	// Logs are in chain order.
	Logs []types.Log
	// Blocks are the ones that contain Logs, plus End. Each appears once.
	Blocks []Block
	// End is the last block of the range.
	End Block
}
