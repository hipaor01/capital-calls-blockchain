import type { FundSnapshot } from '../fund/snapshot'
import { formatAmount } from '../lib/format'
import type { Parsed } from '../lib/parse'
import { Field } from './Field'

interface AmountFieldProps {
  label: string
  token: FundSnapshot['token']
  value: string
  onChange: (value: string) => void
  parsed: Parsed<bigint>
  /** Upper limit, if any, shown next to the amount. Checking it is up to the form. */
  available?: bigint
}

/** Token amount input. Repeats the amount as it was understood, so "20.000" is not mistaken for 20,000. */
export function AmountField({ label, token, value, onChange, parsed, available }: AmountFieldProps) {
  const format = (amount: bigint) => `${formatAmount(amount, token.decimals)} ${token.symbol}`
  const understood = parsed?.value !== undefined ? format(parsed.value) : undefined
  const limit = available !== undefined ? format(available) : undefined
  const hint = understood && limit ? `${understood} of ${limit}` : (understood ?? (limit && `${limit} available`))
  return (
    <Field
      label={`${label} (${token.symbol})`}
      value={value}
      onChange={onChange}
      inputMode="decimal"
      error={parsed?.error}
      hint={hint}
    />
  )
}
