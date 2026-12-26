import { formatUnits } from 'viem'

/** Base units to a readable amount, without losing precision: 20000000000n → "20,000". */
export function formatAmount(value: bigint, decimals: number): string {
  const [whole = '0', fraction] = formatUnits(value, decimals).split('.')
  const grouped = whole.replace(/\B(?=(\d{3})+(?!\d))/g, ',')
  return fraction ? `${grouped}.${fraction}` : grouped
}

/** Basis points to a percentage: 2000n → "20%". */
export function formatBps(bps: bigint): string {
  return `${formatAmount(bps, 2)}%`
}

/** Unix seconds to the user's local date and time. */
export function formatDateTime(seconds: bigint): string {
  return new Date(Number(seconds) * 1000).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short' })
}

export function shortAddress(address: string): string {
  return `${address.slice(0, 6)}…${address.slice(-4)}`
}
