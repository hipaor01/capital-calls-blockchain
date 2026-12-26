import type { ReactNode } from 'react'
import type { Address } from 'viem'
import type { FundEvent } from '../fund/history'
import type { FundSnapshot } from '../fund/snapshot'
import { useFundHistory } from '../fund/useFundHistory'
import { formatAmount, formatBps, formatDateTime } from '../lib/format'
import { AddressLink } from './AddressLink'
import { TransactionLink } from './TransactionLink'

export function History({ token }: { token: FundSnapshot['token'] }) {
  const { data: history, error, isPending } = useFundHistory()

  return (
    <section>
      <h2>History</h2>
      {isPending && <p role="status">Reading past events…</p>}
      {error && (
        <p className="error" role="alert">
          {history ? 'Could not refresh the history: it may be missing recent events.' : 'Could not read the history.'}{' '}
          Everything else on this page is unaffected. It will try again shortly.
        </p>
      )}
      {history?.events.length === 0 && <p className="muted">Nothing has happened in this fund yet.</p>}
      {history && history.events.length > 0 && (
        <div className="table-scroll">
          <table>
            <thead>
              <tr>
                <th>Date</th>
                <th>Event</th>
                <th>Account</th>
                <th className="number">Amount</th>
                <th>Transaction</th>
              </tr>
            </thead>
            <tbody>
              {history.events.toReversed().map((event) => {
                const { title, account, value } = describeEvent(event, token.decimals)
                return (
                  <tr key={`${event.transactionHash}-${event.logIndex}`}>
                    <td>{formatDateTime(event.timestamp)}</td>
                    <td>{title}</td>
                    <td>{account && <AddressLink address={account} />}</td>
                    <td className="number">{value}</td>
                    <td>
                      <TransactionLink hash={event.transactionHash}>View</TransactionLink>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

function describeEvent(event: FundEvent, decimals: number): { title: string; account?: Address; value: ReactNode } {
  switch (event.name) {
    case 'CommitmentSet':
      return { title: 'Commitment registered', account: event.investor, value: formatAmount(event.amount, decimals) }
    case 'CallOpened':
      return { title: `Call ${event.callId} opened`, value: formatBps(event.bps) }
    case 'PaymentReceived':
      return {
        title: `Payment for call ${event.callId}`,
        account: event.investor,
        value: formatAmount(event.amount, decimals),
      }
    case 'Withdrawn':
      return { title: 'Withdrawal to the treasury', account: event.treasury, value: formatAmount(event.amount, decimals) }
  }
}
