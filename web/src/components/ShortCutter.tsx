import { useEffect, useState, type RefObject } from 'react'
import { api } from '../api'
import type { Chapter, ShortClip } from '../types'

const BEST_LENGTH = 60
const MAX_LENGTH = 180
const HEADLINE_MAX = 60

export function parseClock(text: string): number | null {
  const parts = text.trim().split(':')
  if (!parts.length || parts.length > 3 || parts.some(p => !/^\d+(\.\d+)?$/.test(p))) return null
  return parts.reduce((total, p) => total * 60 + parseFloat(p), 0)
}

export function formatClock(t: number): string {
  const tenths = Math.round(t * 10)
  const s = Math.floor(tenths / 10)
  const frac = tenths % 10
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}${frac ? `.${frac}` : ''}`
}

export function chapterRange(chapters: Chapter[], i: number, videoLength: number) {
  const start = chapters[i].start
  const next = i + 1 < chapters.length ? chapters[i + 1].start : videoLength || start + BEST_LENGTH
  return { start, end: Math.min(next, start + BEST_LENGTH) }
}

export default function ShortCutter({ projectId, playerRef, chapters, version }: {
  projectId: string
  playerRef: RefObject<HTMLVideoElement | null>
  chapters: Chapter[]
  version: number
}) {
  const [startText, setStartText] = useState('0:00')
  const [endText, setEndText] = useState('0:45')
  const [headline, setHeadline] = useState('')
  const [clips, setClips] = useState<ShortClip[]>([])
  const [making, setMaking] = useState(false)
  const [error, setError] = useState('')
  const [videoLength, setVideoLength] = useState(0)

  useEffect(() => {
    api.listClips(projectId).then(setClips).catch(() => setClips([]))
  }, [projectId])

  useEffect(() => {
    const player = playerRef.current
    if (!player) return
    const update = () => setVideoLength(Number.isFinite(player.duration) ? player.duration : 0)
    update()
    player.addEventListener('loadedmetadata', update)
    return () => player.removeEventListener('loadedmetadata', update)
  }, [playerRef, version])

  const start = parseClock(startText)
  const end = parseClock(endText)
  const length = start !== null && end !== null ? end - start : null
  const invalid = length === null ? 'Type times as m:ss, e.g. 1:05' : length < 5 ? 'The end must be at least 5 seconds after the start.' : length > MAX_LENGTH ? 'YouTube Shorts can be at most 3 minutes long.' : ''

  function fromPlayer(set: (s: string) => void) {
    const t = playerRef.current?.currentTime
    if (t !== undefined) set(formatClock(t))
  }

  function pickChapter(i: number) {
    const r = chapterRange(chapters, i, videoLength)
    setStartText(formatClock(r.start))
    setEndText(formatClock(r.end))
    setHeadline(chapters[i].title.slice(0, HEADLINE_MAX))
  }

  async function make() {
    if (start === null || end === null || invalid) return
    setMaking(true)
    setError('')
    try {
      const clip = await api.createClip(projectId, { start, end, headline: headline.trim() })
      setClips(list => [...list.filter(c => c.file !== clip.file), clip].sort((a, b) => a.start - b.start))
      setStartText(formatClock(clip.start))
      setEndText(formatClock(clip.end))
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not make the Short')
    } finally {
      setMaking(false)
    }
  }

  async function remove(file: string) {
    setError('')
    try {
      setClips(await api.deleteClip(projectId, file))
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not delete the Short')
    }
  }

  return (
    <div className="rounded-lg border border-gray-800 bg-gray-900 px-4 py-4 space-y-3" data-testid="short-cutter">
      <div>
        <h3 className="text-sm font-semibold text-gray-200">Cut a Short from this video</h3>
        <p className="text-xs text-gray-500 mt-0.5">
          Vertical 1080×1920 with the captions burnt in and the sound levelled. Times snap to whole sentences so the Short never starts or stops mid-word.
        </p>
      </div>

      {chapters.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {chapters.map((c, i) => (
            <button key={`${c.start}-${i}`} className="text-xs px-2 py-1 rounded bg-gray-800 text-gray-300 hover:bg-gray-700" onClick={() => pickChapter(i)}>
              {formatClock(c.start)} {c.title}
            </button>
          ))}
        </div>
      )}

      <div className="flex flex-wrap items-end gap-3">
        <TimeField label="Start" value={startText} onChange={setStartText} onPlayer={() => fromPlayer(setStartText)} />
        <TimeField label="End" value={endText} onChange={setEndText} onPlayer={() => fromPlayer(setEndText)} />
        <label className="flex-1 min-w-48 text-xs text-gray-400">
          Headline on top (optional)
          <input
            className="input w-full mt-1"
            value={headline}
            maxLength={HEADLINE_MAX}
            placeholder="e.g. He sold everything for this"
            onChange={e => setHeadline(e.target.value)}
          />
        </label>
        <button className="btn-primary text-sm whitespace-nowrap" disabled={making || !!invalid} onClick={make}>
          {making ? 'Making the Short… (about a minute)' : 'Make Short'}
        </button>
      </div>

      <p className={`text-xs ${invalid ? 'text-red-400' : length !== null && length > BEST_LENGTH ? 'text-amber-300' : 'text-gray-500'}`}>
        {invalid || (length !== null && length > BEST_LENGTH
          ? `${Math.round(length)}s long. Shorts up to 3 minutes are allowed, but ones under a minute get watched to the end and replayed more.`
          : `${Math.round(length ?? 0)}s long.`)}
      </p>
      {error && <p className="text-xs text-red-400">{error}</p>}

      {clips.length > 0 && (
        <div className="flex flex-wrap gap-4 pt-1">
          {clips.map(c => {
            const url = api.clipURL(projectId, c.file) + `?v=${encodeURIComponent(c.created)}`
            return (
              <div key={c.file} className="w-44 space-y-1" data-testid="short-clip">
                <video className="w-44 aspect-[9/16] rounded border border-gray-700 bg-black" src={url} controls preload="metadata" />
                <p className="text-xs text-gray-300">{formatClock(c.start)}–{formatClock(c.end)} · {Math.round(c.end - c.start)}s</p>
                {c.headline && <p className="text-xs text-gray-500 truncate" title={c.headline}>{c.headline}</p>}
                {!c.captions && <p className="text-xs text-amber-300">No captions: this project has no word timings.</p>}
                <div className="flex gap-2">
                  <a className="btn-secondary text-xs" href={`${api.clipURL(projectId, c.file)}?download=1`} download>Download</a>
                  <button className="text-xs text-gray-500 hover:text-red-400" onClick={() => remove(c.file)}>Delete</button>
                </div>
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}

function TimeField({ label, value, onChange, onPlayer }: {
  label: string
  value: string
  onChange: (v: string) => void
  onPlayer: () => void
}) {
  return (
    <label className="text-xs text-gray-400">
      {label}
      <div className="flex gap-1 mt-1">
        <input className="input w-20" value={value} aria-label={`${label} time`} onChange={e => onChange(e.target.value)} />
        <button type="button" className="btn-secondary text-xs whitespace-nowrap" onClick={onPlayer} title={`Use the player's current time as the ${label.toLowerCase()}`}>
          ⏱ Player
        </button>
      </div>
    </label>
  )
}
