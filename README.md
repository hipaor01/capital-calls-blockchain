# Capital calls MVP

This repository starts with `MockUSD`, a test ERC-20 used as a fictitious unit of account and means of payment. It has no backing, no peg to any currency, and does not represent shares in the fund.

## MockUSD

- 6 decimals: `1 MockUSD = 1_000_000` base units.
- Symbol `MOCKUSD`, distinct from MetaMask's `mUSD`.
- Zero initial supply. The owner set at deployment can mint fictitious balance with `mint(to, amount)`.
- `amount`, balances and allowances (`approve`) are always expressed in base units.
- The ERC-20 logic and access control come from OpenZeppelin Contracts 5.7.0.

## Setup and tests

You need Node.js, npm and Foundry (`forge`). If `forge` is missing, install it by following the [official Foundry guide](https://www.getfoundry.sh/). From the project root:

```sh
npm install
forge test
```

`npm install` also installs [forge-std](https://github.com/foundry-rs/forge-std) (tests only), pinned to a release from its official GitHub repository: the `forge-std` package on the npm registry is not the official one.

`CapitalCalls` registers commitments, opens calls, accepts payments (`pay`) and lets the manager send recorded payments to the treasury set at deployment (`withdraw`), up to `totalPaid - totalWithdrawn`. Tokens transferred directly to the contract, without `pay`, are not recorded as payments and cannot be withdrawn.

## Local deployment on Anvil

Open two terminals at the project root. In the first one, start the local network:

```sh
anvil --chain-id 1337
```

In the second one, deploy the token:

```sh
./script/deploy_mock_usd_local.sh
```

The script uses `http://127.0.0.1:8545` and the first unlocked account Anvil creates by default. That address becomes the owner allowed to mint test tokens. You can change it with `ANVIL_DEPLOYER` and the URL with `ANVIL_RPC_URL`. The script rejects networks whose chain ID is not `1337` and does not use any private key.

The output shows the contract address and the transaction hash. With that address you can verify the deployment (replace `<ADDRESS>`):

```sh
cast call <ADDRESS> "decimals()(uint8)" --rpc-url http://127.0.0.1:8545
cast call <ADDRESS> "owner()(address)" --rpc-url http://127.0.0.1:8545
```

Anvil keeps its state in memory by default. If it stops, this deployment is gone and has to be repeated.

## Viewing the token in MetaMask

With Anvil running on the same Mac as the browser, add a local network to MetaMask with these settings:

| Field | Value |
| --- | --- |
| Network name | Anvil local |
| RPC URL | `http://127.0.0.1:8545` |
| Chain ID | `1337` |
| Currency symbol | test `ETH` |

`1337` is used because `31337`, although common in development setups, also identifies GoChain Testnet in some network lists, and MetaMask may suggest that name. The [MetaMask guide for local networks](https://docs.metamask.com/metamask-connect/evm/guides/best-practices/run-devnet/) uses `1337`.

On that network, import a custom token with the address printed by the deployment script. The symbol is `MOCKUSD` and it has six decimals. MetaMask shows the balance of the selected account; if no tokens have been minted to that address, the balance is zero. There is no need to import or share private keys: the local owner can mint tokens to your MetaMask account's public address with `cast send`.

## Deploying to Sepolia with MetaMask

This script prepares and sends **only the `MockUSD` deployment**. You sign the transaction with the MetaMask account of your choice; there is no need to export the private key or the recovery phrase. You need Foundry with `--browser` support (tested with version 1.10.1), a Sepolia RPC and test ETH to pay for gas.

In MetaMask, select **Sepolia** and the account you want to deploy from. Copy its public address. In the terminal, from the project root:

```sh
npm install
forge test
export SEPOLIA_RPC_URL='https://ethereum-sepolia-rpc.publicnode.com'
export SEPOLIA_DEPLOYER_ADDRESS='0xYOUR_PUBLIC_ADDRESS'
./script/deploy_mock_usd_sepolia.sh
```

Replace `0xYOUR_PUBLIC_ADDRESS` with your MetaMask account's address. The public RPC above returned the Sepolia chain ID when checked; you can use your own provider's instead. The script checks that the RPC returns the Sepolia chain ID (`11155111`), that the account has test ETH and that the project compiles. Foundry then prints the link to a local page: open it in the browser that has MetaMask, connect your wallet and approve the transaction. The connected account must match `SEPOLIA_DEPLOYER_ADDRESS`; that account becomes the token owner and can mint fictitious balance. Check the network, the account and the cost in MetaMask before confirming.

Save the contract address and the transaction hash the script prints. Local Anvil addresses do not carry over to Sepolia. Never put keys or recovery phrases in the repository or in environment variables.

## Deploying CapitalCalls

Deploy `MockUSD` first on the same network: `CapitalCalls` needs its address. From the project root, set both addresses and run the script with the network name:

```sh
export MOCK_USD_ADDRESS='0xMOCK_USD_ADDRESS'
export TREASURY_ADDRESS='0xTREASURY_ADDRESS'
./script/deploy_capital_calls.sh local     # Anvil
./script/deploy_capital_calls.sh sepolia   # Sepolia, signed with MetaMask
```

Run only the line for your network. The remaining variables (`ANVIL_*` or `SEPOLIA_*`) and the signing process are the same as for `MockUSD`. The deploying account becomes the manager: it registers commitments, opens calls and withdraws to the treasury.

**The payment token and the treasury cannot be changed after deployment.** The script checks the address format and checksum, and that `MockUSD` exists at the given address on that network, but it cannot know whether you control the treasury. Check the summary it prints before approving the transaction in MetaMask; on Anvil the transaction is sent without a confirmation prompt.

## Sepolia demo

The full flow has been run on Sepolia with test tokens: two commitments, one 20% call, both payments and the withdrawal to the treasury.

| Role | Address |
| --- | --- |
| `CapitalCalls` | [`0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5`](https://sepolia.etherscan.io/address/0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5) |
| `MockUSD` | [`0x26ef96FDF011a2DBb4110a91606D01B00642a860`](https://sepolia.etherscan.io/address/0x26ef96FDF011a2DBb4110a91606D01B00642a860) |
| Manager (owner of both contracts) | [`0x418c7694e5492865E3DA08D9345A44C404a1E914`](https://sepolia.etherscan.io/address/0x418c7694e5492865E3DA08D9345A44C404a1E914) |
| Treasury | [`0x0D383786c11723399B48a9e6aC4c8a61B267b448`](https://sepolia.etherscan.io/address/0x0D383786c11723399B48a9e6aC4c8a61B267b448) |
| Investor 1 | [`0x85C17B4d33CC3996D7Fe0896B545c67D3ee75722`](https://sepolia.etherscan.io/address/0x85C17B4d33CC3996D7Fe0896B545c67D3ee75722) |
| Investor 2 | [`0xE0e4602176fABB281Ab2b91CC20afAdF6D3A9D0d`](https://sepolia.etherscan.io/address/0xE0e4602176fABB281Ab2b91CC20afAdF6D3A9D0d) |

The source code of both contracts is verified on Etherscan: [`CapitalCalls`](https://sepolia.etherscan.io/address/0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5#code) and [`MockUSD`](https://sepolia.etherscan.io/address/0x26ef96FDF011a2DBb4110a91606D01B00642a860#code).

| Step | Transaction |
| --- | --- |
| Deploy `CapitalCalls` | [`0x10875cba…8d46aa`](https://sepolia.etherscan.io/tx/0x10875cbaac79c07a07ed649285b99bea8a2922e150063932d39289259d8d46aa) |
| Mint 20,000 MockUSD to Investor 1 | [`0x2d67c361…e8bc89`](https://sepolia.etherscan.io/tx/0x2d67c361d88e20b1694d83651aff0020463221ffdc49432d53c9d5acf5e8bc89) |
| Mint 10,000 MockUSD to Investor 2 | [`0xb7376d32…fcefef`](https://sepolia.etherscan.io/tx/0xb7376d3283471ff94e54a864fec97f949eeedffb3b66e812ffe53fa250fcefef) |
| Register Investor 1's commitment: 100,000 | [`0x17bff066…c69075`](https://sepolia.etherscan.io/tx/0x17bff066a28fcfaf3aceb5c01f1bd290aa0e89e77054e049504c2e5311c69075) |
| Register Investor 2's commitment: 50,000 | [`0x167af5dc…e2e7ea`](https://sepolia.etherscan.io/tx/0x167af5dc6f26a1c7c5198045714a93140cc80b71f75936835e1308a09fe2e7ea) |
| Open call 0 for 20% | [`0x776c1708…9a732a`](https://sepolia.etherscan.io/tx/0x776c17089f832cdf33ad7e1a93a81616d8bfc9b280d3cd91404bee30bc9a732a) |
| Investor 1 approves 20,000 | [`0x23b775b0…cfb0fe`](https://sepolia.etherscan.io/tx/0x23b775b090cf67d36331ab76ede1c125e5ac391753ed8ba5daa7b49b38cfb0fe) |
| Investor 1 pays 20,000 | [`0xf37a009b…c1597f`](https://sepolia.etherscan.io/tx/0xf37a009b246813c99225a37f0bcdc2a186eaeaa3667e89cd7622e06107c1597f) |
| Investor 2 approves 10,000 | [`0x74d4a981…3fbed2`](https://sepolia.etherscan.io/tx/0x74d4a981eda7c9d5118592df8d05de3a93b5ea685ca9a2e792823ddb393fbed2) |
| Investor 2 pays 10,000 | [`0x9669510a…3912b1`](https://sepolia.etherscan.io/tx/0x9669510af7f79e2d7161ae71cc9b2f03a13a0d5046898141c3265b92453912b1) |
| Withdraw 30,000 to the treasury | [`0x8d3d63c7…c3fc64`](https://sepolia.etherscan.io/tx/0x8d3d63c763619b57e0b5829375082667fa76ec73f22f373bb91058e28cc3fc64) |

After the withdrawal, the treasury held 30,000 MockUSD, `CapitalCalls` held 0 and neither investor owed anything. A second call, for 10%, was later paid and withdrawn too, which brought the total to 45,000. To check the current state (amounts are in base units, so 45,000 MockUSD is `45000000000`):

```sh
export ETH_RPC_URL='https://ethereum-sepolia-rpc.publicnode.com'
cast call 0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5 "totalPaid()(uint256)"
cast call 0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5 "totalWithdrawn()(uint256)"
cast call 0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5 "outstanding(uint256,address)(uint256)" 0 0x85C17B4d33CC3996D7Fe0896B545c67D3ee75722
cast call 0x26ef96FDF011a2DBb4110a91606D01B00642a860 "balanceOf(address)(uint256)" 0x0D383786c11723399B48a9e6aC4c8a61B267b448
```

The manager's account uses MetaMask's smart account feature, so on the block explorer its transactions may show an intermediate contract as the recipient. The events emitted by `CapitalCalls` show the actual operation.

`test/CapitalCalls.fork.t.sol` rehearses this flow on a local fork of Sepolia. It is skipped now that the demo has opened its first call; to use it with a new deployment, update the addresses in the test and set `SEPOLIA_RPC_URL`.

## Frontend

`frontend/` contains a web page that shows the fund's state on Sepolia and connects to MetaMask. It detects whether the connected account is the manager, an investor or the treasury. The manager can register commitments, mint test tokens, open calls and withdraw to the treasury. Investors can approve and pay what they owe in each call, in one or several payments.

It is published at **https://hipaor01.github.io/capital-calls-blockchain/**. Every push to `main` that changes `frontend/` tests, builds and publishes it again.

To run it locally:

```sh
cd frontend
npm install
npm run dev
```

Open the URL it prints in the browser that has MetaMask. The page does not use a backend: everything is read from the contract. To use another `CapitalCalls` deployment on Sepolia or your own RPC, copy `.env.example` to `.env.local` and edit it; when you change the contract address, change its deployment block too. The token, the treasury and the manager are read from the contract.

The history lists commitments, calls, payments and withdrawals, but not mints or approvals, which are events of the token. It uses a separate public RPC (Tenderly) because the default one deletes events after a day or two. What has been read is saved in the browser, so only the first visit reads everything.

`npm test` runs the frontend tests and `npm run build` checks the types and builds the page. If the contracts change, run `forge build` in the project root and then `npm run sync-abi` in `frontend/`.

## Backend

`backend/` is a Go service, in progress, that will index the fund's events into PostgreSQL and reconcile them against the contract. It only reads from the chain: it never signs transactions or holds keys. For now it saves the fund's events and the token transfers to and from the fund, and keeps them up to date; it does not interpret or reconcile them yet, and the frontend does not use it.

Only finalized blocks are read, so new events take around 15 minutes to appear. If the indexer stops, it continues from the last saved batch without losing or repeating events. If a block it has already saved is no longer part of the chain, it stops with an error instead of continuing.

With Docker running, from the project root:

```sh
docker compose up --build
```

By default it uses the Sepolia demo. To use another deployment, set `RPC_URL`, `CHAIN_ID`, `FUND_ADDRESS` and `FUND_DEPLOY_BLOCK`. The RPC must keep old events and historical state. `LOG_BLOCK_RANGE` sets how many blocks are read at a time (1,400 by default, the most that RPC accepts).

To run the tests (without `TEST_DATABASE_URL`, the database tests are skipped):

```sh
docker compose up -d --wait postgres
cd backend
export TEST_DATABASE_URL='postgres://capital_calls:capital_calls@127.0.0.1:5432/capital_calls?sslmode=disable'
go test ./...
```

If the contracts change, run `go generate ./...` in `backend/` to update the bindings; it needs `forge`.

## Limits

- Testnet only: no real money, no legally issued instrument and no security audit.
- The manager's entry of a commitment does not prove that the investor accepted it.
- Commitments are frozen when the first call opens. Calls cannot be cancelled or extended.
- Payments after the deadline are rejected. The unpaid amount stays queryable, with no penalties or forced collection.
- The manager can withdraw recorded payments at any time, even if other investors have not paid. There are no refunds.
- The payment token and the treasury cannot be changed after deployment.
- Tokens transferred directly to `CapitalCalls`, without `pay`, cannot be recovered.
