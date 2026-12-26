import { createPublicClient, getAddress } from 'viem'
import { createConfig, http } from 'wagmi'
import { sepolia } from 'wagmi/chains'

export const chain = sepolia

/** The token, the treasury and the manager are read from this contract. */
export const FUND_ADDRESS = getAddress(
  import.meta.env.VITE_FUND_ADDRESS || '0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5',
)

const RPC_URL: string = import.meta.env.VITE_RPC_URL || 'https://ethereum-sepolia-rpc.publicnode.com'

/** Block where the fund was deployed: the history is read from here. */
export const FUND_DEPLOY_BLOCK = BigInt(import.meta.env.VITE_FUND_DEPLOY_BLOCK || 12415176)

// The history has its own RPC because the default one above only keeps events for a day or two. This one keeps
// them all, but accepts at most 1,400 blocks per query.
const HISTORY_RPC_URL: string = import.meta.env.VITE_HISTORY_RPC_URL || 'https://sepolia.gateway.tenderly.co'
export const HISTORY_BLOCK_RANGE = 1_400n
export const historyClient = createPublicClient({ chain, transport: http(HISTORY_RPC_URL) })

// No connectors listed: wagmi discovers installed browser wallets such as MetaMask (EIP-6963).
export const wagmiConfig = createConfig({
  chains: [chain],
  transports: { [chain.id]: http(RPC_URL) },
})

declare module 'wagmi' {
  interface Register {
    config: typeof wagmiConfig
  }
}
