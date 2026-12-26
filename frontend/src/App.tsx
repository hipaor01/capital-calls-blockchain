import { Fragment } from 'react'
import { isAddressEqual } from 'viem'
import { useConnection } from 'wagmi'
import { AddressLink } from './components/AddressLink'
import { Dashboard } from './components/Dashboard'
import { History } from './components/History'
import { FUND_ADDRESS, chain } from './config'
import { rolesOf } from './fund/role'
import { useFundSnapshot } from './fund/useFundSnapshot'
import { InvestorPanel } from './investor/InvestorPanel'
import { ManagerPanel } from './manager/ManagerPanel'
import { WalletBar } from './wallet/WalletBar'

export function App() {
  const { address, chainId } = useConnection()
  const { data: fund, error, isPending, refetch } = useFundSnapshot()

  const investor = address && fund?.investors.find((i) => isAddressEqual(i.address, address))
  const isManager = address && fund && isAddressEqual(address, fund.manager)
  const roles = address && fund ? rolesOf(address, fund) : []

  return (
    <>
      <header className="top">
        <div>
          <h1>Capital Calls</h1>
          <p className="muted">
            {chain.name} testnet, contract <AddressLink address={FUND_ADDRESS} />
          </p>
        </div>
        <WalletBar roles={roles} />
      </header>
      <main>
        {isPending && <p role="status">Reading the contract…</p>}
        {error && (
          <p className="error" role="alert">
            {fund ? 'Could not refresh: the figures below may be out of date.' : 'Could not read the contract.'} Check
            your connection, the contract address and the RPC. <button onClick={() => refetch()}>Try again</button>
          </p>
        )}
        {fund && (
          <Dashboard fund={fund} account={address}>
            {(isManager || investor) &&
              (chainId === chain.id ? (
                // The key discards what was typed if the wallet switches to another account.
                <Fragment key={address}>
                  {isManager && <ManagerPanel fund={fund} />}
                  {investor && <InvestorPanel fund={fund} investor={investor} />}
                </Fragment>
              ) : (
                <p className="warning">Switch your wallet to {chain.name} to send transactions.</p>
              ))}
          </Dashboard>
        )}
        {fund && <History token={fund.token} />}
      </main>
    </>
  )
}
