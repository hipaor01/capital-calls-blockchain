#!/usr/bin/env bash
set -euo pipefail

exec "$(dirname "$0")/deploy_mock_usd.sh" sepolia
