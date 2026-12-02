// Checks the image searches the script step wrote for each cue. A search that
// names nothing from the script (a person, company, product or place) tends to
// return generic stock photos, and a search used for two cues puts the same
// pictures on screen twice.

const STOP = new Set(`the a an and but so he she it they we you i in on at by for of to that this what when
where which who why how his her its their there then than think even if or as from with into after
before during over under every each some most more many one two three four five six seven eight nine
ten first second third today now here not no yes do did does was were is are be been had has have just
still also only our my your these those because while instead meanwhile within without inc co`.split(/\s+/))

// Names in the script: capitalised words that are not ordinary sentence words.
export function scriptNames(script: string): Set<string> {
  const names = new Set<string>()
  for (const w of script.match(/[A-Za-z][A-Za-z'\-]+/g) || []) {
    if (w[0] !== w[0].toUpperCase()) continue
    const n = w.replace(/'s$/, '').toLowerCase()
    if (n.length > 2 && !STOP.has(n)) names.add(n)
  }
  return names
}

export interface QueryFlag {
  vague: boolean          // names nothing from the script
  repeatOf: number | null // index of the earlier cue with the same search
}

const norm = (q: string) => q.toLowerCase().replace(/\s+/g, ' ').trim()

export function checkQueries(cues: { image_query?: string }[], script: string): QueryFlag[] {
  const names = scriptNames(script)
  const firstSeen = new Map<string, number>()
  return cues.map((c, i) => {
    const q = norm(c.image_query || '')
    if (!q) return { vague: false, repeatOf: null } // stat cards have no search
    const words = q.match(/[a-z0-9][a-z0-9'\-]*/g) || []
    const vague = !words.some(w => names.has(w.replace(/'s$/, '')))
    const repeatOf = firstSeen.has(q) ? firstSeen.get(q)! : null
    if (!firstSeen.has(q)) firstSeen.set(q, i)
    return { vague, repeatOf }
  })
}

// A more specific search for a vague one: put the cue's person, product or
// company (or the video's subject) in front of it.
export function specificQuery(cue: { image_query?: string; person?: string; product?: string; company?: string }, subject: string): string {
  const name = cue.person || cue.product || cue.company || subject
  const q = (cue.image_query || '').trim()
  if (!name || q.toLowerCase().includes(name.toLowerCase())) return ''
  return `${name} ${q}`.trim()
}
