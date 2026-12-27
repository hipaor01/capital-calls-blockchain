package store

import (
	"context"
	"fmt"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/domain"
)

// RegisterDeployment saves the deployment the first time and returns its ID. If it was already saved with
// different data it fails, because the logs indexed so far belong to the saved version.
func (s *Store) RegisterDeployment(ctx context.Context, d domain.Deployment) (int64, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO deployments (chain_id, fund_address, token_address, treasury_address, start_block, abi_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (chain_id, fund_address) DO NOTHING`,
		d.ChainID, d.Fund, d.Token, d.Treasury, d.StartBlock, d.ABIHash)
	if err != nil {
		return 0, fmt.Errorf("save deployment %s: %w", d.Fund, err)
	}

	var id int64
	saved := domain.Deployment{ChainID: d.ChainID, Fund: d.Fund}
	err = s.pool.QueryRow(ctx, `
		SELECT id, token_address, treasury_address, start_block, abi_hash
		FROM deployments WHERE chain_id = $1 AND fund_address = $2`, d.ChainID, d.Fund).
		Scan(&id, &saved.Token, &saved.Treasury, &saved.StartBlock, &saved.ABIHash)
	if err != nil {
		return 0, fmt.Errorf("read deployment %s: %w", d.Fund, err)
	}
	if saved != d {
		return 0, fmt.Errorf("deployment %s is already registered with different data: saved %+v, got %+v", d.Fund, saved, d)
	}
	return id, nil
}
