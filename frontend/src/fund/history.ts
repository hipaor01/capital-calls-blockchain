import type { Address, Hash, PublicClient } from 'viem'
import { capitalCallsAbi } from '../contracts/abis'

interface EventOrigin {
  blockNumber: bigint
  logIndex: number
  transactionHash: Hash
  /** Unix seconds. */
  timestamp: bigint
}

export type FundEvent = EventOrigin &
  (
    | { name: 'CommitmentSet'; investor: Address; amount: bigint }
    | { name: 'CallOpened'; callId: bigint; bps: bigint; deadline: bigint }
    | { name: 'PaymentReceived'; callId: bigint; investor: Address; amount: bigint }
    | { name: 'Withdrawn'; treasury: Address; amount: bigint }
  )

export interface FundHistory {
  /** Oldest first. */
  events: FundEvent[]
  /** Last block already read. */
  scannedTo: bigint
}

export type FetchEvents = (fromBlock: bigint, toBlock: bigint) => Promise<FundEvent[]>

/** Recent blocks are read again every time, because the chain can still reorganize them. */
export const REORG_DEPTH = 64n
const PARALLEL_CHUNKS = 4

interface ExtendOptions {
  history: FundHistory | undefined
  startBlock: bigint
  head: bigint
  /** Most blocks the RPC accepts in one query. */
  chunkSize: bigint
  fetchEvents: FetchEvents
  /** Called after every batch, so an interrupted read can resume from there. */
  onProgress?: (history: FundHistory) => void
}

/** Reads the blocks that are missing from `history`, in chunks. */
export async function extendHistory(options: ExtendOptions): Promise<FundHistory> {
  const { startBlock, head, chunkSize, fetchEvents, onProgress } = options
  let history = options.history ?? { events: [], scannedTo: startBlock - 1n }

  const rescanFrom = history.scannedTo + 1n - REORG_DEPTH
  let next = rescanFrom > startBlock ? rescanFrom : startBlock
  // Nodes behind a public RPC are not perfectly in sync: this one may be behind what was already read.
  if (head < history.scannedTo) return history

  while (next <= head) {
    const chunks: [bigint, bigint][] = []
    let from = next
    while (from <= head && chunks.length < PARALLEL_CHUNKS) {
      const to = from + chunkSize - 1n < head ? from + chunkSize - 1n : head
      chunks.push([from, to])
      from = to + 1n
    }
    const found = await Promise.all(chunks.map(([a, b]) => fetchEvents(a, b)))
    const start = next
    history = {
      events: [...history.events.filter((event) => event.blockNumber < start), ...found.flat()],
      scannedTo: from - 1n,
    }
    onProgress?.(history)
    next = from
  }
  return history
}

export function createEventFetcher(client: PublicClient, address: Address): FetchEvents {
  return async (fromBlock, toBlock) => {
    const logs = await client.getContractEvents({ address, abi: capitalCallsAbi, fromBlock, toBlock, strict: true })
    const events = await Promise.all(
      logs.map(async (log): Promise<FundEvent | undefined> => {
        const { blockNumber, logIndex, transactionHash } = log
        // Not every node includes the timestamp in the logs.
        const timestamp = log.blockTimestamp ?? (await client.getBlock({ blockNumber })).timestamp
        const origin = { blockNumber, logIndex, transactionHash, timestamp }
        switch (log.eventName) {
          case 'CommitmentSet':
            return { ...origin, name: log.eventName, investor: log.args.investor, amount: log.args.amount }
          case 'CallOpened': {
            const { callId, bps, deadline } = log.args
            return { ...origin, name: log.eventName, callId, bps, deadline }
          }
          case 'PaymentReceived': {
            const { callId, investor, amount } = log.args
            return { ...origin, name: log.eventName, callId, investor, amount }
          }
          case 'Withdrawn':
            return { ...origin, name: log.eventName, treasury: log.args.treasury, amount: log.args.amount }
          default:
            return undefined
        }
      }),
    )
    return events.filter((event) => event !== undefined)
  }
}
