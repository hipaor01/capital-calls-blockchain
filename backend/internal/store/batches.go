package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/jackc/pgx/v5"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/domain"
)

// ErrCursorMoved means that someone else has saved a batch since the cursor was read.
var ErrCursorMoved = errors.New("the cursor has moved: another indexer is running for this deployment")

// Cursor returns the last block already read, or nil if there is none.
func (s *Store) Cursor(ctx context.Context, deploymentID int64) (*domain.Block, error) {
	return readCursor(ctx, s.pool, deploymentID)
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func readCursor(ctx context.Context, q querier, deploymentID int64) (*domain.Block, error) {
	var b domain.Block
	err := q.QueryRow(ctx, `
		SELECT b.number, b.hash, b.parent_hash, b.block_timestamp
		FROM sync_state s JOIN blocks b ON b.deployment_id = s.deployment_id AND b.hash = s.block_hash
		WHERE s.deployment_id = $1`, deploymentID).
		Scan(&b.Number, &b.Hash, &b.ParentHash, &b.Time)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the cursor: %w", err)
	}
	return &b, nil
}

// SaveBatch saves the batch and moves the cursor to its end, all or nothing. previous is the cursor that the
// batch continues from: if it is no longer the saved one, nothing changes and the error is ErrCursorMoved.
func (s *Store) SaveBatch(ctx context.Context, deploymentID int64, previous *domain.Block, batch domain.Batch) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// One writer at a time for each deployment.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM deployments WHERE id = $1 FOR UPDATE`, deploymentID); err != nil {
			return err
		}
		current, err := readCursor(ctx, tx, deploymentID)
		if err != nil {
			return err
		}
		if cursorHash(current) != cursorHash(previous) {
			return ErrCursorMoved
		}

		var inserts pgx.Batch
		for _, b := range batch.Blocks {
			inserts.Queue(`
				INSERT INTO blocks (deployment_id, hash, parent_hash, number, block_timestamp)
				VALUES ($1, $2, $3, $4, $5)`,
				deploymentID, b.Hash, b.ParentHash, b.Number, b.Time)
		}
		for _, l := range batch.Logs {
			topics := make([][]byte, len(l.Topics))
			for i, topic := range l.Topics {
				topics[i] = topic.Bytes()
			}
			data := l.Data
			if data == nil {
				data = []byte{} // nil would be NULL.
			}
			inserts.Queue(`
				INSERT INTO raw_logs (deployment_id, block_hash, tx_hash, tx_index, log_index, address, topics, data)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				deploymentID, l.BlockHash, l.TxHash, l.TxIndex, l.Index, l.Address, topics, data)
		}
		inserts.Queue(`
			INSERT INTO sync_state (deployment_id, block_hash) VALUES ($1, $2)
			ON CONFLICT (deployment_id) DO UPDATE SET block_hash = excluded.block_hash, updated_at = now()`,
			deploymentID, batch.End.Hash)
		return tx.SendBatch(ctx, &inserts).Close()
	})
	if err != nil {
		return fmt.Errorf("save the batch up to block %d: %w", batch.End.Number, err)
	}
	return nil
}

func cursorHash(cursor *domain.Block) common.Hash {
	if cursor == nil {
		return common.Hash{}
	}
	return cursor.Hash
}
