import type { VideoStat } from './types'

const DAY = 86400000

function dayNumber(date: string): number | null {
  const t = Date.parse(`${date}T00:00:00Z`)
  return isNaN(t) ? null : Math.round(t / DAY)
}

// Days between the publish date and a reading; the publish day counts as day 1.
export function daysLive(publishAt: string | undefined, date: string): number | null {
  if (!publishAt) return null
  const a = dayNumber(publishAt), b = dayNumber(date)
  if (a === null || b === null || b < a) return null
  return b - a + 1
}

// Average views per day since publishing, or null without a publish date.
export function viewsPerDay(stat: VideoStat | undefined, publishAt: string | undefined): number | null {
  if (!stat) return null
  const days = daysLive(publishAt, stat.date)
  return days ? stat.views / days : null
}

export interface StatRow extends VideoStat {
  gained: number | null  // views since the previous reading
  perDay: number | null  // of those, per day
  day: number | null     // day number since publishing
}

// Readings oldest first, each with the views gained since the one before.
export function statRows(stats: VideoStat[] | undefined, publishAt?: string): StatRow[] {
  const sorted = [...(stats ?? [])].sort((a, b) => a.date.localeCompare(b.date))
  return sorted.map((s, i) => {
    const prev = sorted[i - 1]
    const gap = prev ? (dayNumber(s.date)! - dayNumber(prev.date)!) : 0
    const gained = prev ? s.views - prev.views : null
    return { ...s, gained, perDay: gained !== null && gap > 0 ? gained / gap : null, day: daysLive(publishAt, s.date) }
  })
}

// 1234 → "1.2K", 1500000 → "1.5M".
export function compactNumber(n: number): string {
  if (n >= 1e6) return `${(n / 1e6).toFixed(n >= 1e7 ? 0 : 1).replace(/\.0$/, '')}M`
  if (n >= 1e3) return `${(n / 1e3).toFixed(n >= 1e4 ? 0 : 1).replace(/\.0$/, '')}K`
  return String(Math.round(n))
}
