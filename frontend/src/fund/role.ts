import { type Address, isAddressEqual } from 'viem'
import type { FundSnapshot } from './snapshot'

export type Role = 'Manager' | 'Investor' | 'Treasury' | 'Observer'

type Participants = Pick<FundSnapshot, 'manager' | 'treasury'> & { investors: { address: Address }[] }

/** An address can hold several roles: nothing in the contract prevents it. */
export function rolesOf(account: Address, fund: Participants): Role[] {
  const roles: Role[] = []
  if (isAddressEqual(account, fund.manager)) roles.push('Manager')
  if (fund.investors.some((investor) => isAddressEqual(account, investor.address))) roles.push('Investor')
  if (isAddressEqual(account, fund.treasury)) roles.push('Treasury')
  return roles.length > 0 ? roles : ['Observer']
}
