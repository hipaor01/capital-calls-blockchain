import { expect, test } from 'vitest'
import { formatAmount, formatBps, shortAddress } from './format'

test('formatAmount groups thousands and keeps every decimal', () => {
  expect(formatAmount(0n, 6)).toBe('0')
  expect(formatAmount(1n, 6)).toBe('0.000001')
  expect(formatAmount(20_000_000_000n, 6)).toBe('20,000')
  expect(formatAmount(1_234_567_500_000n, 6)).toBe('1,234,567.5')
  expect(formatAmount(1_234_567n, 6)).toBe('1.234567')
})

test('formatAmount does not round beyond Number precision', () => {
  expect(formatAmount(9_007_199_254_740_993_000_001n, 6)).toBe('9,007,199,254,740,993.000001')
})

test('formatBps converts basis points to a percentage', () => {
  expect(formatBps(2_000n)).toBe('20%')
  expect(formatBps(1_250n)).toBe('12.5%')
  expect(formatBps(1n)).toBe('0.01%')
})

test('shortAddress keeps both ends', () => {
  expect(shortAddress('0xcBC053C6Dc216ED859de961A0cB1f4319Ddf7bC5')).toBe('0xcBC0…7bC5')
})
