import { render, screen, cleanup } from '@testing-library/react'
import { afterEach, expect, it } from 'vitest'
import { HotRankingStatus } from './HotRankingStatus'

afterEach(cleanup)

it('separates the scan time, read time, source and coverage failure', () => {
  render(<HotRankingStatus data={{ items: [], source: 'observer_cache', window_hours: 24, updated_at: 1792584000, stale: true, approximate: false, last_successful_scan_at: '2026-10-21T12:00:00Z', coverage_degraded: true, last_scan_error: 'duplicate_ordinary' }} error={null} />)
  expect(screen.getByText('数据来源：Observer 缓存')).toBeInTheDocument()
  expect(screen.getByText(/最近完整扫描：/)).toBeInTheDocument()
  expect(screen.getByText(/本次读取时间：/)).toBeInTheDocument()
  expect(screen.getByText('最近扫描覆盖异常：duplicate_ordinary')).toBeInTheDocument()
})
