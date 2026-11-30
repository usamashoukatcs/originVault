import { useState } from 'react'
import { api } from '../api'
import { compactNumber, statRows, viewsPerDay } from '../performance'
import type { Project, VideoStat } from '../types'

const today = () => new Date().toISOString().slice(0, 10)

// Log of a published video's YouTube Studio numbers, entered by hand.
export default function PerformanceCard({ project, onChange }: { project: Project; onChange: (p: Project) => void }) {
  const [url, setUrl] = useState(project.video_url ?? '')
  const [form, setForm] = useState({ date: today(), views: '', likes: '', comments: '', subscribers: '', ctr: '', avg_view_pct: '' })
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  const rows = statRows(project.stats, project.publish_at)
  const latest = rows[rows.length - 1]
  const perDay = viewsPerDay(latest, project.publish_at)

  async function run(fn: () => Promise<Project>) {
    setSaving(true)
    setError('')
    try {
      onChange(await fn())
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to save')
    } finally {
      setSaving(false)
    }
  }

  function saveUrl() {
    if (url.trim() === (project.video_url ?? '')) return
    run(() => api.patchProject(project.id, { video_url: url.trim() }))
  }

  function addStat(e: React.FormEvent) {
    e.preventDefault()
    if (form.views === '') return
    const num = (v: string) => (v === '' ? undefined : Number(v))
    const stat: VideoStat = {
      date: form.date,
      views: Number(form.views),
      likes: num(form.likes),
      comments: num(form.comments),
      subscribers: num(form.subscribers),
      ctr: num(form.ctr),
      avg_view_pct: num(form.avg_view_pct),
    }
    run(async () => {
      const p = await api.saveStat(project.id, stat)
      setForm(f => ({ ...f, views: '', likes: '', comments: '', subscribers: '', ctr: '', avg_view_pct: '' }))
      return p
    })
  }

  const field = (key: keyof typeof form, label: string, step = '1') => (
    <label className="block">
      <span className="block text-xs text-gray-500 mb-1">{label}</span>
      <input
        type={key === 'date' ? 'date' : 'number'}
        min={key === 'date' ? undefined : 0}
        step={key === 'date' ? undefined : step}
        className="input text-sm py-1.5"
        value={form[key]}
        onChange={e => setForm(f => ({ ...f, [key]: e.target.value }))}
        required={key === 'date' || key === 'views'}
      />
    </label>
  )

  return (
    <div className="card p-5 space-y-4">
      <div>
        <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Performance</h2>
        <p className="text-xs text-gray-500 mt-0.5">
          After publishing, copy the numbers from YouTube Studio here now and then to see how the video is doing
        </p>
      </div>

      <div className="flex gap-2 items-end">
        <label className="flex-1">
          <span className="block text-xs text-gray-500 mb-1">YouTube link</span>
          <input
            className="input text-sm py-1.5"
            placeholder="https://youtu.be/…"
            value={url}
            onChange={e => setUrl(e.target.value)}
            onBlur={saveUrl}
          />
        </label>
        {project.video_url && (
          <a href={project.video_url} target="_blank" rel="noreferrer" className="btn-secondary text-sm">Open ↗</a>
        )}
      </div>

      {latest && (
        <div className="flex gap-6 flex-wrap text-sm">
          <div><div className="text-xl font-bold text-white">{compactNumber(latest.views)}</div><div className="text-xs text-gray-500">views on {latest.date}</div></div>
          {perDay !== null && <div><div className="text-xl font-bold text-white">{compactNumber(perDay)}</div><div className="text-xs text-gray-500">views / day since publishing</div></div>}
          {latest.ctr !== undefined && <div><div className="text-xl font-bold text-white">{latest.ctr}%</div><div className="text-xs text-gray-500">click-through rate</div></div>}
          {latest.avg_view_pct !== undefined && <div><div className="text-xl font-bold text-white">{latest.avg_view_pct}%</div><div className="text-xs text-gray-500">average viewed</div></div>}
        </div>
      )}
      {latest && !project.publish_at && (
        <p className="text-xs text-gray-500">Set a publish date on the project list to see views per day.</p>
      )}

      <form onSubmit={addStat} className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-7 gap-2 items-end">
        {field('date', 'Date')}
        {field('views', 'Views')}
        {field('likes', 'Likes')}
        {field('comments', 'Comments')}
        {field('subscribers', 'Subs gained')}
        {field('ctr', 'CTR %', '0.1')}
        {field('avg_view_pct', 'Avg viewed %', '0.1')}
        <button type="submit" className="btn-primary text-sm col-span-2 sm:col-span-4 lg:col-span-7 justify-center" disabled={saving || form.views === ''}>
          {saving ? 'Saving…' : 'Save reading'}
        </button>
      </form>
      <p className="text-xs text-gray-600 -mt-2">Saving again for the same date replaces that day's numbers.</p>

      {error && <div className="bg-red-950 border border-red-800 rounded-lg px-4 py-2 text-red-300 text-sm">{error}</div>}

      {rows.length > 0 && (
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-xs text-gray-500 border-b border-gray-800">
                <th className="py-2 pr-3 font-medium">Date</th>
                <th className="py-2 pr-3 font-medium text-right">Views</th>
                <th className="py-2 pr-3 font-medium text-right">Gained</th>
                <th className="py-2 pr-3 font-medium text-right">Likes</th>
                <th className="py-2 pr-3 font-medium text-right">Comments</th>
                <th className="py-2 pr-3 font-medium text-right">Subs</th>
                <th className="py-2 pr-3 font-medium text-right">CTR</th>
                <th className="py-2 pr-3 font-medium text-right">Avg viewed</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {[...rows].reverse().map(r => (
                <tr key={r.date} className="border-b border-gray-800 last:border-0 text-gray-300">
                  <td className="py-2 pr-3 whitespace-nowrap">{r.date}{r.day !== null && <span className="text-gray-600 text-xs"> · day {r.day}</span>}</td>
                  <td className="py-2 pr-3 text-right">{r.views.toLocaleString()}</td>
                  <td className="py-2 pr-3 text-right text-gray-400">
                    {r.gained === null ? '—' : `${r.gained >= 0 ? '+' : ''}${r.gained.toLocaleString()}`}
                    {r.perDay !== null && <span className="text-gray-600 text-xs"> ({compactNumber(Math.max(0, r.perDay))}/day)</span>}
                  </td>
                  <td className="py-2 pr-3 text-right">{r.likes ?? '—'}</td>
                  <td className="py-2 pr-3 text-right">{r.comments ?? '—'}</td>
                  <td className="py-2 pr-3 text-right">{r.subscribers ?? '—'}</td>
                  <td className="py-2 pr-3 text-right">{r.ctr !== undefined ? `${r.ctr}%` : '—'}</td>
                  <td className="py-2 pr-3 text-right">{r.avg_view_pct !== undefined ? `${r.avg_view_pct}%` : '—'}</td>
                  <td className="py-2 text-right">
                    <button
                      type="button"
                      className="text-xs text-gray-500 hover:text-red-400"
                      title="Delete this reading"
                      onClick={() => run(() => api.deleteStat(project.id, r.date))}
                    >
                      ✕
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
