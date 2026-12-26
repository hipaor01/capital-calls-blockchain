import { BaseError, ContractFunctionRevertedError, UserRejectedRequestError } from 'viem'

const REVERT_MESSAGES: Record<string, string> = {
  OwnableUnauthorizedAccount: 'This account is not allowed to do this. Only the contract owner can.',
  CommitmentsFrozen: 'Commitments are frozen because a call has already been opened.',
  NoInvestors: 'Register at least one commitment before opening a call.',
  CallExceedsCommitments: 'This percentage would take the total called above 100%.',
  DeadlineNotInFuture: 'The deadline has already passed. Choose a later one.',
  CallExpired: 'The payment deadline has passed.',
  NotInvestor: 'This account is not an investor in the fund.',
  AmountExceedsOutstanding: 'This is more than you still owe in this call.',
  ERC20InsufficientAllowance: 'The approved amount is not enough. Approve it again, or wait a few seconds and retry.',
  ERC20InsufficientBalance: 'Your wallet does not have enough tokens.',
  AmountExceedsWithdrawable: 'This is more than the amount available to withdraw.',
}

/** Turns wallet, RPC and contract errors into one sentence for the user. */
export function describeError(error: Error): string {
  if (!(error instanceof BaseError)) return error.message
  if (error.walk((e) => e instanceof UserRejectedRequestError)) return 'You rejected the transaction in your wallet.'
  const revert = error.walk((e) => e instanceof ContractFunctionRevertedError)
  if (revert instanceof ContractFunctionRevertedError) {
    const name = revert.data?.errorName
    return (name && REVERT_MESSAGES[name]) ?? `The contract rejected this${name ? `: ${name}` : ''}.`
  }
  return error.shortMessage
}
