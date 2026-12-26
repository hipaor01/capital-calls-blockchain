import type { FundHistory } from './history'

type TextStore = Pick<Storage, 'getItem' | 'setItem'>

const BIGINT_TAG = 'bigint:'

/** Keeps the history already read in the browser. It is only a cache: losing it means reading it again. */
export class HistoryStore {
  constructor(
    private readonly key: string,
    private readonly storage: TextStore,
  ) {}

  load(): FundHistory | undefined {
    try {
      const text = this.storage.getItem(this.key)
      if (!text) return undefined
      const history = JSON.parse(text, (_, value) =>
        typeof value === 'string' && value.startsWith(BIGINT_TAG) ? BigInt(value.slice(BIGINT_TAG.length)) : value,
      )
      return typeof history?.scannedTo === 'bigint' && Array.isArray(history.events) ? history : undefined
    } catch {
      return undefined
    }
  }

  save(history: FundHistory): void {
    try {
      this.storage.setItem(
        this.key,
        JSON.stringify(history, (_, value) => (typeof value === 'bigint' ? `${BIGINT_TAG}${value}` : value)),
      )
    } catch {
      // Storage full or blocked: the page still works, it just reads everything again next time.
    }
  }
}
