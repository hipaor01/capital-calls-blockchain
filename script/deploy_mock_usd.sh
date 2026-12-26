#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "$0")/lib/deploy_common.sh"

setup_network "$@"
deploy_contract src/MockUSD.sol:MockUSD "$deployer"
