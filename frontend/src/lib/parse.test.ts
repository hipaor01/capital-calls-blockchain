import { expect, test } from 'vitest'
import { parseAddress, parseDeadline, parseDecimal, toDateTimeLocal } from './parse'

test('parseDecimal reads plain and grouped numbers exactly', () => {
  expect(parseDecimal('20000', 6)?.value).toBe(20_000_000_000n)
  expect(parseDecimal(' 20,000.5 ', 6)?.value).toBe(20_000_500_000n)
  expect(parseDecimal('0.000001', 6)?.value).toBe(1n)
  expect(parseDecimal('12.5', 2)?.value).toBe(1_250n)
})

test('parseDecimal rejects ambiguous, negative, zero and over-precise input', () => {
  for (const input of ['1,5', '20,00', '1.000.000', '-5', '1e3', 'abc', '0', '0.0000001']) {
    expect(parseDecimal(input, 6)?.error, input).toBeTruthy()
  }
  expect(parseDecimal('  ', 6)).toBeUndefined()
})

test('parseAddress rejects typos and the zero address', () => {
  expect(parseAddress('0x85C17B4d33CC3996D7Fe0896B545c67D3ee75722')?.value).toBeTruthy()
  expect(parseAddress('0x85c17B4d33CC3996D7Fe0896B545c67D3ee75722')?.error).toBeTruthy()
  expect(parseAddress('0x123')?.error).toBeTruthy()
  expect(parseAddress(`0x${'0'.repeat(40)}`)?.error).toBeTruthy()
})

test('parseDeadline round-trips local time and rejects the past', () => {
  const date = new Date('2027-01-02T08:33:00Z')
  expect(parseDeadline(toDateTimeLocal(date), date.getTime() - 1)?.value).toBe(BigInt(date.getTime() / 1000))
  expect(parseDeadline(toDateTimeLocal(date), date.getTime())?.error).toBeTruthy()
})
