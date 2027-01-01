// Package indexer copies the logs of a deployment from the chain to the store, in batches of blocks.
package indexer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/domain"
)

const (
	pollInterval = time.Minute
	minRetry     = time.Second
	maxRetry     = time.Minute
)

// ErrChainChanged means that a saved block is no longer part of the chain. Only finalized blocks are saved, so
// this is not an ordinary reorg and needs a person to look at it.
var ErrChainChanged = errors.New("a saved finalized block is no longer in the chain")

type Chain interface {
	Finalized(ctx context.Context) (domain.Block, error)
	Block(ctx context.Context, number uint64) (domain.Block, error)
	ReadBatch(ctx context.Context, d domain.Deployment, first, last uint64) (domain.Batch, error)
}

type Store interface {
	Cursor(ctx context.Context, deploymentID int64) (*domain.Block, error)
	SaveBatch(ctx context.Context, deploymentID int64, previous *domain.Block, batch domain.Batch) error
}

type Indexer struct {
	chain        Chain
	store        Store
	logger       *slog.Logger
	deploymentID int64
	deployment   domain.Deployment
	batchSize    uint64
	// retry is the wait after the next failure. It doubles each time and goes back to minRetry on progress.
	retry time.Duration
}

func New(chain Chain, store Store, logger *slog.Logger, deploymentID int64, deployment domain.Deployment, batchSize uint64) *Indexer {
	return &Indexer{chain, store, logger, deploymentID, deployment, batchSize, minRetry}
}

// Run keeps the store up to date until ctx is cancelled. Failures are retried, except ErrChainChanged.
func (i *Indexer) Run(ctx context.Context) error {
	for {
		err := i.Sync(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if errors.Is(err, ErrChainChanged) {
			return err
		}
		wait := pollInterval
		if err != nil {
			wait = i.retry
			i.retry = min(i.retry*2, maxRetry)
			i.logger.Warn("sync failed", "error", err, "retry_in", wait.String())
		} else {
			i.retry = minRetry
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
	}
}

// Sync reads from the cursor to the last finalized block. What it saves before a failure is kept.
func (i *Indexer) Sync(ctx context.Context) error {
	head, err := i.chain.Finalized(ctx)
	if err != nil {
		return err
	}
	cursor, err := i.store.Cursor(ctx, i.deploymentID)
	if err != nil {
		return err
	}
	next := i.deployment.StartBlock
	if cursor != nil {
		// Nodes behind a public RPC are not in sync: this one may be behind what was already read.
		if head.Number < cursor.Number {
			return nil
		}
		if err := i.checkCursor(ctx, *cursor); err != nil {
			return err
		}
		next = cursor.Number + 1
	}

	for next <= head.Number {
		last := min(next+i.batchSize-1, head.Number)
		batch, err := i.chain.ReadBatch(ctx, i.deployment, next, last)
		if err != nil {
			return err
		}
		if cursor == nil && !i.hasDeploymentLog(batch) {
			return fmt.Errorf("the RPC returned no event for the deployment of %s in block %d: it may not keep old events",
				i.deployment.Fund, i.deployment.StartBlock)
		}
		if err := i.store.SaveBatch(ctx, i.deploymentID, cursor, batch); err != nil {
			return err
		}
		i.logger.Info("batch saved", "from_block", next, "block", last, "logs", len(batch.Logs), "pending_blocks", head.Number-last)
		cursor = &batch.End
		next = last + 1
		// Public RPCs limit the request rate: a long backfill is expected to fail now and then.
		i.retry = minRetry
	}
	return nil
}

func (i *Indexer) checkCursor(ctx context.Context, cursor domain.Block) error {
	current, err := i.chain.Block(ctx, cursor.Number)
	if err != nil {
		return err
	}
	if current.Hash != cursor.Hash {
		return fmt.Errorf("%w: block %d was %s and is now %s", ErrChainChanged, cursor.Number, cursor.Hash, current.Hash)
	}
	return nil
}

// hasDeploymentLog looks for the OwnershipTransferred that the constructor emits. Some RPCs answer with an empty
// list, not an error, when they have deleted the events.
func (i *Indexer) hasDeploymentLog(batch domain.Batch) bool {
	for _, log := range batch.Logs {
		if log.Address == i.deployment.Fund && log.BlockNumber == i.deployment.StartBlock {
			return true
		}
	}
	return false
}
