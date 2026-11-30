import type { ProjectSummary } from './types'

// Words that say nothing about which company or invention a video is about.
const STOP = new Set([
  'the', 'a', 'an', 'of', 'and', 'or', 'to', 'in', 'on', 'for', 'at', 'by', 'vs', 'it', 'its',
  'how', 'why', 'what', 'who', 'when', 'that', 'this', 'with', 'from', 'was', 'is', 'became',
  'rise', 'fall', 'story', 'stories', 'untold', 'origin', 'history', 'invention', 'inventor',
  'company', 'brand', 'behind', 'secret', 'truth', 'real', 'video', 'empire', 'billion', 'million',
])

// Significant words of a subject or title, lowercased, accents and simple
// plurals stripped ("Post-it Notes" → post, note).
export function subjectWords(s: string): string[] {
  const words = (s || '').toLowerCase().normalize('NFKD').replace(/[̀-ͯ]/g, '').match(/[a-z0-9]+/g) || []
  return words
    .map(w => (w.length > 3 && w.endsWith('s') && !w.endsWith('ss') ? w.slice(0, -1) : w))
    .filter(w => w.length > 1 && !STOP.has(w) && !/^\d+$/.test(w))
}

export interface SimilarMatch {
  project: ProjectSummary
  shared: string[]
}

// Existing projects that share at least half of the subject's significant
// words, best match first. One row per title, so repeated attempts at the
// same video show once (the newest).
export function similarProjects(subject: string, projects: ProjectSummary[], minShare = 0.5): SimilarMatch[] {
  const words = [...new Set(subjectWords(subject))]
  if (!words.length) return []
  const scored = projects
    .map(p => {
      const theirs = new Set([...subjectWords(p.title), ...subjectWords(p.topic)])
      const shared = words.filter(w => theirs.has(w))
      return { project: p, shared, score: shared.length / words.length }
    })
    .filter(m => m.shared.length && m.score >= minShare)
    .sort((a, b) => b.score - a.score || b.project.created_at.localeCompare(a.project.created_at))
  const seen = new Set<string>()
  return scored
    .filter(m => {
      const key = (m.project.title || m.project.topic).toLowerCase()
      if (seen.has(key)) return false
      seen.add(key)
      return true
    })
    .map(({ project, shared }) => ({ project, shared }))
}
