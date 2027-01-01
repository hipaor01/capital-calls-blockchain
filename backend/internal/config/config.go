// Package config reads the settings of the backend from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/ethereum/go-ethereum/common"
)

// The most that the default RPC of the project accepts.
const defaultLogBlockRange = 1400

type Config struct {
	DatabaseURL string
	RPCURL      string
	ChainID     uint64
	FundAddress common.Address
	// FundDeployBlock is the block that contains the deployment of FundAddress.
	FundDeployBlock uint64
	// LogBlockRange is how many blocks to read at a time. RPCs limit it.
	LogBlockRange uint64
}

// Load reads every variable and reports all the invalid ones at once.
func Load() (Config, error) {
	var r reader
	cfg := Config{
		DatabaseURL:     r.text("DATABASE_URL"),
		RPCURL:          r.text("RPC_URL"),
		ChainID:         r.positive("CHAIN_ID"),
		FundAddress:     r.address("FUND_ADDRESS"),
		FundDeployBlock: r.positive("FUND_DEPLOY_BLOCK"),
		LogBlockRange:   defaultLogBlockRange,
	}
	if os.Getenv("LOG_BLOCK_RANGE") != "" {
		cfg.LogBlockRange = r.positive("LOG_BLOCK_RANGE")
	}
	return cfg, errors.Join(r.errs...)
}

type reader struct{ errs []error }

func (r *reader) text(name string) string {
	value := os.Getenv(name)
	if value == "" {
		r.errs = append(r.errs, fmt.Errorf("%s is not set", name))
	}
	return value
}

func (r *reader) positive(name string) uint64 {
	text := r.text(name)
	if text == "" {
		return 0
	}
	// 63 bits: PostgreSQL stores these values as BIGINT, which is signed.
	value, err := strconv.ParseUint(text, 10, 63)
	if err != nil || value == 0 {
		r.errs = append(r.errs, fmt.Errorf("%s must be a positive integer, got %q", name, text))
	}
	return value
}

func (r *reader) address(name string) common.Address {
	text := r.text(name)
	if text == "" {
		return common.Address{}
	}
	address := common.HexToAddress(text)
	if !common.IsHexAddress(text) || address == (common.Address{}) {
		r.errs = append(r.errs, fmt.Errorf("%s must be a non-zero address, got %q", name, text))
	}
	return address
}
