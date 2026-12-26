import { expect, test } from 'vitest'
import { rolesOf } from './role'

const manager = '0x418c7694e5492865E3DA08D9345A44C404a1E914'
const treasury = '0x0D383786c11723399B48a9e6aC4c8a61B267b448'
const investor = '0x85C17B4d33CC3996D7Fe0896B545c67D3ee75722'
const outsider = '0xE0e4602176fABB281Ab2b91CC20afAdF6D3A9D0d'
const fund = { manager, treasury, investors: [{ address: investor }] } as const

test('detects each role, whatever the letter case of the address', () => {
  const participants = { ...fund, investors: [...fund.investors] }
  expect(rolesOf(manager, participants)).toEqual(['Manager'])
  expect(rolesOf(investor.toLowerCase() as `0x${string}`, participants)).toEqual(['Investor'])
  expect(rolesOf(treasury, participants)).toEqual(['Treasury'])
  expect(rolesOf(outsider, participants)).toEqual(['Observer'])
})

test('reports every role held by the same address', () => {
  expect(rolesOf(manager, { manager, treasury: manager, investors: [{ address: manager }] })).toEqual([
    'Manager',
    'Investor',
    'Treasury',
  ])
})
