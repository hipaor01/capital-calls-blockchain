import { type Address, isAddress, parseUnits, zeroAddress } from 'viem'

/** Result of reading a form field: a value, or a message to show. `undefined` means still empty. */
export type Parsed<T> = { value: T; error?: undefined } | { value?: undefined; error: string } | undefined

const PLAIN = /^\d+(\.\d+)?$/
const GROUPED = /^\d{1,3}(,\d{3})+(\.\d+)?$/

/** "20,000.5" → base units. Rejects ambiguous input and excess decimals instead of rounding. */
export function parseDecimal(text: string, decimals: number): Parsed<bigint> {
  const input = text.trim()
  if (input === '') return undefined
  if (!PLAIN.test(input) && !GROUPED.test(input)) return { error: 'Enter a number such as 20000, 20,000 or 0.5.' }
  const plain = input.replaceAll(',', '')
  if ((plain.split('.')[1] ?? '').length > decimals) return { error: `Use at most ${decimals} decimals.` }
  const value = parseUnits(plain, decimals)
  return value > 0n ? { value } : { error: 'Enter a number greater than zero.' }
}

export function parseAddress(text: string): Parsed<Address> {
  const input = text.trim()
  if (input === '') return undefined
  // isAddress also checks the checksum of mixed-case addresses, which catches typos.
  if (!isAddress(input)) return { error: 'This address is not valid. Copy it again.' }
  return input === zeroAddress ? { error: 'The zero address is not allowed.' } : { value: input }
}

/** Value of a datetime-local input, in the user's time zone, to Unix seconds. */
export function parseDeadline(text: string, now = Date.now()): Parsed<bigint> {
  if (text === '') return undefined
  const time = new Date(text).getTime()
  if (Number.isNaN(time)) return { error: 'Enter a valid date and time.' }
  return time > now ? { value: BigInt(Math.floor(time / 1000)) } : { error: 'The deadline must be in the future.' }
}

/** Date to the format datetime-local inputs expect, in the user's time zone. */
export function toDateTimeLocal(date: Date): string {
  return new Date(date.getTime() - date.getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
}
