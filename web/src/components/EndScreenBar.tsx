import { useEffect, useState } from 'react'
import { api } from '../api'
import type { EndScreenReport } from '../types'

const LENGTHS = [5, 10, 15, 20]

export default function EndScreenBar({ projectId, version, onChanged }: { projectId: string; version: number; onChanged: () => void }) {
  const [rep, setRep] = useState<EndScreenReport | null>(null)
  const [length, setLength] = useState(20)
  const [fixing, setFixing] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    api.endScreen(projectId).then(setRep).catch(() => setRep(null))
  }, [projectId, version])

  if (!rep) return null
  if (!rep.available) return rep.error ? <p className="text-xs text-red-400">Could not check the end screen: {rep.error}</p> : null

  const extra = Math.max(0, Math.round((length - rep.room) * 10) / 10)
  const full = rep.room >= 20
  const tight = rep.room < 5

  async function fix() {
    setFixing(true)
    setError('')
    try {
      setRep(await api.fixEndScreen(projectId, length))
      onChanged()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setFixing(false)
    }
  }

  return (
    <div className={`rounded-lg px-4 py-3 border ${full ? 'bg-gray-900 border-gray-800' : tight ? 'bg-amber-950 border-amber-800' : 'bg-gray-900 border-amber-900'}`} data-testid="end-screen">
      <p className={`text-sm ${full ? 'text-gray-300' : 'text-amber-200'}`}>
        {full
          ? `End screen: ${rep.room.toFixed(1)}s after the narration ends, so a full 20-second end screen fits without covering the story.`
          : tight
            ? `End screen: the narration runs until ${rep.room.toFixed(1)}s before the end, so any end screen covers the story's last words.`
            : `End screen: ${rep.room.toFixed(1)}s after the narration ends. That fits a ${Math.floor(rep.room)}-second end screen; a 20-second one would cover the last ${rep.covered.toFixed(1)}s of narration.`}
      </p>
      {!full && rep.covered_words && (
        <p className="text-xs text-gray-400 mt-1">
          Under a 20-second end screen: <span className="italic text-gray-300">“{rep.covered_words}”</span>
        </p>
      )}
      {!full && (
        <div className="flex items-center gap-2 mt-2 flex-wrap">
          <span className="text-xs text-gray-400">Hold the last frame so a</span>
          <select className="input text-xs w-auto py-0.5" value={length} onChange={e => setLength(Number(e.target.value))} disabled={fixing}>
            {LENGTHS.map(l => <option key={l} value={l}>{l}s</option>)}
          </select>
          <span className="text-xs text-gray-400">end screen fits</span>
          <button className="btn-secondary text-xs" disabled={fixing || extra < 0.2} onClick={fix} title="Re-encodes the video with the last frame held, silent, at the end">
            {fixing ? 'Adding… (a few minutes)' : extra < 0.2 ? 'Already fits' : `Add ${extra.toFixed(1)}s at the end`}
          </button>
        </div>
      )}
      {error && <p className="text-xs text-red-400 mt-1">{error}</p>}
    </div>
  )
}
