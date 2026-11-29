import type { ProjectSummary } from './types'

export interface ScheduleWeek {
  start: Date // Monday
  projects: ProjectSummary[]
}

function parseDay(s: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(s || '')
  return m ? new Date(+m[1], +m[2] - 1, +m[3]) : null
}

function mondayOf(d: Date): Date {
  const out = new Date(d.getFullYear(), d.getMonth(), d.getDate())
  out.setDate(out.getDate() - ((out.getDay() + 6) % 7))
  return out
}

// scheduleWeeks buckets planned projects into the next `weeks` calendar weeks,
// starting with the current one.
export function scheduleWeeks(projects: ProjectSummary[], weeks = 6, today = new Date()): ScheduleWeek[] {
  const first = mondayOf(today)
  const out: ScheduleWeek[] = Array.from({ length: weeks }, (_, i) => {
    const start = new Date(first)
    start.setDate(first.getDate() + i * 7)
    return { start, projects: [] }
  })
  for (const p of projects) {
    const d = parseDay(p.publish_at ?? '')
    if (!d) continue
    const idx = Math.floor((mondayOf(d).getTime() - first.getTime()) / (7 * 86400000) + 0.5)
    if (idx >= 0 && idx < weeks) out[idx].projects.push(p)
  }
  for (const w of out) w.projects.sort((a, b) => (a.publish_at ?? '').localeCompare(b.publish_at ?? ''))
  return out
}

// lateProjects are planned for a day before today but the video is not finished.
export function lateProjects(projects: ProjectSummary[], today = new Date()): ProjectSummary[] {
  const t = new Date(today.getFullYear(), today.getMonth(), today.getDate())
  return projects.filter(p => {
    const d = parseDay(p.publish_at ?? '')
    return d && d < t && p.status !== 'done'
  })
}
