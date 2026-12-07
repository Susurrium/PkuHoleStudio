import type { HotPostsResult } from '../lib/types'

export function HotRankingStatus({ data, error }: { data?: HotPostsResult; error: Error | null }) {
  if (!data) return null
  const source = data.source === 'observer' ? 'Observer 热榜' : data.source === 'observer_cache' ? 'Observer 缓存' : '在线近似热榜'
  const scannedAt = data.last_successful_scan_at ? new Date(data.last_successful_scan_at) : null
  const readAt = data.updated_at ? new Date(data.updated_at * 1000) : null
  const format = (date: Date) => date.toLocaleString('zh-CN', { hour12: false })
  return <div className="mt-4 border-t border-line pt-3 text-xs leading-5 text-ink-soft" aria-label="热榜数据状态">
    <p>数据来源：{source}</p>
    {data.stale ? <p>当前显示最近一次可用结果</p> : null}
    {scannedAt && !Number.isNaN(scannedAt.getTime()) ? <p>最近完整扫描：{format(scannedAt)}</p> : null}
    {readAt ? <p>本次读取时间：{format(readAt)}</p> : null}
    {data.coverage_degraded ? <p className="text-coral">最近扫描覆盖异常{data.last_scan_error ? `：${data.last_scan_error}` : ''}</p> : null}
    {data.message ? <p>{data.message}</p> : null}
    {error ? <p className="break-words text-coral">更新失败：{error.message}</p> : null}
  </div>
}
