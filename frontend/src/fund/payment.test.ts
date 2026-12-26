import { expect, test } from 'vitest'
import { checkPayment, isExpired } from './payment'

test('a call expires one second after its deadline, not at it', () => {
  expect(isExpired(1_000n, 1_000_999)).toBe(false)
  expect(isExpired(1_000n, 1_001_000)).toBe(true)
})

test('checkPayment enforces what is owed and the wallet balance', () => {
  const limits = { outstanding: 100n, balance: 60n, format: String }
  expect(checkPayment({ value: 60n }, limits)).toEqual({ value: 60n })
  expect(checkPayment({ value: 61n }, limits)?.error).toContain('60')
  expect(checkPayment({ value: 101n }, limits)?.error).toContain('100')
  expect(checkPayment({ error: 'bad' }, limits)).toEqual({ error: 'bad' })
  expect(checkPayment(undefined, limits)).toBeUndefined()
})
