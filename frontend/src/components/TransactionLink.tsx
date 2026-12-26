import type { ReactNode } from 'react'
import type { Hash } from 'viem'
import { chain } from '../config'

export function TransactionLink({ hash, children }: { hash: Hash; children: ReactNode }) {
  return (
    <a href={`${chain.blockExplorers.default.url}/tx/${hash}`} target="_blank" rel="noreferrer" title={hash}>
      {children}
    </a>
  )
}
