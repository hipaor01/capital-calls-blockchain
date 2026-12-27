// Package chain reads the contracts through an Ethereum JSON-RPC endpoint. It never signs or sends anything.
package chain

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/chain/contracts"
	"github.com/hipaor01/capital-calls-blockchain/backend/internal/domain"
)

const requestTimeout = 15 * time.Second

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
