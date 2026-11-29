import type { Chapter, ResearchSource } from './types'

// YouTube limits for the upload form.
export const TITLE_MAX = 100
export const DESCRIPTION_MAX = 5000
export const TAGS_MAX = 500

const TIMESTAMP_LINE = /^\s*\d{1,2}:\d{2}(?::\d{2})?\s+\S/

// formatChapters renders chapters as YouTube description lines, e.g. "1:05 The Launch".
export function formatChapters(chapters: Chapter[]): string {
  return chapters.map(c => {
    const t = Math.max(0, Math.floor(c.start))
    const h = Math.floor(t / 3600), m = Math.floor((t % 3600) / 60), sec = String(t % 60).padStart(2, '0')
    return `${h ? `${h}:${String(m).padStart(2, '0')}` : m}:${sec} ${c.title}`
  }).join('\n')
}

// uploadDescription swaps the timestamps the script step guessed for the real
// chapters. If the description has no timestamp block, the chapters go just
// before the hashtag line, or at the end.
export function uploadDescription(description: string, chapters: Chapter[]): string {
  if (!chapters.length) return description.trim()
  const lines = description.trim().split('\n')
  const block = formatChapters(chapters).split('\n')

  const start = lines.findIndex((l, i) => TIMESTAMP_LINE.test(l) && TIMESTAMP_LINE.test(lines[i + 1] ?? ''))
  if (start >= 0) {
    let end = start
    while (end < lines.length && TIMESTAMP_LINE.test(lines[end])) end++
    lines.splice(start, end - start, ...block)
    return lines.join('\n')
  }

  const tagLine = lines.findIndex(l => /^\s*#\w/.test(l))
  if (tagLine >= 0) {
    lines.splice(tagLine, 0, ...block, '')
    return lines.join('\n')
  }
  return [...lines, '', ...block].join('\n')
}

// hasGuessedTimestamps reports whether the description still carries a
// timestamp block that was not built from the voiceover.
export function hasGuessedTimestamps(description: string): boolean {
  const lines = description.split('\n')
  return lines.some((l, i) => TIMESTAMP_LINE.test(l) && TIMESTAMP_LINE.test(lines[i + 1] ?? ''))
}

// tagLength is how YouTube counts a tag: tags with spaces are quoted.
function tagLength(tag: string): number {
  return tag.length + (tag.includes(' ') ? 2 : 0)
}

// uploadTags dedupes the keywords, strips characters YouTube rejects and keeps
// as many as fit in the 500-character tag limit, in their original order.
export function uploadTags(keywords: string[]): { tags: string[]; dropped: string[] } {
  const seen = new Set<string>()
  const tags: string[] = [], dropped: string[] = []
  let used = 0
  for (const raw of keywords) {
    const tag = raw.replace(/[<>,]/g, '').replace(/\s+/g, ' ').trim()
    const key = tag.toLowerCase()
    if (!tag || seen.has(key)) continue
    seen.add(key)
    const cost = tagLength(tag) + (tags.length ? 1 : 0)
    if (used + cost > TAGS_MAX) { dropped.push(tag); continue }
    tags.push(tag)
    used += cost
  }
  return { tags, dropped }
}

const MAX_SOURCES = 10

// sourcesBlock lists the research the script was written from, deduped by
// URL, as a "Sources" section for the description.
export function sourcesBlock(research: ResearchSource[] = []): string {
  const seen = new Set<string>()
  const lines: string[] = []
  for (const r of research) {
    const url = (r.URL || '').trim()
    if (!/^https?:\/\//.test(url)) continue
    const key = url.replace(/[#?].*$/, '').replace(/\/$/, '').toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    const title = (r.Title || '').replace(/\s+/g, ' ').trim()
    lines.push(title ? `- ${title}: ${url}` : `- ${url}`)
    if (lines.length >= MAX_SOURCES) break
  }
  return lines.length ? ['Sources:', ...lines].join('\n') : ''
}

// withSources puts the sources block just before the hashtag line, or at the end.
export function withSources(description: string, sources: string): string {
  if (!sources) return description
  const lines = description.split('\n')
  const tagLine = lines.findIndex(l => /^\s*#\w/.test(l))
  if (tagLine >= 0) {
    lines.splice(tagLine, 0, ...sources.split('\n'), '')
    return lines.join('\n')
  }
  return `${description}\n\n${sources}`
}
