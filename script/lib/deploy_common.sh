# Shared by the deployment scripts. Meant to be sourced, not executed.

fail() {
    printf "$1\n" "${@:2}" >&2
    exit 1
}

# normalize_address <label> <address>: prints the checksummed address. Rejects malformed addresses, the zero
# address and mixed-case addresses whose checksum does not match (usually a typo).
normalize_address() {
    local label="$1" address="$2" checksummed
    if ! [[ "$address" =~ ^0x[[:xdigit:]]{40}$ ]]; then
        fail '%s is not a valid address: %s' "$label" "$address"
    fi
    checksummed="$(cast to-check-sum-address "$address")"
    if [[ "$checksummed" == "0x0000000000000000000000000000000000000000" ]]; then
        fail '%s cannot be the zero address.' "$label"
    fi
    if [[ "${address#0x}" =~ [[:lower:]] && "${address#0x}" =~ [[:upper:]] && "$address" != "$checksummed" ]]; then
        fail '%s has an invalid checksum: %s. Copy the address again.' "$label" "$address"
    fi
    printf '%s\n' "$checksummed"
}

# setup_network local|sepolia: checks the tools, the RPC, the chain ID and (on Sepolia) the gas balance.
# Sets network, rpc_url, deployer and signer_options for the calling script.
setup_network() {
    if [[ $# -ne 1 ]]; then
        fail 'Usage: %s local|sepolia' "$0"
    fi
    network="$1"

    local tool expected_chain_id chain_id balance
    for tool in cast forge; do
        if ! command -v "$tool" >/dev/null 2>&1; then
            fail 'Missing %s. Install Foundry and add its binaries to PATH.' "$tool"
        fi
    done

    case "$network" in
        local)
            rpc_url="${ANVIL_RPC_URL:-http://127.0.0.1:8545}"
            deployer="${ANVIL_DEPLOYER:-0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266}"
            expected_chain_id=1337
            signer_options=(--unlocked)
            ;;
        sepolia)
            if [[ -z "${SEPOLIA_RPC_URL:-}" || -z "${SEPOLIA_DEPLOYER_ADDRESS:-}" ]]; then
                fail 'Set SEPOLIA_RPC_URL and SEPOLIA_DEPLOYER_ADDRESS (the public address of your MetaMask account).'
            fi
            rpc_url="$SEPOLIA_RPC_URL"
            deployer="$SEPOLIA_DEPLOYER_ADDRESS"
            expected_chain_id=11155111
            # Print the signing page's link instead of opening the default browser, which may not have MetaMask.
            signer_options=(--browser --browser-disable-open)
            ;;
        *)
            fail 'Unsupported network: %s. Use local or sepolia.' "$network"
            ;;
    esac

    deployer="$(normalize_address 'The deployer address' "$deployer")"
    signer_options+=(--from "$deployer")

    printf 'Checking the RPC and the chain ID...\n'
    if ! chain_id="$(ETH_RPC_URL="$rpc_url" cast chain-id 2>/dev/null)"; then
        fail 'Could not query the RPC at %s. It must be a JSON-RPC endpoint (for Sepolia, check SEPOLIA_RPC_URL; it must not be a block explorer URL or the provider web page; for Anvil, check that anvil is running).' "$rpc_url"
    fi
    if [[ "$chain_id" != "$expected_chain_id" ]]; then
        fail 'Network rejected: expected chain ID %s, got %s.' "$expected_chain_id" "$chain_id"
    fi

    if [[ "$network" == "sepolia" ]]; then
        printf 'Checking the Sepolia ETH balance...\n'
        if ! balance="$(ETH_RPC_URL="$rpc_url" cast balance "$deployer" 2>/dev/null)"; then
            fail 'The RPC returned the chain ID, but the balance query failed. Check that it supports Sepolia JSON-RPC queries.'
        fi
        if [[ "$balance" == "0" ]]; then
            fail 'Account %s has no Sepolia ETH to pay for gas.' "$deployer"
        fi
    fi
}

# deploy_contract <path:Name> <constructor args...>: sends the deployment. Requires setup_network first.
deploy_contract() {
    local contract="$1"
    shift
    if [[ "$network" == "sepolia" ]]; then
        forge build
        printf 'Sepolia confirmed. In MetaMask, check the account %s, the network and the cost before approving.\n' "$deployer"
    fi
    ETH_RPC_URL="$rpc_url" forge create "$contract" \
        --broadcast \
        "${signer_options[@]}" \
        --constructor-args "$@"
}
