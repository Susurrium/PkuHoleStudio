import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { api } from '../../lib/api'

export function useHotRanking() {
  const query = useQuery({ queryKey: ['hot-posts', 10], queryFn: () => api.hotPosts(10), retry: false, staleTime: 60_000, refetchInterval: 5 * 60_000 })
  const [now, setNow] = useState(Date.now)
  const scan = query.data?.last_successful_scan_at
  const expires = query.data?.source !== 'live_recent' && scan ? Date.parse(scan) + 24 * 60 * 60_000 : null
  const clock = Math.max(now, Date.now())
  const data = query.data
  const windowMs = (data?.window_hours ?? 24) * 60 * 60_000
  const items = data?.items.filter(item => !item.timestamp || item.timestamp * 1000 >= clock - windowMs)
  const deadlines = data?.items.flatMap(item => item.timestamp && item.timestamp * 1000 + windowMs >= clock ? [item.timestamp * 1000 + windowMs] : []) ?? []
  if (expires !== null && Number.isFinite(expires) && expires >= clock) deadlines.push(expires)
  const deadline = deadlines.length ? Math.min(...deadlines) : null
  const refetch = query.refetch
  useEffect(() => {
    if (deadline === null) return
    const timeout = window.setTimeout(() => {
      const current = Date.now()
      setNow(current)
      const observerExpired = expires !== null && current > expires
      const allPostsExpired = data?.items.length && data.items.every(item => item.timestamp && item.timestamp * 1000 + windowMs < current)
      if (observerExpired || allPostsExpired) void refetch()
    }, Math.max(1, deadline - Date.now() + 1))
    return () => window.clearTimeout(timeout)
  }, [deadline, expires, data, windowMs, refetch])
  const expired = (expires !== null && Number.isFinite(expires) && clock > expires) || Boolean(data?.items.length && !items?.length)
  const approximationFailed = query.error && data?.source === 'live_recent'
  let visible = data && items && items.length !== data.items.length ? { ...data, items } : data
  if (visible && query.error && visible.source !== 'live_recent') visible = { ...visible, source: 'observer_cache', stale: true }
  return { ...query, data: expired || approximationFailed ? undefined : visible, error: expired ? query.error ?? new Error('当前榜单已超过有效期限，正在请求在线近似热榜。') : query.error }
}
