import type { FundSnapshot } from '../fund/snapshot'
import { CommitmentForm } from './CommitmentForm'
import { MintForm } from './MintForm'
import { OpenCallForm } from './OpenCallForm'
import { WithdrawForm } from './WithdrawForm'

export function ManagerPanel({ fund }: { fund: FundSnapshot }) {
  return (
    <section>
      <h2>Manager actions</h2>
      <div className="actions">
        <CommitmentForm fund={fund} />
        <MintForm fund={fund} />
        <OpenCallForm fund={fund} />
        <WithdrawForm fund={fund} />
      </div>
    </section>
  )
}
