import { useId } from 'react'
import { Field } from '../components/Field'
import type { Investor } from '../fund/snapshot'

interface InvestorFieldProps {
  label: string
  value: string
  onChange: (value: string) => void
  error?: string
  hint?: string
  investors: Investor[]
}

/** Address input that suggests the registered investors. */
export function InvestorField({ investors, ...field }: InvestorFieldProps) {
  const listId = useId()
  return (
    <>
      <Field {...field} placeholder="0x…" spellCheck={false} list={listId} />
      <datalist id={listId}>
        {investors.map(({ address }, i) => (
          <option key={address} value={address}>{`Investor ${i + 1}`}</option>
        ))}
      </datalist>
    </>
  )
}
