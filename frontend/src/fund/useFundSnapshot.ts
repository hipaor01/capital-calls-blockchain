import { useQuery } from '@tanstack/react-query'
import { usePublicClient } from 'wagmi'
import { FUND_ADDRESS, chain } from '../config'
import { readFundSnapshot } from './snapshot'

export const FUND_QUERY_KEY = ['fund', chain.id, FUND_ADDRESS]

export function useFundSnapshot() {
  const client = usePublicClient({ chainId: chain.id })
  return useQuery({
    queryKey: FUND_QUERY_KEY,
    queryFn: () => readFundSnapshot(client, FUND_ADDRESS),
    refetchInterval: 15_000,
  })
}
