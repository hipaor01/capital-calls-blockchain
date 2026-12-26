import type { Parsed } from '../lib/parse'

/** The contract accepts payments up to the deadline, inclusive. */
export function isExpired(deadline: bigint, now = Date.now()): boolean {
  return BigInt(Math.floor(now / 1000)) > deadline
}

interface PaymentLimits {
  outstanding: bigint
  balance: bigint
  format: (amount: bigint) => string
}

/** Applies the limits the contract and the token will enforce on a payment. */
export function checkPayment(amount: Parsed<bigint>, { outstanding, balance, format }: PaymentLimits): Parsed<bigint> {
  if (!amount?.value) return amount
  if (amount.value > outstanding) return { error: `You only owe ${format(outstanding)} in this call.` }
  if (amount.value > balance) return { error: `Your wallet only has ${format(balance)}.` }
  return amount
}
