#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "$0")/lib/deploy_common.sh"

setup_network "$@"

if [[ -z "${MOCK_USD_ADDRESS:-}" || -z "${TREASURY_ADDRESS:-}" ]]; then
    fail 'Set MOCK_USD_ADDRESS (MockUSD already deployed on this network) and TREASURY_ADDRESS (where withdrawals go).'
fi
token="$(normalize_address MOCK_USD_ADDRESS "$MOCK_USD_ADDRESS")"
treasury="$(normalize_address TREASURY_ADDRESS "$TREASURY_ADDRESS")"
if [[ "$treasury" == "$token" ]]; then
    fail 'TREASURY_ADDRESS cannot be the token contract: withdrawn tokens would be locked there.'
fi

# The token is immutable in CapitalCalls: make sure MockUSD is really deployed at that address on this network.
printf 'Checking the payment token...\n'
if ! symbol="$(ETH_RPC_URL="$rpc_url" cast call "$token" 'symbol()(string)' 2>/dev/null)" \
    || [[ "$symbol" != *MOCKUSD* ]]; then
    fail 'No MockUSD found at %s on this network. Check MOCK_USD_ADDRESS.' "$token"
fi

printf 'CapitalCalls will be deployed on %s with:\n' "$network"
printf '  Manager (owner): %s\n' "$deployer"
printf '  Payment token:   %s (cannot be changed later)\n' "$token"
printf '  Treasury:        %s (cannot be changed later)\n' "$treasury"

# Argument order must match the constructor: initialOwner, paymentToken_, treasury_.
deploy_contract src/CapitalCalls.sol:CapitalCalls "$deployer" "$token" "$treasury"
