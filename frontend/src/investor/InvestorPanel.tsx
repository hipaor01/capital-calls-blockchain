import type { FundSnapshot, Investor } from '../fund/snapshot'
import { PayForm } from './PayForm'

export function InvestorPanel({ fund, investor }: { fund: FundSnapshot; investor: Investor }) {
  return (
    <section>
      <h2>Your payments</h2>
      {fund.calls.length === 0 ? (
        <p className="muted">No calls opened yet, so you have nothing to pay.</p>
      ) : (
        <div className="actions">
          {fund.calls.toReversed().map((call) => (
            <PayForm key={call.id} call={call} token={fund.token} investor={investor} />
          ))}
        </div>
      )}
    </section>
  )
}
