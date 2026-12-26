export const BPS_DENOMINATOR = 10_000n

/** Preview of `CapitalCalls.amountDue` for a call that is not open yet. Same formula and rounding. */
export function amountDueInNewCall(commitment: bigint, calledBps: bigint, bps: bigint): bigint {
  const calledAt = (cumulativeBps: bigint) => (commitment * cumulativeBps) / BPS_DENOMINATOR
  return calledAt(calledBps + bps) - calledAt(calledBps)
}
