// Command indexer copies the events of the configured fund to the database and keeps it up to date.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/chain"
	"github.com/hipaor01/capital-calls-blockchain/backend/internal/config"
	"github.com/hipaor01/capital-calls-blockchain/backend/internal/indexer"
	"github.com/hipaor01/capital-calls-blockchain/backend/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger); err != nil {
		logger.Error("indexer stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	db, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	client, err := chain.Dial(ctx, cfg.RPCURL, cfg.ChainID)
	if err != nil {
		return err
	}
	defer client.Close()

	deployment, err := client.ReadDeployment(ctx, cfg.FundAddress, cfg.FundDeployBlock)
	if err != nil {
		return err
	}
	id, err := db.RegisterDeployment(ctx, deployment)
	if err != nil {
		return err
	}
	logger.Info("deployment registered",
		"deployment_id", id,
		"chain_id", deployment.ChainID,
		"fund", deployment.Fund,
		"token", deployment.Token,
		"treasury", deployment.Treasury,
		"start_block", deployment.StartBlock)

	return indexer.New(client, db, logger.With("deployment_id", id), id, deployment, cfg.LogBlockRange).Run(ctx)
}
