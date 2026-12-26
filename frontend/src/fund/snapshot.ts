import { type Address, type PublicClient, erc20Abi } from 'viem'
import { capitalCallsAbi } from '../contracts/abis'

export interface Obligation {
  investor: Address
  due: bigint
  paid: bigint
  outstanding: bigint
}

export interface FundCall {
  id: bigint
  bps: bigint
  deadline: bigint
  obligations: Obligation[]
}

export interface Investor {
  address: Address
  commitment: bigint
  called: bigint
  tokenBalance: bigint
  /** How much the fund may currently take from the investor's wallet. */
  allowance: bigint
}

export interface FundSnapshot {
  manager: Address
  treasury: Address
  treasuryBalance: bigint
  token: { address: Address; symbol: string; decimals: number }
  totalCommitted: bigint
  calledBps: bigint
  totalPaid: bigint
  totalWithdrawn: bigint
  withdrawable: bigint
  investors: Investor[]
  calls: FundCall[]
}

const range = (length: bigint) => Array.from({ length: Number(length) }, (_, i) => BigInt(i))

/** Reads the whole fund. viem's multicall groups each stage into as few RPC requests as possible. */
export async function readFundSnapshot(client: PublicClient, address: Address): Promise<FundSnapshot> {
  const fund = { address, abi: capitalCallsAbi } as const

  const [manager, treasury, tokenAddress, totalCommitted, calledBps, totalPaid, totalWithdrawn, withdrawable, investorCount, callCount] =
    await client.multicall({
      allowFailure: false,
      contracts: [
        { ...fund, functionName: 'owner' },
        { ...fund, functionName: 'treasury' },
        { ...fund, functionName: 'paymentToken' },
        { ...fund, functionName: 'totalCommitted' },
        { ...fund, functionName: 'calledBps' },
        { ...fund, functionName: 'totalPaid' },
        { ...fund, functionName: 'totalWithdrawn' },
        { ...fund, functionName: 'withdrawable' },
        { ...fund, functionName: 'investorCount' },
        { ...fund, functionName: 'callCount' },
      ],
    })

  const token = { address: tokenAddress, abi: erc20Abi } as const
  const callIds = range(callCount)

  const [[symbol, decimals, treasuryBalance], addresses, rawCalls] = await Promise.all([
    client.multicall({
      allowFailure: false,
      contracts: [
        { ...token, functionName: 'symbol' },
        { ...token, functionName: 'decimals' },
        { ...token, functionName: 'balanceOf', args: [treasury] },
      ],
    }),
    client.multicall({
      allowFailure: false,
      contracts: range(investorCount).map((i) => ({ ...fund, functionName: 'investorAt', args: [i] }) as const),
    }),
    client.multicall({
      allowFailure: false,
      contracts: callIds.map((id) => ({ ...fund, functionName: 'getCall', args: [id] }) as const),
    }),
  ])

  const readObligation = async (id: bigint, investor: Address): Promise<Obligation> => {
    const [due, paid, outstanding] = await client.multicall({
      allowFailure: false,
      contracts: [
        { ...fund, functionName: 'amountDue', args: [id, investor] },
        { ...fund, functionName: 'paidAmount', args: [id, investor] },
        { ...fund, functionName: 'outstanding', args: [id, investor] },
      ],
    })
    return { investor, due, paid, outstanding }
  }

  const readInvestor = async (investor: Address): Promise<Investor> => {
    const [commitment, called, tokenBalance, allowance] = await client.multicall({
      allowFailure: false,
      contracts: [
        { ...fund, functionName: 'commitmentOf', args: [investor] },
        { ...fund, functionName: 'totalCalledFor', args: [investor] },
        { ...token, functionName: 'balanceOf', args: [investor] },
        { ...token, functionName: 'allowance', args: [investor, address] },
      ],
    })
    return { address: investor, commitment, called, tokenBalance, allowance }
  }

  const [investors, calls] = await Promise.all([
    Promise.all(addresses.map(readInvestor)),
    Promise.all(
      rawCalls.map(async (call, i): Promise<FundCall> => {
        const id = BigInt(i)
        return {
          id,
          bps: call.cumulativeBpsAfter - call.cumulativeBpsBefore,
          deadline: call.deadline,
          obligations: await Promise.all(addresses.map((investor) => readObligation(id, investor))),
        }
      }),
    ),
  ])

  return {
    manager,
    treasury,
    treasuryBalance,
    token: { address: tokenAddress, symbol, decimals },
    totalCommitted,
    calledBps,
    totalPaid,
    totalWithdrawn,
    withdrawable,
    investors,
    calls,
  }
}
