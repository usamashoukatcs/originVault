// Quick, local checks on a narration script before paying for a voiceover.

// Measured from past OpenAI TTS (onyx) voiceovers: ~1218 words in 471s.
export const NARRATION_WPM = 155
const LONG_SENTENCE_WORDS = 35
const LONG_PARAGRAPH_WORDS = 120

// Filler words and phrases that pile up in generated narration.
const CRUTCHES = [
  'actually', 'honestly', 'genuinely', 'basically', 'literally', 'really', 'very', 'just',
  'incredibly', 'truly', 'essentially', 'i think', 'you know', 'of course', 'in fact', 'yeah',
]

export interface ScriptCheck {
  words: number
  seconds: number
  longSentences: { text: string; words: number }[]
  longParagraphs: { index: number; words: number }[]
  crutches: { phrase: string; count: number }[]
  repeatedPhrases: { phrase: string; count: number }[]
}

function wordsOf(s: string): string[] {
  return s.toLowerCase().replace(/[^a-z0-9'\s]/g, ' ').split(/\s+/).filter(Boolean)
}

export function checkScript(script: string): ScriptCheck {
  const all = wordsOf(script)
  const joined = ' ' + all.join(' ') + ' '

  const sentences = script.replace(/\s+/g, ' ').split(/(?<=[.!?])\s+/).map(s => s.trim()).filter(Boolean)
  const longSentences = sentences
    .map(text => ({ text, words: wordsOf(text).length }))
    .filter(s => s.words > LONG_SENTENCE_WORDS)
    .sort((a, b) => b.words - a.words)

  const paragraphs = script.split(/\n\s*\n|\n/).map(p => p.trim()).filter(Boolean)
  const longParagraphs = paragraphs
    .map((p, index) => ({ index: index + 1, words: wordsOf(p).length }))
    .filter(p => p.words > LONG_PARAGRAPH_WORDS)

  // flag a crutch once it shows up more than about once per 400 words
  const crutchLimit = Math.max(2, Math.round(all.length / 400))
  const crutches = CRUTCHES
    .map(phrase => ({ phrase, count: joined.split(` ${phrase} `).length - 1 }))
    .filter(c => c.count > crutchLimit)
    .sort((a, b) => b.count - a.count)

  // 3-word phrases said 3+ times, skipping ones made only of short words
  const counts = new Map<string, number>()
  for (let i = 0; i + 3 <= all.length; i++) {
    const tri = all.slice(i, i + 3)
    if (tri.every(w => w.length <= 3)) continue
    const key = tri.join(' ')
    counts.set(key, (counts.get(key) ?? 0) + 1)
  }
  const repeatedPhrases = [...counts]
    .filter(([, n]) => n >= 3)
    .map(([phrase, count]) => ({ phrase, count }))
    .sort((a, b) => b.count - a.count)
    .slice(0, 6)

  return {
    words: all.length,
    seconds: Math.round(all.length / NARRATION_WPM * 60),
    longSentences,
    longParagraphs,
    crutches,
    repeatedPhrases,
  }
}
