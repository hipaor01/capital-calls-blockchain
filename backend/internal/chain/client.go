// Package chain reads the contracts through an Ethereum JSON-RPC endpoint. It never signs or sends anything.
package chain

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/chain/contracts"
	"github.com/hipaor01/capital-calls-blockchain/backend/internal/domain"
)

const requestTimeout = 15 * time.Second

var transferTopic = crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)"))

type Client struct {
	eth     *ethclient.Client
	chainID uint64
}

// Dial connects to the endpoint and checks that it serves the expected chain.
func Dial(ctx context.Context, url string, chainID uint64) (*Client, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	eth, err := ethclient.DialContext(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect to the RPC: %w", err)
	}
	got, err := eth.ChainID(ctx)
	if err != nil {
		eth.Close()
		return nil, fmt.Errorf("read the chain ID: %w", err)
	}
	if got.Cmp(new(big.Int).SetUint64(chainID)) != 0 {
		eth.Close()
		return nil, fmt.Errorf("the RPC serves chain %s, expected %d", got, chainID)
	}
	return &Client{eth: eth, chainID: chainID}, nil
}

func (c *Client) Close() { c.eth.Close() }

// ReadDeployment reads the token and the treasury from the fund and checks that startBlock misses no events.
func (c *Client) ReadDeployment(ctx context.Context, fund common.Address, startBlock uint64) (domain.Deployment, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	if err := c.checkStartBlock(ctx, fund, startBlock); err != nil {
		return domain.Deployment{}, err
	}

	binding := contracts.NewCapitalCalls()
	instance := binding.Instance(c.eth, fund)
	opts := &bind.CallOpts{Context: ctx}
	token, err := bind.Call(instance, opts, binding.PackPaymentToken(), binding.UnpackPaymentToken)
	if err != nil {
		return domain.Deployment{}, fmt.Errorf("read paymentToken of %s: %w", fund, err)
	}
	treasury, err := bind.Call(instance, opts, binding.PackTreasury(), binding.UnpackTreasury)
	if err != nil {
		return domain.Deployment{}, fmt.Errorf("read treasury of %s: %w", fund, err)
	}

	return domain.Deployment{
		ChainID:    c.chainID,
		Fund:       fund,
		Token:      token,
		Treasury:   treasury,
		StartBlock: startBlock,
		ABIHash:    contracts.ABIHash(),
	}, nil
}

// Finalized returns the last finalized block.
func (c *Client) Finalized(ctx context.Context) (domain.Block, error) {
	return c.block(ctx, big.NewInt(int64(rpc.FinalizedBlockNumber)))
}

func (c *Client) Block(ctx context.Context, number uint64) (domain.Block, error) {
	return c.block(ctx, new(big.Int).SetUint64(number))
}

func (c *Client) block(ctx context.Context, number *big.Int) (domain.Block, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	header, err := c.eth.HeaderByNumber(ctx, number)
	if err != nil {
		return domain.Block{}, fmt.Errorf("read block %s: %w", rpc.BlockNumber(number.Int64()), err)
	}
	return domain.Block{
		Number:     header.Number.Uint64(),
		Hash:       header.Hash(),
		ParentHash: header.ParentHash,
		Time:       time.Unix(int64(header.Time), 0).UTC(),
	}, nil
}

// ReadBatch reads the blocks from first to last, both included: every log of the fund and the token transfers
// that it sends or receives.
func (c *Client) ReadBatch(ctx context.Context, d domain.Deployment, first, last uint64) (domain.Batch, error) {
	logs, err := c.logs(ctx, d, first, last)
	if err != nil {
		return domain.Batch{}, err
	}
	end, err := c.Block(ctx, last)
	if err != nil {
		return domain.Batch{}, err
	}

	batch := domain.Batch{Logs: logs, End: end}
	blocks := map[uint64]domain.Block{last: end}
	for _, log := range logs {
		block, ok := blocks[log.BlockNumber]
		if !ok {
			if block, err = c.Block(ctx, log.BlockNumber); err != nil {
				return domain.Batch{}, err
			}
			blocks[log.BlockNumber] = block
		}
		// The requests may be answered by different nodes: they must agree on the chain.
		if log.BlockHash != block.Hash {
			return domain.Batch{}, fmt.Errorf("the RPC is inconsistent at block %d: its logs are from %s, its header is %s",
				log.BlockNumber, log.BlockHash, block.Hash)
		}
	}
	batch.Blocks = slices.SortedFunc(maps.Values(blocks), func(a, b domain.Block) int {
		return cmp.Compare(a.Number, b.Number)
	})
	return batch, nil
}

func (c *Client) logs(ctx context.Context, d domain.Deployment, first, last uint64) ([]types.Log, error) {
	fund := common.BytesToHash(d.Fund.Bytes())
	var all []types.Log
	for _, source := range []struct {
		address common.Address
		topics  [][]common.Hash
	}{
		{d.Fund, nil},
		{d.Token, [][]common.Hash{{transferTopic}, {fund}}},
		{d.Token, [][]common.Hash{{transferTopic}, nil, {fund}}},
	} {
		found, err := c.filterLogs(ctx, ethereum.FilterQuery{
			FromBlock: new(big.Int).SetUint64(first),
			ToBlock:   new(big.Int).SetUint64(last),
			Addresses: []common.Address{source.address},
			Topics:    source.topics,
		})
		if err != nil {
			return nil, fmt.Errorf("read the logs of %s in blocks %d-%d: %w", source.address, first, last, err)
		}
		all = append(all, found...)
	}

	// The log index counts within the block, across transactions.
	slices.SortFunc(all, func(a, b types.Log) int {
		return cmp.Or(cmp.Compare(a.BlockNumber, b.BlockNumber), cmp.Compare(a.Index, b.Index))
	})
	// A transfer from the fund to itself matches both token queries.
	return slices.CompactFunc(all, func(a, b types.Log) bool {
		return a.BlockHash == b.BlockHash && a.Index == b.Index
	}), nil
}

func (c *Client) filterLogs(ctx context.Context, query ethereum.FilterQuery) ([]types.Log, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	return c.eth.FilterLogs(ctx, query)
}

// checkStartBlock requires the fund to appear exactly at startBlock. Starting later would silently lose events.
func (c *Client) checkStartBlock(ctx context.Context, fund common.Address, startBlock uint64) error {
	if startBlock == 0 {
		return fmt.Errorf("the start block must be positive")
	}
	for _, check := range []struct {
		block    uint64
		deployed bool
	}{{startBlock - 1, false}, {startBlock, true}} {
		code, err := c.eth.CodeAt(ctx, fund, new(big.Int).SetUint64(check.block))
		if err != nil {
			return fmt.Errorf("read the code of %s at block %d (the RPC must keep historical state): %w", fund, check.block, err)
		}
		if deployed := len(code) > 0; deployed != check.deployed {
			return fmt.Errorf("%s was not deployed in block %d: contract present at block %d is %t",
				fund, startBlock, check.block, deployed)
		}
	}
	return nil
}
