import { expect, test } from 'vitest'
import { type FundEvent, type FundHistory, REORG_DEPTH, extendHistory } from './history'
import { HistoryStore } from './historyStore'

const event = (block: bigint, amount = 1n): FundEvent => ({
  name: 'Withdrawn',
  treasury: '0x0D383786c11723399B48a9e6aC4c8a61B267b448',
  amount,
  blockNumber: block,
  logIndex: 0,
  transactionHash: `0x${block.toString(16).padStart(64, '0')}`,
  timestamp: block * 12n,
})

function fakeChain(events: FundEvent[]) {
  const queries: [bigint, bigint][] = []
  return {
    queries,
    fetchEvents: async (from: bigint, to: bigint) => {
      queries.push([from, to])
      return events.filter((e) => e.blockNumber >= from && e.blockNumber <= to)
    },
  }
}

const options = { startBlock: 1_000n, chunkSize: 100n }

test('covers every block exactly once, within the query limit', async () => {
  const chain = fakeChain([event(1_000n), event(1_099n), event(1_100n), event(1_950n)])
  const history = await extendHistory({ ...options, history: undefined, head: 1_950n, fetchEvents: chain.fetchEvents })

  expect(history.scannedTo).toBe(1_950n)
  expect(history.events.map((e) => e.blockNumber)).toEqual([1_000n, 1_099n, 1_100n, 1_950n])
  let next = 1_000n
  for (const [from, to] of chain.queries) {
    expect(from).toBe(next)
    expect(to - from + 1n).toBeLessThanOrEqual(100n)
    next = to + 1n
  }
  expect(next).toBe(1_951n)
})

test('later reads only fetch recent blocks and replace reorganized events without duplicates', async () => {
  const first = await extendHistory({
    ...options,
    history: undefined,
    head: 2_000n,
    fetchEvents: fakeChain([event(1_500n), event(1_990n, 1n)]).fetchEvents,
  })
  const chain = fakeChain([event(1_500n), event(1_991n, 2n), event(2_005n)])
  const second = await extendHistory({ ...options, history: first, head: 2_010n, fetchEvents: chain.fetchEvents })

  expect(chain.queries[0]?.[0]).toBe(2_001n - REORG_DEPTH)
  expect(second.events.map((e) => e.blockNumber)).toEqual([1_500n, 1_991n, 2_005n])
})

test('ignores a node that is behind', async () => {
  const history: FundHistory = { events: [event(1_990n)], scannedTo: 2_000n }
  const chain = fakeChain([])
  expect(await extendHistory({ ...options, history, head: 1_995n, fetchEvents: chain.fetchEvents })).toBe(history)
  expect(chain.queries).toEqual([])
})

test('an interrupted read keeps what it had finished', async () => {
  let saved: FundHistory | undefined
  const fetchEvents = async (from: bigint) => {
    if (from >= 1_400n) throw new Error('RPC down')
    return from === 1_000n ? [event(1_000n)] : []
  }
  const read = extendHistory({ ...options, history: undefined, head: 3_000n, fetchEvents, onProgress: (h) => (saved = h) })
  await expect(read).rejects.toThrow('RPC down')
  expect(saved).toEqual({ events: [event(1_000n)], scannedTo: 1_399n })
})

test('HistoryStore round-trips bigints and survives corrupt data', () => {
  const data = new Map<string, string>()
  const store = new HistoryStore('k', { getItem: (k) => data.get(k) ?? null, setItem: (k, v) => void data.set(k, v) })
  expect(store.load()).toBeUndefined()
  const history = { events: [event(5n)], scannedTo: 9n }
  store.save(history)
  expect(store.load()).toEqual(history)
  data.set('k', '{broken')
  expect(store.load()).toBeUndefined()
})
