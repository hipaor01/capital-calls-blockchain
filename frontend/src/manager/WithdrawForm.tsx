import { useState } from 'react'
import { formatUnits } from 'viem'
import { AddressLink } from '../components/AddressLink'
import { AmountField } from '../components/AmountField'
import { FUND_ADDRESS } from '../config'
import { withdraw } from '../contracts/calls'
import type { FundSnapshot } from '../fund/snapshot'
import { formatAmount } from '../lib/format'
import { parseDecimal } from '../lib/parse'
import { ActionForm } from '../tx/ActionForm'
import { useContractAction } from '../tx/useContractAction'

export function WithdrawForm({ fund }: { fund: FundSnapshot }) {
  const { symbol, decimals } = fund.token
  const available = `${formatAmount(fund.withdrawable, decimals)} ${symbol}`
  const action = useContractAction()
  const [amountText, setAmountText] = useState('')
  const parsed = parseDecimal(amountText, decimals)
  const amount =
    parsed?.value && parsed.value > fund.withdrawable ? { error: `Only ${available} is available.` } : parsed

  return (
    <ActionForm
      title="Withdraw to the treasury"
      submitLabel="Withdraw"
      action={action}
      ready={amount?.value !== undefined}
      onSubmit={() => {
        if (!amount?.value) return
        action.mutate(withdraw(FUND_ADDRESS, amount.value), { onSuccess: () => setAmountText('') })
      }}
    >
      <p className="muted">
        Goes to <AddressLink address={fund.treasury} />, the treasury set at deployment.
      </p>
      <AmountField
        label="Amount"
        token={fund.token}
        value={amountText}
        onChange={setAmountText}
        parsed={amount}
        available={fund.withdrawable}
      />
      <button
        type="button"
        className="secondary"
        disabled={fund.withdrawable === 0n}
        onClick={() => setAmountText(formatUnits(fund.withdrawable, decimals))}
      >
        Use full amount
      </button>
    </ActionForm>
  )
}
