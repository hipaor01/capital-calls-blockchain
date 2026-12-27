#!/bin/sh
# Regenerates the Go contract bindings from the Solidity sources. Needs Foundry (`forge`).
# Run it through `go generate ./...` in backend/.
set -eu

cd "$(dirname "$0")/.."
out="$PWD/internal/chain/contracts"
# The generator must match the go-ethereum version that the generated code is compiled against.
abigen="github.com/ethereum/go-ethereum/cmd/abigen@$(go list -m -f '{{.Version}}' github.com/ethereum/go-ethereum)"

for contract in CapitalCalls MockUSD; do
  abi=$(cd .. && forge inspect "$contract" abi --json)
  printf '%s' "$abi" | go run "$abigen" --v2 --abi - --pkg contracts --type "$contract" --out "$out/$contract.go"
done
