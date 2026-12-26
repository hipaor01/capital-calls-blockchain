import { useQuery } from '@tanstack/react-query'
import { FUND_ADDRESS, FUND_DEPLOY_BLOCK, HISTORY_BLOCK_RANGE, chain, historyClient } from '../config'
import { createEventFetcher, extendHistory } from './history'
import { HistoryStore } from './historyStore'

export const HISTORY_QUERY_KEY = ['fund-history', chain.id, FUND_ADDRESS]

const store = new HistoryStore(`${HISTORY_QUERY_KEY.join(':')}:${FUND_DEPLOY_BLOCK}`, window.localStorage)
const fetchEvents = createEventFetcher(historyClient, FUND_ADDRESS)

export function useFundHistory() {
  return useQuery({
    queryKey: HISTORY_QUERY_KEY,
    queryFn: async () =>
      extendHistory({
        history: store.load(),
        startBlock: FUND_DEPLOY_BLOCK,
        head: await historyClient.getBlockNumber({ cacheTime: 0 }),
        chunkSize: HISTORY_BLOCK_RANGE,
        fetchEvents,
        onProgress: (history) => store.save(history),
      }),
    refetchInterval: 15_000,
  })
}
