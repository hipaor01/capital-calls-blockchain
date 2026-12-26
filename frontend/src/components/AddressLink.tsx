import type { Address } from 'viem'
import { chain } from '../config'
import { shortAddress } from '../lib/format'

export function AddressLink({ address }: { address: Address }) {
  return (
    <a
      className="address"
      href={`${chain.blockExplorers.default.url}/address/${address}`}
      target="_blank"
      rel="noreferrer"
      title={address}
    >
      {shortAddress(address)}
    </a>
  )
}
