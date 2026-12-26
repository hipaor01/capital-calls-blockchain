import { getAddress } from 'viem'
import { createConfig, http } from 'wagmi'
import { sepolia } from 'wagmi/chains'

export const chain = sepolia

/** The token, the treasury and the manager are read from this contract. */
export const FUND_ADDRESS = getAddress(
  import.meta.env.VITE_FUND_ADDRESS || '0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5',
)

const RPC_URL: string = import.meta.env.VITE_RPC_URL || 'https://ethereum-sepolia-rpc.publicnode.com'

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
