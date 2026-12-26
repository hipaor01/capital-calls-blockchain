import { useState } from 'react'
import { formatUnits, isAddressEqual } from 'viem'
import { AmountField } from '../components/AmountField'
import { FUND_ADDRESS } from '../config'
import { approve, pay } from '../contracts/calls'
import { checkPayment, isExpired } from '../fund/payment'
import type { FundCall, FundSnapshot, Investor } from '../fund/snapshot'
import { formatAmount, formatBps, formatDeadline } from '../lib/format'
import { parseDecimal } from '../lib/parse'
import { ActionForm, ActionStatus } from '../tx/ActionForm'
import { useContractAction } from '../tx/useContractAction'

interface PayFormProps {
  call: FundCall
  token: FundSnapshot['token']
  investor: Investor
}

/** Pays one call in two transactions: approve lets the fund take the amount, pay hands it over. */
export function PayForm({ call, token, investor }: PayFormProps) {
  const action = useContractAction()
  // Until the user types, the amount follows what is still owed.
  const [typedAmount, setTypedAmount] = useState<string>()

  const obligation = call.obligations.find((o) => isAddressEqual(o.investor, investor.address))
  if (!obligation) return null

  const { due, paid, outstanding } = obligation
  const format = (value: bigint) => `${formatAmount(value, token.decimals)} ${token.symbol}`
  const title = `Call ${call.id}: ${formatBps(call.bps)}`

  if (outstanding === 0n || isExpired(call.deadline)) {
    return (
      <div className="action">
        <h3>{title}</h3>
        <p className="muted">
          {due === 0n
            ? 'You owe nothing in this call.'
            : outstanding === 0n
              ? `Paid in full: ${format(paid)}.`
              : `The deadline passed on ${formatDeadline(call.deadline)} with ${format(outstanding)} unpaid. The contract no longer accepts payments for this call.`}
        </p>
        <ActionStatus action={action} successMessage="Payment confirmed." />
      </div>
    )
  }

  const amountText = typedAmount ?? formatUnits(outstanding, token.decimals)
  const amount = checkPayment(parseDecimal(amountText, token.decimals), {
    outstanding,
    balance: investor.tokenBalance,
    format,
  })
  const approved = amount?.value !== undefined && investor.allowance >= amount.value
  const lastWasApproval = action.variables?.functionName === 'approve'

  return (
    <ActionForm
      title={title}
      submitLabel={approved ? 'Step 2 of 2: Pay' : 'Step 1 of 2: Approve'}
      successMessage={lastWasApproval ? 'Approved. No tokens have moved yet: now pay.' : 'Payment confirmed.'}
      action={action}
      ready={amount?.value !== undefined}
      onSubmit={() => {
        if (!amount?.value) return
        if (approved) {
          action.mutate(pay(FUND_ADDRESS, call.id, amount.value), { onSuccess: () => setTypedAmount(undefined) })
        } else {
          action.mutate(approve(token.address, FUND_ADDRESS, amount.value))
        }
      }}
    >
      <p className="muted">
        You owe {format(outstanding)}
        {paid > 0n && `, after paying ${format(paid)}`}. Pay by {formatDeadline(call.deadline)}, in one or several
        payments.
      </p>
      <AmountField
        label="Amount to pay"
        token={token}
        value={amountText}
        onChange={setTypedAmount}
        parsed={amount}
      />
      <p className="muted">
        {approved
          ? 'The fund is allowed to take this amount. Paying sends it.'
          : 'First allow the fund to take this amount. If your wallet asks for a spending cap, keep the one it suggests.'}
      </p>
    </ActionForm>
  )
}
