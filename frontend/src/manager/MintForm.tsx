import { useState } from 'react'
import { AmountField } from '../components/AmountField'
import { mint } from '../contracts/calls'
import type { FundSnapshot } from '../fund/snapshot'
import { parseAddress, parseDecimal } from '../lib/parse'
import { ActionForm } from '../tx/ActionForm'
import { useContractAction } from '../tx/useContractAction'
import { InvestorField } from './InvestorField'

export function MintForm({ fund }: { fund: FundSnapshot }) {
  const { address: token, decimals } = fund.token
  const action = useContractAction()
  const [recipientText, setRecipientText] = useState('')
  const [amountText, setAmountText] = useState('')
  const recipient = parseAddress(recipientText)
  const amount = parseDecimal(amountText, decimals)

  return (
    <ActionForm
      title="Mint test tokens"
      submitLabel="Mint"
      action={action}
      ready={recipient?.value !== undefined && amount?.value !== undefined}
      onSubmit={() => {
        if (!recipient?.value || !amount?.value) return
        action.mutate(mint(token, recipient.value, amount.value), { onSuccess: () => setAmountText('') })
      }}
    >
      <InvestorField
        label="Recipient address"
        value={recipientText}
        onChange={setRecipientText}
        error={recipient?.error}
        investors={fund.investors}
      />
      <AmountField label="Amount" token={fund.token} value={amountText} onChange={setAmountText} parsed={amount} />
    </ActionForm>
  )
}
