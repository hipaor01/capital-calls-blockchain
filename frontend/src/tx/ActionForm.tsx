import type { ReactNode } from 'react'
import { chain } from '../config'
import { describeError } from './describeError'
import type { ContractAction, Phase } from './useContractAction'

const PHASE_LABELS: Record<Phase, string> = {
  checking: 'Checking with the contract…',
  signing: 'Confirm in your wallet…',
  confirming: 'Waiting for the network…',
}

interface ActionFormProps {
  title: string
  submitLabel: string
  successMessage?: string
  action: ContractAction
  /** False while a field is empty or invalid. */
  ready: boolean
  onSubmit: () => void
  children: ReactNode
}

export function ActionForm({ title, submitLabel, successMessage, action, ready, onSubmit, children }: ActionFormProps) {
  return (
    <form
      className="action"
      onSubmit={(event) => {
        event.preventDefault()
        if (ready && !action.isPending) onSubmit()
      }}
    >
      <h3>{title}</h3>
      <fieldset disabled={action.isPending}>{children}</fieldset>
      <button type="submit" disabled={!ready || action.isPending}>
        {action.isPending ? PHASE_LABELS[action.phase] : submitLabel}
      </button>
      <ActionStatus action={action} successMessage={successMessage} />
    </form>
  )
}

interface ActionStatusProps {
  action: ContractAction
  successMessage?: string
}

export function ActionStatus({ action, successMessage = 'Confirmed.' }: ActionStatusProps) {
  const link = action.hash && (
    <a href={`${chain.blockExplorers.default.url}/tx/${action.hash}`} target="_blank" rel="noreferrer">
      View transaction
    </a>
  )
  return (
    <p className="status" role="status">
      {action.isSuccess && <span className="success">{successMessage} </span>}
      {action.error && <span className="error">{describeError(action.error)} </span>}
      {link}
    </p>
  )
}
