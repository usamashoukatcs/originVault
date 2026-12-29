import { useEffect, useState } from 'react'
import { api } from '../api'
import type { OpeningReport } from '../types'

function at(t: number) {
  const s = Math.floor(t)
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}

export default function OpeningCheck({ projectId, version, onCue }: { projectId: string; version: string; onCue: (cue: number) => void }) {
  const [rep, setRep] = useState<OpeningReport | null>(null)

  useEffect(() => {
    api.opening(projectId).then(setRep).catch(() => setRep(null))
  }, [projectId, version])

  if (!rep?.available) return null
  const warn = (w: string) => rep.warnings.includes(w)
  const ok = rep.warnings.length === 0
  const row = (bad: boolean, text: React.ReactNode) => (
    <li className={`flex gap-2 ${bad ? 'text-amber-300' : 'text-gray-300'}`}>
      <span className="w-4 shrink-0">{bad ? '⚠' : '✓'}</span>
      <span>{text}</span>
    </li>
  )

  return (
    <div className="card p-5 space-y-3" data-testid="opening-check">
      <div>
        <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Opening {Math.round(rep.window)} Seconds</h2>
        <p className="text-xs text-gray-500 mt-0.5">
          {ok ? 'The opening keeps moving. This is where most viewers decide to stay or leave.' : 'This is where most viewers decide to stay or leave. Fix these before uploading.'}
        </p>
      </div>
      {rep.opening_line && (
        <p className="text-sm text-gray-200 italic border-l-2 border-indigo-600 pl-3">“{rep.opening_line}…”</p>
      )}
      <ul className="text-xs space-y-1.5">
        {row(warn('late_start'), rep.first_word_at > 1
          ? `The narration starts after ${rep.first_word_at.toFixed(1)}s of silence. Start talking straight away.`
          : `The narration starts at ${rep.first_word_at.toFixed(1)}s.`)}
        {rep.pictures.length > 0 && row(warn('few_changes') || warn('long_picture'), <>
          The picture changes {rep.changes} time{rep.changes === 1 ? '' : 's'}.
          {warn('few_changes') && ' Aim for at least 5 in the first 30 seconds.'}
          {warn('long_picture') && <> One picture stays for <strong>{rep.longest.seconds.toFixed(1)}s</strong> at {at(rep.longest.start)} (cue {rep.longest.cue + 1}). Add pictures to that cue.</>}
        </>)}
        {rep.subject && row(warn('late_subject'), rep.subject_at < 0
          ? `“${rep.subject}” is never said. Viewers who came for it may not stay.`
          : rep.subject_at > rep.window
            ? `“${rep.subject}” is first said at ${at(rep.subject_at)}, after the opening. Name it sooner, or tease it clearly.`
            : `“${rep.subject}” is first said at ${at(rep.subject_at)}.`)}
      </ul>
      {rep.pictures.length > 0 && (
        <div>
          <div className="flex h-6 rounded overflow-hidden border border-gray-800" title="Pictures in the opening, in order. Click one to open its cue.">
            {rep.pictures.map((pic, i) => {
              const long = pic.seconds > 8
              return (
                <button
                  key={i}
                  onClick={() => onCue(pic.cue)}
                  title={`${at(pic.start)} · ${pic.seconds.toFixed(1)}s · cue ${pic.cue + 1}`}
                  style={{ width: `${(pic.seconds / rep.window) * 100}%` }}
                  className={`h-full text-[10px] border-r border-gray-950 last:border-r-0 ${long ? 'bg-amber-700 hover:bg-amber-600 text-amber-50' : i % 2 ? 'bg-indigo-800 hover:bg-indigo-700 text-indigo-100' : 'bg-indigo-900 hover:bg-indigo-800 text-indigo-100'}`}
                >
                  {pic.seconds >= 2 ? pic.cue + 1 : ''}
                </button>
              )
            })}
          </div>
          <div className="flex justify-between text-[10px] text-gray-600 mt-1"><span>0:00</span><span>{at(rep.window)}</span></div>
        </div>
      )}
    </div>
  )
}
