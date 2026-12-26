import { useBalance, useConnect, useConnection, useConnectors, useDisconnect, useSwitchChain } from 'wagmi'
import { AddressLink } from '../components/AddressLink'
import { chain } from '../config'
import { type Role } from '../fund/role'

export function WalletBar({ roles }: { roles: Role[] }) {
  const { address, chainId, isConnected } = useConnection()
  const connectors = useConnectors()
  const connect = useConnect()
  const disconnect = useDisconnect()
  const switchChain = useSwitchChain()
  const balance = useBalance({ address, chainId: chain.id })

  if (!isConnected || !address) {
    return (
      <div className="wallet">
        {connectors.length === 0 && (
          <span className="muted">
            No wallet found. Open this page in a browser with{' '}
            <a href="https://metamask.io/download" target="_blank" rel="noreferrer">
              MetaMask
            </a>
            .
          </span>
        )}
        {connectors.map((connector) => (
          <button key={connector.uid} disabled={connect.isPending} onClick={() => connect.mutate({ connector })}>
            Connect {connector.name}
          </button>
        ))}
        {connect.error && <span className="error">{connect.error.message.split('\n')[0]}</span>}
      </div>
    )
  }

  const wrongNetwork = chainId !== chain.id

  return (
    <div className="wallet">
      {roles.map((role) => (
        <span key={role} className="tag">
          {role}
        </span>
      ))}
      <AddressLink address={address} />
      {wrongNetwork ? (
        <button disabled={switchChain.isPending} onClick={() => switchChain.mutate({ chainId: chain.id })}>
          Switch to {chain.name}
        </button>
      ) : (
        balance.data?.value === 0n && <span className="warning">No {chain.name} ETH for gas</span>
      )}
      <button className="secondary" onClick={() => disconnect.mutate()}>
        Disconnect
      </button>
      {switchChain.error && <span className="error">{switchChain.error.message.split('\n')[0]}</span>}
    </div>
  )
}
