import { expect, test } from 'vitest'
import { amountDueInNewCall } from './obligation'

test('applies the percentage to the original commitment', () => {
  expect(amountDueInNewCall(100_000_000_000n, 2_000n, 3_000n)).toBe(30_000_000_000n)
})

test('successive calls add up to exactly the commitment despite rounding', () => {
  const steps = [3_333n, 3_333n, 3_334n]
  let called = 0n
  let total = 0n
  for (const bps of steps) {
    total += amountDueInNewCall(7n, called, bps)
    called += bps
  }
  expect(total).toBe(7n)
})
