import type { ReactNode } from 'react'
import { type Address, isAddressEqual } from 'viem'
import { isExpired } from '../fund/payment'
import type { FundCall, FundSnapshot } from '../fund/snapshot'
import { formatAmount, formatBps, formatDeadline } from '../lib/format'
import { AddressLink } from './AddressLink'

interface DashboardProps {
  fund: FundSnapshot
  account?: Address
  /** Actions for the connected account, shown below the totals. */
  children?: ReactNode
}

export function Dashboard({ fund, account, children }: DashboardProps) {
  const amount = (value: bigint) => formatAmount(value, fund.token.decimals)
  const rowClass = (address: Address) => (account && isAddressEqual(account, address) ? 'own' : undefined)
  const you = (address: Address) => account && isAddressEqual(account, address) && <span className="muted"> (you)</span>

  return (
    <>
      <section aria-label="Fund totals">
        <dl className="totals">
          <Total label="Committed" value={amount(fund.totalCommitted)} note={`${formatBps(fund.calledBps)} called`} />
          <Total label="Paid" value={amount(fund.totalPaid)} note="across all calls" />
          <Total label="Withdrawn" value={amount(fund.totalWithdrawn)} note="sent to the treasury" />
          <Total label="Available" value={amount(fund.withdrawable)} note="paid, not yet withdrawn" />
        </dl>
        <p className="muted">
          Amounts in {fund.token.symbol}, a test token with no real value. Manager <AddressLink address={fund.manager} />
          , treasury <AddressLink address={fund.treasury} /> (balance {amount(fund.treasuryBalance)}), token{' '}
          <AddressLink address={fund.token.address} />.
        </p>
      </section>

      {children}

      <section>
        <h2>Investors</h2>
        {fund.investors.length === 0 ? (
          <p className="muted">No commitments registered yet.</p>
        ) : (
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th>Investor</th>
                  <th className="number">Commitment</th>
                  <th className="number">Called so far</th>
                  <th className="number">Not yet called</th>
                  <th className="number">Wallet balance</th>
                </tr>
              </thead>
              <tbody>
                {fund.investors.map((investor) => (
                  <tr key={investor.address} className={rowClass(investor.address)}>
                    <td>
                      <AddressLink address={investor.address} />
                      {you(investor.address)}
                    </td>
                    <td className="number">{amount(investor.commitment)}</td>
                    <td className="number">{amount(investor.called)}</td>
                    <td className="number">{amount(investor.commitment - investor.called)}</td>
                    <td className="number">{amount(investor.tokenBalance)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section>
        <h2>Capital calls</h2>
        {fund.calls.length === 0 && <p className="muted">No calls opened yet.</p>}
        {fund.calls.toReversed().map((call) => (
          <article key={call.id} className="call">
            <header>
              <h3>
                Call {call.id.toString()}: {formatBps(call.bps)}
              </h3>
              <CallStatus call={call} />
              <span className="muted">Deadline {formatDeadline(call.deadline)}</span>
            </header>
            <div className="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th>Investor</th>
                    <th className="number">Due</th>
                    <th className="number">Paid</th>
                    <th className="number">Outstanding</th>
                  </tr>
                </thead>
                <tbody>
                  {call.obligations.map(({ investor, due, paid, outstanding }) => (
                    <tr key={investor} className={rowClass(investor)}>
                      <td>
                        <AddressLink address={investor} />
                        {you(investor)}
                      </td>
                      <td className="number">{amount(due)}</td>
                      <td className="number">{amount(paid)}</td>
                      <td className="number">{amount(outstanding)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </article>
        ))}
      </section>
    </>
  )
}

function Total({ label, value, note }: { label: string; value: string; note: string }) {
  return (
    <div>
      <dt>{label}</dt>
      <dd>{value}</dd>
      <dd className="muted">{note}</dd>
    </div>
  )
}

function CallStatus({ call }: { call: FundCall }) {
  if (call.obligations.every(({ outstanding }) => outstanding === 0n)) return <span className="tag done">Fully paid</span>
  return isExpired(call.deadline) ? <span className="tag late">Expired unpaid</span> : <span className="tag">Open for payment</span>
}
