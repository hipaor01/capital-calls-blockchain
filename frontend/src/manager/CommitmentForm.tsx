import { useState } from 'react'
import { isAddressEqual } from 'viem'
import { AmountField } from '../components/AmountField'
import { FUND_ADDRESS } from '../config'
import { setCommitment } from '../contracts/calls'
import type { FundSnapshot } from '../fund/snapshot'
import { formatAmount } from '../lib/format'
import { parseAddress, parseDecimal } from '../lib/parse'
import { ActionForm } from '../tx/ActionForm'
import { useContractAction } from '../tx/useContractAction'
import { InvestorField } from './InvestorField'

export function CommitmentForm({ fund }: { fund: FundSnapshot }) {
  const { symbol, decimals } = fund.token
  const action = useContractAction()
  const [investorText, setInvestorText] = useState('')
  const [amountText, setAmountText] = useState('')
  const investor = parseAddress(investorText)
  const amount = parseDecimal(amountText, decimals)

  if (fund.calls.length > 0) {
    return (
      <div className="action">
        <h3>Register a commitment</h3>
        <p className="muted">Commitments were frozen when the first call opened. They can no longer change.</p>
      </div>
    )
  }

  const current = fund.investors.find(({ address }) => investor?.value && isAddressEqual(address, investor.value))

  return (
    <ActionForm
      title="Register a commitment"
      submitLabel={current ? 'Update commitment' : 'Register commitment'}
      action={action}
      ready={investor?.value !== undefined && amount?.value !== undefined}
      onSubmit={() => {
        if (!investor?.value || !amount?.value) return
        action.mutate(setCommitment(FUND_ADDRESS, investor.value, amount.value), {
          onSuccess: () => {
            setInvestorText('')
            setAmountText('')
          },
        })
      }}
    >
      <InvestorField
        label="Investor address"
        value={investorText}
        onChange={setInvestorText}
        error={investor?.error}
        hint={current && `Replaces the current ${formatAmount(current.commitment, decimals)} ${symbol}.`}
        investors={fund.investors}
      />
      <AmountField label="Commitment" token={fund.token} value={amountText} onChange={setAmountText} parsed={amount} />
    </ActionForm>
  )
}
