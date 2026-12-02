import { beforeEach, expect, it, vi } from 'vitest'
import { apiClient } from '../../client'
import { readProfitOperations, type OperationsQuery } from '../profitOperations'

vi.mock('../../client', () => ({ apiClient: { get: vi.fn() } }))
beforeEach(() => { vi.mocked(apiClient.get).mockReset().mockResolvedValue({ data: {} }) })

it.each(['all', 'internal', 'pelican', 'monitor'] as const)('keeps %s expense queries separate from account rollups', async source => {
  await readProfitOperations({ source } as OperationsQuery)
  const options = vi.mocked(apiClient.get).mock.calls[0]![1]!
  expect(options.params.source).toBe(source)
  expect(options.params).not.toHaveProperty('basis')
})

it('uses upstream account procurement accounting for user requests', async () => {
  await readProfitOperations({ source: 'user' } as OperationsQuery)
  expect(vi.mocked(apiClient.get).mock.calls[0]![1]!.params).toMatchObject({ source: 'user', basis: 'account_usage' })
})
