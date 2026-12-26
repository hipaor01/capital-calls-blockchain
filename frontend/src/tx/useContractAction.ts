import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import type { Hash } from 'viem'
import { useConfig, useConnection } from 'wagmi'
import { simulateContract, waitForTransactionReceipt, writeContract } from 'wagmi/actions'
import { chain } from '../config'
import type { ContractCall } from '../contracts/calls'
import { HISTORY_QUERY_KEY } from '../fund/useFundHistory'
import { FUND_QUERY_KEY } from '../fund/useFundSnapshot'

export type Phase = 'checking' | 'signing' | 'confirming'

/** Runs one contract call at a time: simulate, sign, wait for the receipt and refresh the fund. */
export function useContractAction() {
  const config = useConfig()
  const queryClient = useQueryClient()
  const { address: account } = useConnection()
  const [phase, setPhase] = useState<Phase>('checking')
  const [hash, setHash] = useState<Hash>()

  const mutation = useMutation({
    mutationFn: async (call: ContractCall) => {
      const request = { ...call, account, chainId: chain.id }
      setHash(undefined)

      // Fails here, before the wallet opens, if the contract would reject the call.
      setPhase('checking')
      await simulateContract(config, request)

      setPhase('signing')
      const sent = await writeContract(config, request)
      setHash(sent)

      setPhase('confirming')
      let cancelled = false
      const receipt = await waitForTransactionReceipt(config, {
        hash: sent,
        chainId: chain.id,
        // The user can speed up or cancel the transaction from the wallet.
        onReplaced: ({ reason }) => {
          cancelled = reason !== 'repriced'
        },
      })
      setHash(receipt.transactionHash)
      if (cancelled) throw new Error('The transaction was cancelled or replaced from the wallet.')
    },
    onSettled: () => {
      // Not awaited: a slow history must not delay the result of the action.
      void queryClient.invalidateQueries({ queryKey: HISTORY_QUERY_KEY })
      return queryClient.invalidateQueries({ queryKey: FUND_QUERY_KEY })
    },
  })

  return { ...mutation, phase, hash }
}

export type ContractAction = ReturnType<typeof useContractAction>
