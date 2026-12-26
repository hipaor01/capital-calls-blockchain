import type { Abi, Address, ContractFunctionArgs, ContractFunctionName } from 'viem'
import { capitalCallsAbi, mockUsdAbi } from './abis'

/** A state-changing contract call, ready to be simulated and signed. */
export interface ContractCall {
  address: Address
  abi: Abi
  functionName: string
  args: readonly unknown[]
}

/** Errors raised by the token reach the user through the fund, so every call must be able to decode them. */
const TOKEN_ERRORS = mockUsdAbi.filter((item) => item.type === 'error')

/** Checks the function name and the arguments against the ABI at compile time. */
function contractCall<const abi extends Abi, name extends ContractFunctionName<abi, 'nonpayable'>>(
  address: Address,
  abi: abi,
  functionName: name,
  args: ContractFunctionArgs<abi, 'nonpayable', name>,
): ContractCall {
  return { address, abi: [...abi, ...TOKEN_ERRORS], functionName, args: args as readonly unknown[] }
}

export const mint = (token: Address, to: Address, amount: bigint) => contractCall(token, mockUsdAbi, 'mint', [to, amount])

export const setCommitment = (fund: Address, investor: Address, amount: bigint) =>
  contractCall(fund, capitalCallsAbi, 'setCommitment', [investor, amount])

export const openCall = (fund: Address, bps: bigint, deadline: bigint) =>
  contractCall(fund, capitalCallsAbi, 'openCall', [bps, deadline])

export const withdraw = (fund: Address, amount: bigint) => contractCall(fund, capitalCallsAbi, 'withdraw', [amount])

export const approve = (token: Address, spender: Address, amount: bigint) =>
  contractCall(token, mockUsdAbi, 'approve', [spender, amount])

export const pay = (fund: Address, callId: bigint, amount: bigint) =>
  contractCall(fund, capitalCallsAbi, 'pay', [callId, amount])
