import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderHook, act, cleanup } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import type { PropsWithChildren } from 'react'
import { useHotRanking } from './hot-ranking'

afterEach(() => { cleanup(); vi.useRealTimers(); vi.unstubAllGlobals() })

it('hides an Observer result when its scan crosses 24 hours even if refresh fails', async () => {
  vi.useFakeTimers()
  const now = new Date('2026-10-21T12:00:00Z')
  vi.setSystemTime(now)
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')))
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  client.setQueryData(['hot-posts', 10], { items: [{ id: 1 }], source: 'observer', window_hours: 24, updated_at: now.getTime() / 1000, stale: true, approximate: false, last_successful_scan_at: new Date(now.getTime() - 24 * 60 * 60_000 + 1000).toISOString() })
  const wrapper = ({ children }: PropsWithChildren) => <QueryClientProvider client={client}>{children}</QueryClientProvider>
  const { result } = renderHook(useHotRanking, { wrapper })
  expect(result.current.data?.source).toBe('observer')
  await act(async () => { await vi.advanceTimersByTimeAsync(1002) })
  expect(result.current.data).toBeUndefined()
  expect(result.current.error).toBeTruthy()
  client.clear()
})

it('removes an expired approximation when it cannot load a replacement', async () => {
  vi.useFakeTimers()
  const now = new Date('2026-10-21T12:00:00Z')
  vi.setSystemTime(now)
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')))
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  client.setQueryData(['hot-posts', 10], { items: [{ id: 1, timestamp: now.getTime() / 1000 - 86400 + 1 }], source: 'live_recent', window_hours: 24, updated_at: now.getTime() / 1000, stale: false, approximate: true })
  const wrapper = ({ children }: PropsWithChildren) => <QueryClientProvider client={client}>{children}</QueryClientProvider>
  const { result } = renderHook(useHotRanking, { wrapper })
  expect(result.current.data?.items).toHaveLength(1)
  await act(async () => { await vi.advanceTimersByTimeAsync(1002) })
  expect(result.current.data).toBeUndefined()
  expect(result.current.error).toBeTruthy()
  client.clear()
})
