package config

import (
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func setValid(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/db")
	t.Setenv("RPC_URL", "http://localhost:8545")
	t.Setenv("CHAIN_ID", "11155111")
	t.Setenv("FUND_ADDRESS", "0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5")
	t.Setenv("FUND_DEPLOY_BLOCK", "12415176")
	t.Setenv("LOG_BLOCK_RANGE", "")
}

func TestLoad(t *testing.T) {
	setValid(t)
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		DatabaseURL:     "postgres://localhost/db",
		RPCURL:          "http://localhost:8545",
		ChainID:         11155111,
		FundAddress:     common.HexToAddress("0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5"),
		FundDeployBlock: 12415176,
		LogBlockRange:   1400,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	t.Setenv("LOG_BLOCK_RANGE", "500")
	if got, err := Load(); err != nil || got.LogBlockRange != 500 {
		t.Errorf("LOG_BLOCK_RANGE: got %d and error %v", got.LogBlockRange, err)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"DATABASE_URL", ""},
		{"RPC_URL", ""},
		{"CHAIN_ID", "sepolia"},
		{"CHAIN_ID", "0"},
		{"FUND_ADDRESS", "0x1234"},
		{"FUND_ADDRESS", "0x0000000000000000000000000000000000000000"},
		{"FUND_DEPLOY_BLOCK", "-1"},
		{"FUND_DEPLOY_BLOCK", "9223372036854775808"},
		{"LOG_BLOCK_RANGE", "0"},
	} {
		t.Run(tc.name+"="+tc.value, func(t *testing.T) {
			setValid(t)
			t.Setenv(tc.name, tc.value)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), tc.name) {
				t.Errorf("want an error about %s, got %v", tc.name, err)
			}
		})
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	setValid(t)
	t.Setenv("RPC_URL", "")
	t.Setenv("CHAIN_ID", "x")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "RPC_URL") || !strings.Contains(err.Error(), "CHAIN_ID") {
		t.Errorf("want both problems, got %v", err)
	}
}
