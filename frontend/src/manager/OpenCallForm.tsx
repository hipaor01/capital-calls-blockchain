import { useState } from 'react'
import { AddressLink } from '../components/AddressLink'
import { Field } from '../components/Field'
import { FUND_ADDRESS } from '../config'
import { openCall } from '../contracts/calls'
import { BPS_DENOMINATOR, amountDueInNewCall } from '../fund/obligation'
import type { FundSnapshot } from '../fund/snapshot'
import { formatAmount, formatBps, formatDeadline } from '../lib/format'
import { parseDeadline, parseDecimal, toDateTimeLocal } from '../lib/parse'
import { ActionForm } from '../tx/ActionForm'
import { useContractAction } from '../tx/useContractAction'

const WEEK_MS = 7 * 24 * 60 * 60 * 1000

export function OpenCallForm({ fund }: { fund: FundSnapshot }) {
  const { symbol, decimals } = fund.token
  const action = useContractAction()
  const [percentText, setPercentText] = useState('')
  const [deadlineText, setDeadlineText] = useState(() => toDateTimeLocal(new Date(Date.now() + WEEK_MS)))
  const [accepted, setAccepted] = useState(false)

  const remaining = BPS_DENOMINATOR - fund.calledBps
  // A percentage with two decimals is exactly a number of basis points.
  const parsed = parseDecimal(percentText, 2)
  const bps =
    parsed?.value && parsed.value > remaining ? { error: `At most ${formatBps(remaining)} is left to call.` } : parsed
  const deadline = parseDeadline(deadlineText)

  if (fund.investors.length === 0 || remaining === 0n) {
    return (
      <div className="action">
        <h3>Open a call</h3>
        <p className="muted">
          {remaining === 0n
            ? 'All commitments have been called in full.'
            : 'Register at least one commitment before opening a call.'}
        </p>
      </div>
    )
  }

  // Changing what is being signed requires accepting it again.
  const edit = (set: (value: string) => void) => (value: string) => {
    set(value)
    setAccepted(false)
  }

  return (
    <ActionForm
      title="Open a call"
      submitLabel="Open call"
      action={action}
      ready={bps?.value !== undefined && deadline?.value !== undefined && accepted}
      onSubmit={() => {
        if (!bps?.value || !deadline?.value) return
        action.mutate(openCall(FUND_ADDRESS, bps.value, deadline.value), {
          onSuccess: () => edit(setPercentText)(''),
        })
      }}
    >
      <Field
        label="Percentage of each commitment"
        value={percentText}
        onChange={edit(setPercentText)}
        inputMode="decimal"
        error={bps?.error}
        hint={`${formatBps(remaining)} left to call`}
      />
      <Field
        label="Payment deadline"
        type="datetime-local"
        value={deadlineText}
        onChange={edit(setDeadlineText)}
        error={deadline?.error}
        hint="In your local time"
      />
      {bps?.value && deadline?.value && (
        <div className="review">
          <p>
            Each investor will owe, by {formatDeadline(deadline.value)}:
          </p>
          <ul>
            {fund.investors.map(({ address, commitment }) => (
              <li key={address}>
                <AddressLink address={address} />{' '}
                {formatAmount(amountDueInNewCall(commitment, fund.calledBps, bps.value), decimals)} {symbol}
              </li>
            ))}
          </ul>
          <label className="check">
            <input type="checkbox" checked={accepted} onChange={(event) => setAccepted(event.target.checked)} />
            <span>
              I understand this call cannot be changed or cancelled
              {fund.calls.length === 0 && ', and that it freezes all commitments for good'}.
            </span>
          </label>
        </div>
      )}
    </ActionForm>
  )
}
